package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/imaging"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// Logo upload, in three steps:
//
//  1. POST   /v1/workshops/:slug/logo/upload  {content_type, size}
//     -> a presigned PUT for a temporary key (admin+)
//  2. the browser PUTs the file straight to the object store
//  3. PUT    /v1/workshops/:slug/logo          {key}
//     -> the API reads it back, checks and crops it, stores a 256x256 PNG
//
// DELETE /v1/workshops/:slug/logo goes back to the initials badge.

var logoTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/webp": true}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func tmpLogoPrefix(workshopID int64) string { return fmt.Sprintf("tmp/workshop-logo/%d/", workshopID) }

// POST /v1/workshops/:slug/logo/upload
func (s *Server) presignWorkshopLogo(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if !logoTypes[in.ContentType] {
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a PNG, JPEG or WebP image.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxLogoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "The image can be at most 5 MB.")
		return
	}
	key := tmpLogoPrefix(wc.w.ID) + randomHex(16)
	up, err := s.store.PresignPut(c.Request.Context(), key, in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, up)
}

// PUT /v1/workshops/:slug/logo {"key": "tmp/workshop-logo/<id>/<random>"}
func (s *Server) setWorkshopLogo(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	var in struct {
		Key string `json:"key"`
	}
	// Only a temporary upload made for this workshop is accepted.
	if c.ShouldBindJSON(&in) != nil || !strings.HasPrefix(in.Key, tmpLogoPrefix(wc.w.ID)) ||
		strings.Contains(in.Key, "..") || len(in.Key) > 200 {
		apiError(c, http.StatusBadRequest, "invalid_key", "Upload the image first.")
		return
	}
	ctx := c.Request.Context()
	raw, err := s.store.Get(ctx, in.Key, imaging.MaxLogoBytes)
	if err != nil {
		apiError(c, http.StatusBadRequest, "upload_missing", "The upload did not arrive. Please try again.")
		return
	}
	defer s.deleteQuietly(in.Key)

	logo, err := imaging.Logo(raw)
	if err != nil {
		if errors.Is(err, imaging.ErrNotAnImage) || errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrTooSmall) {
			apiError(c, http.StatusBadRequest, "invalid_image", capitalize(err.Error())+".")
			return
		}
		internalError(c, err)
		return
	}

	small, err := imaging.LogoSmall(logo)
	if err != nil {
		internalError(c, err)
		return
	}
	key := fmt.Sprintf("workshops/%d/logo-%s.png", wc.w.ID, randomHex(8))
	if err := s.store.Put(ctx, key, "image/png", logo); err != nil {
		internalError(c, err)
		return
	}
	if err := s.store.Put(ctx, imaging.LogoSmallKey(key), "image/png", small); err != nil {
		s.deleteQuietly(key)
		internalError(c, err)
		return
	}
	old, err := s.q.SetWorkshopLogo(ctx, store.SetWorkshopLogoParams{ID: wc.w.ID, LogoKey: pgtype.Text{String: key, Valid: true}})
	if err != nil {
		s.deleteQuietly(key)
		internalError(c, err)
		return
	}
	if old.Valid {
		s.deleteQuietly(old.String)
	}
	wc.w.LogoKey = pgtype.Text{String: key, Valid: true}
	c.JSON(http.StatusOK, s.toWorkshopResponse(wc.w, wc.role))
}

// DELETE /v1/workshops/:slug/logo
func (s *Server) deleteWorkshopLogo(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	old, err := s.q.SetWorkshopLogo(c.Request.Context(), store.SetWorkshopLogoParams{ID: wc.w.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if old.Valid {
		s.deleteQuietly(old.String)
	}
	c.Status(http.StatusNoContent)
}

// deleteQuietly removes a file in the background; a leftover file is
// harmless (keys are random and never reused), so failures are only logged.
// A photo's thumbnail takes its other sizes (medium, small) with it, and a
// logo its small one.
func (s *Server) deleteQuietly(key string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		keys := append([]string{key}, imaging.VariantKeys(key)...)
		if k := imaging.LogoSmallKey(key); k != "" {
			keys = append(keys, k)
		}
		if k := imaging.SceneKey(key); k != "" { // a drawing's scene, if it is one
			keys = append(keys, k)
		}
		for _, k := range keys {
			if err := s.store.Delete(ctx, k); err != nil {
				slog.Warn("delete object", "key", k, "err", err)
			}
		}
	}()
}

// putPhoto stores a processed photo: the large image under key, the
// thumbnail under thumbKey and the other sizes named after it. On failure
// what was stored is removed again.
func (s *Server) putPhoto(ctx context.Context, key, thumbKey string, photo imaging.Photo) error {
	v := imaging.VariantKeys(thumbKey)
	if len(v) != 2 {
		return fmt.Errorf("thumbnail key %q does not end in -thumb.jpg", thumbKey)
	}
	if err := s.store.Put(ctx, key, "image/jpeg", photo.Large); err != nil {
		return err
	}
	for _, f := range []struct {
		key  string
		data []byte
	}{{thumbKey, photo.Thumb}, {v[0], photo.Medium}, {v[1], photo.Small}} {
		if err := s.store.Put(ctx, f.key, "image/jpeg", f.data); err != nil {
			s.deleteQuietly(key)
			s.deleteQuietly(thumbKey)
			return err
		}
	}
	return nil
}
