package storage

import (
	"context"
	"net/url"
	"os"
	"testing"
	"time"
)

// Runs against the local dev object store (SeaweedFS) only when asked:
//
//	A09F_S3_TEST=1 S3_ENDPOINT=http://localhost:8333 S3_ACCESS_KEY=... S3_SECRET_KEY=... go test ./internal/storage/
func TestDeleteOlderThan(t *testing.T) {
	if os.Getenv("A09F_S3_TEST") != "1" {
		t.Skip("set A09F_S3_TEST=1 to run against the dev object store")
	}
	cfg := Config{
		Endpoint:  envOr("S3_ENDPOINT", "http://localhost:8333"),
		Region:    envOr("S3_REGION", "auto"),
		Bucket:    envOr("S3_BUCKET", "a09f-media"),
		AccessKey: os.Getenv("S3_ACCESS_KEY"),
		SecretKey: os.Getenv("S3_SECRET_KEY"),
	}
	// It writes and deletes files: never against a real bucket by accident
	// (e.g. .env pointing at R2) unless that is explicitly allowed.
	if u, err := url.Parse(cfg.Endpoint); err != nil || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1") {
		if os.Getenv("A09F_S3_TEST_ALLOW_REMOTE") != "1" {
			t.Skipf("S3_ENDPOINT %q is not local; set A09F_S3_TEST_ALLOW_REMOTE=1 to run against it", cfg.Endpoint)
		}
	}
	s := New(cfg)
	ctx := context.Background()
	prefix := "tmp/test-cleanup-" + time.Now().Format("150405.000000") + "/"
	if err := s.Put(ctx, prefix+"old.png", "image/png", []byte("x")); err != nil {
		t.Fatal(err)
	}
	keep := "keep-" + prefix + "other.png" // outside the prefix: never touched
	if err := s.Put(ctx, keep, "image/png", []byte("x")); err != nil {
		t.Fatal(err)
	}
	defer s.Delete(ctx, keep)

	// A cutoff in the past: the fresh file is younger, so it stays.
	if n, err := s.DeleteOlderThan(ctx, prefix, time.Now().Add(-time.Hour)); err != nil || n != 0 {
		t.Fatalf("young file removed: n=%d err=%v", n, err)
	}
	// A cutoff in the future: the file counts as old and goes.
	if n, err := s.DeleteOlderThan(ctx, prefix, time.Now().Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("old file not removed: n=%d err=%v", n, err)
	}
	if _, err := s.Get(ctx, prefix+"old.png", 10); err == nil {
		t.Fatal("old file still there")
	}
	if _, err := s.Get(ctx, keep, 10); err != nil {
		t.Fatalf("file outside the prefix was touched: %v", err)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
