package main

import (
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/imaging"
	"a09f/api/internal/storage"
)

// photoSizesDone marks, in the bucket, that every photo has its medium and
// small sizes: photos uploaded since get them at upload, so the backfill
// below runs once per bucket.
const photoSizesDone = "meta/photo-sizes-v1"

// backfillPhotoSizes makes the medium and small sizes (imaging.VariantKeys)
// of photos stored before there were any. It skips a photo that has them,
// so a restart halfway goes on where it stopped.
func backfillPhotoSizes(ctx context.Context, media *storage.Store, pool *pgxpool.Pool) {
	if _, err := media.Size(ctx, photoSizesDone); err == nil {
		return
	}
	rows, err := pool.Query(ctx, `SELECT key, thumb_key FROM media WHERE role = 'photo' AND thumb_key IS NOT NULL ORDER BY id DESC`)
	if err != nil {
		slog.Warn("photo sizes: listing photos", "err", err)
		return
	}
	type photo struct{ key, thumb string }
	var photos []photo
	for rows.Next() {
		var p photo
		if err := rows.Scan(&p.key, &p.thumb); err != nil {
			rows.Close()
			slog.Warn("photo sizes: listing photos", "err", err)
			return
		}
		photos = append(photos, p)
	}
	rows.Close()

	made, failed := 0, 0
	for _, p := range photos {
		if ctx.Err() != nil {
			return
		}
		v := imaging.VariantKeys(p.thumb)
		if len(v) != 2 {
			continue // not named after the convention: pages fall back to the thumbnail
		}
		if _, err := media.Size(ctx, v[1]); err == nil {
			continue
		}
		if err := makeSizes(ctx, media, p.key, v); err != nil {
			slog.Warn("photo sizes", "key", p.key, "err", err)
			failed++
			continue
		}
		made++
	}
	slog.Info("photo sizes: backfill", "photos", len(photos), "made", made, "failed", failed)
	if failed == 0 {
		_ = media.Put(ctx, photoSizesDone, "text/plain", []byte(time.Now().UTC().Format(time.RFC3339)))
	}
}

// logoSizesDone: as photoSizesDone, for the small logos.
const logoSizesDone = "meta/logo-sizes-v1"

// backfillLogoSizes makes the small size (imaging.LogoSmallKey) of the
// logos stored before there was one.
func backfillLogoSizes(ctx context.Context, media *storage.Store, pool *pgxpool.Pool) {
	if _, err := media.Size(ctx, logoSizesDone); err == nil {
		return
	}
	rows, err := pool.Query(ctx, `SELECT logo_key FROM workshops WHERE logo_key IS NOT NULL`)
	if err != nil {
		slog.Warn("logo sizes: listing logos", "err", err)
		return
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err == nil {
			keys = append(keys, k)
		}
	}
	rows.Close()
	made, failed := 0, 0
	for _, key := range keys {
		small := imaging.LogoSmallKey(key)
		if small == "" {
			continue
		}
		if _, err := media.Size(ctx, small); err == nil {
			continue
		}
		data, err := media.Get(ctx, key, imaging.MaxLogoBytes)
		if err == nil {
			var b []byte
			if b, err = imaging.LogoSmall(data); err == nil {
				err = media.Put(ctx, small, "image/png", b)
			}
		}
		if err != nil {
			slog.Warn("logo sizes", "key", key, "err", err)
			failed++
			continue
		}
		made++
	}
	slog.Info("logo sizes: backfill", "logos", len(keys), "made", made, "failed", failed)
	if failed == 0 {
		_ = media.Put(ctx, logoSizesDone, "text/plain", []byte(time.Now().UTC().Format(time.RFC3339)))
	}
}

func makeSizes(ctx context.Context, media *storage.Store, key string, v []string) error {
	data, err := media.Get(ctx, key, imaging.MaxPhotoBytes)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	medium, small, err := imaging.Variants(img)
	if err != nil {
		return err
	}
	// The small one last: its presence means the photo is done.
	if err := media.Put(ctx, v[0], "image/jpeg", medium); err != nil {
		return err
	}
	return media.Put(ctx, v[1], "image/jpeg", small)
}
