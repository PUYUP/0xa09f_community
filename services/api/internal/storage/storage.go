// Package storage talks to the S3-compatible object store: SeaweedFS in
// development, Cloudflare R2 in production.
//
// Uploads go straight from the browser to the store with a presigned PUT
// (the API never carries the bytes); the API then reads the object back,
// checks and processes it, and writes the final file.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Config struct {
	Endpoint string // used by the API itself, e.g. http://localhost:8333
	// Endpoint as seen by browsers for presigned uploads (defaults to
	// Endpoint). Differs when the API reaches the store on an internal host.
	PublicEndpoint string
	// Base URL for reading public files, e.g. https://media.a09f.example
	// (defaults to PublicEndpoint/Bucket).
	PublicURL string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
}

type Store struct {
	cfg     Config
	client  *s3.Client
	presign *s3.PresignClient
}

func newClient(cfg Config, endpoint string) *s3.Client {
	return s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(endpoint),
		UsePathStyle: true, // SeaweedFS and R2 both accept path-style URLs
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
	})
}

func New(cfg Config) *Store {
	if cfg.PublicEndpoint == "" {
		cfg.PublicEndpoint = cfg.Endpoint
	}
	if cfg.PublicURL == "" {
		cfg.PublicURL = strings.TrimRight(cfg.PublicEndpoint, "/") + "/" + cfg.Bucket
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	return &Store{
		cfg:     cfg,
		client:  newClient(cfg, cfg.Endpoint),
		presign: s3.NewPresignClient(newClient(cfg, cfg.PublicEndpoint)),
	}
}

// EnsureBucket creates the bucket when it does not exist (development).
func (s *Store) EnsureBucket(ctx context.Context) error {
	if _, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: &s.cfg.Bucket}); err == nil {
		return nil
	}
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: &s.cfg.Bucket})
	var owned *types.BucketAlreadyOwnedByYou
	if errors.As(err, &owned) {
		return nil
	}
	return err
}

// PresignedUpload is everything a browser needs to PUT one file.
type PresignedUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	Key       string            `json:"key"`
	ExpiresAt time.Time         `json:"expires_at"`
}

// PresignPut allows one upload of exactly `size` bytes of `contentType` to
// `key`, for a few minutes. Type and length are part of the signature.
func (s *Store) PresignPut(ctx context.Context, key, contentType string, size int64) (PresignedUpload, error) {
	const ttl = 10 * time.Minute
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        &s.cfg.Bucket,
		Key:           &key,
		ContentType:   &contentType,
		ContentLength: &size,
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return PresignedUpload{}, err
	}
	headers := map[string]string{"Content-Type": contentType}
	return PresignedUpload{URL: req.URL, Method: req.Method, Headers: headers, Key: key, ExpiresAt: time.Now().Add(ttl)}, nil
}

var ErrTooBig = errors.New("object is larger than allowed")

// Get reads an object, refusing anything over maxBytes.
func (s *Store) Get(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.cfg.Bucket, Key: &key})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	data, err := io.ReadAll(io.LimitReader(out.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrTooBig
	}
	return data, nil
}

// Open reads an object as a stream, to pass it on. The caller closes it.
func (s *Store) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.cfg.Bucket, Key: &key})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}

// forever: how a final file may be cached. Keys are never reused, so a browser
// keeps it as long as it likes; a shared cache (the CDN) asks again after a
// day, so that a photo deleted or painted over is gone from there too.
const forever = "public, max-age=31536000, s-maxage=86400, immutable"

// Put writes a final, publicly readable file (cached as forever says).
func (s *Store) Put(ctx context.Context, key, contentType string, data []byte) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:       &s.cfg.Bucket,
		Key:          &key,
		Body:         bytes.NewReader(data),
		ContentType:  &contentType,
		CacheControl: aws.String(forever),
	})
	return err
}

// Size is an object's length in bytes.
func (s *Store) Size(ctx context.Context, key string) (int64, error) {
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &s.cfg.Bucket, Key: &key})
	if err != nil {
		return 0, err
	}
	return aws.ToInt64(out.ContentLength), nil
}

// Peek reads the first n bytes of an object (to check what it really is).
func (s *Store) Peek(ctx context.Context, key string, n int64) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.cfg.Bucket, Key: &key, Range: aws.String(fmt.Sprintf("bytes=0-%d", n-1))})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	return io.ReadAll(io.LimitReader(out.Body, n))
}

// Copy makes a final, publicly readable file at dst from the object at src
// (an upload), with the given content type.
func (s *Store) Copy(ctx context.Context, src, dst, contentType string) error {
	return s.CopyWithDisposition(ctx, src, dst, contentType, "")
}

// CopyWithDisposition is Copy with an optional Content-Disposition header
// (for example, `attachment; filename="dump.bin"`).
func (s *Store) CopyWithDisposition(ctx context.Context, src, dst, contentType, contentDisposition string) error {
	source := s.cfg.Bucket + "/" + (&url.URL{Path: src}).EscapedPath()
	in := &s3.CopyObjectInput{
		Bucket:            &s.cfg.Bucket,
		Key:               &dst,
		CopySource:        &source,
		ContentType:       &contentType,
		CacheControl:      aws.String(forever),
		MetadataDirective: types.MetadataDirectiveReplace,
	}
	if contentDisposition != "" {
		in.ContentDisposition = &contentDisposition
	}
	_, err := s.client.CopyObject(ctx, in)
	return err
}

func (s *Store) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.cfg.Bucket, Key: &key})
	return err
}

// URL is the public address of a stored file.
func (s *Store) URL(key string) string {
	return fmt.Sprintf("%s/%s", s.cfg.PublicURL, key)
}

// Key is the key of a file by its public address.
func (s *Store) Key(address string) string {
	return strings.TrimPrefix(address, s.cfg.PublicURL+"/")
}

// DeleteOlderThan removes the objects under prefix last modified before
// cutoff and returns how many it removed. Used to clear abandoned uploads
// (tmp/): a presigned upload that was never confirmed leaves its file behind.
func (s *Store) DeleteOlderThan(ctx context.Context, prefix string, cutoff time.Time) (int, error) {
	removed := 0
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{Bucket: &s.cfg.Bucket, Prefix: &prefix})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return removed, err
		}
		for _, obj := range page.Contents {
			if obj.Key == nil || obj.LastModified == nil || !obj.LastModified.Before(cutoff) {
				continue
			}
			if err := s.Delete(ctx, *obj.Key); err != nil {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}
