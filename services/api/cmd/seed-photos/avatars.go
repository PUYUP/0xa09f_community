package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/imaging"
	"a09f/api/internal/storage"
)

// The demo people of scripts/seed_demo_community.py: only they get or lose a
// demo profile photo, so real members are never changed.
const firstDemoPerson, lastDemoPerson = 900001, 900099

// seedAvatars gives each demo person the photo <handle>.png in dir, processed
// like an upload (square, 256 px PNG plus a 128 px one, metadata dropped).
// A photo they already have is replaced, its files removed.
func seedAvatars(ctx context.Context, pool *pgxpool.Pool, media *storage.Store, dir string) {
	files, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil || len(files) == 0 {
		log.Fatalf("no .png files in %s", dir)
	}
	n := 0
	for _, f := range files {
		handle := strings.TrimSuffix(filepath.Base(f), ".png")
		var id int64
		err := pool.QueryRow(ctx, `SELECT user_id FROM profiles WHERE handle = $1 AND user_id BETWEEN $2 AND $3`,
			handle, firstDemoPerson, lastDemoPerson).Scan(&id)
		if err != nil {
			fmt.Printf("skip %s: not a demo person here\n", handle)
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		big, err := imaging.Logo(raw)
		if err != nil {
			log.Fatalf("%s: %v", f, err)
		}
		small, err := imaging.LogoSmall(big)
		if err != nil {
			log.Fatal(err)
		}
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		key := fmt.Sprintf("profiles/%d/avatar-%s.png", id, hex.EncodeToString(b))
		if err := media.Put(ctx, key, "image/png", big); err != nil {
			log.Fatal(err)
		}
		if err := media.Put(ctx, imaging.LogoSmallKey(key), "image/png", small); err != nil {
			log.Fatal(err)
		}
		var old *string
		err = pool.QueryRow(ctx, `
			WITH avatar AS (INSERT INTO media (role, key, created_by) VALUES ('avatar', $2, $1) RETURNING key)
			UPDATE profiles p SET avatar_key = (SELECT key FROM avatar)
			FROM (SELECT avatar_key AS old_key FROM profiles WHERE user_id = $1) prev
			WHERE p.user_id = $1 RETURNING prev.old_key`, id, key).Scan(&old)
		if err != nil {
			log.Fatal(err)
		}
		if old != nil {
			deleteAvatarFiles(ctx, media, *old)
		}
		n++
	}
	fmt.Printf("Gave %d demo people a profile photo.\n", n)
}

// removeAvatars takes the demo people's profile photos away again.
func removeAvatars(ctx context.Context, pool *pgxpool.Pool, media *storage.Store) {
	rows, err := pool.Query(ctx, `
		WITH prev AS (SELECT user_id, avatar_key FROM profiles WHERE user_id BETWEEN $1 AND $2 AND avatar_key IS NOT NULL FOR UPDATE)
		UPDATE profiles p SET avatar_key = NULL FROM prev WHERE p.user_id = prev.user_id RETURNING prev.avatar_key`,
		firstDemoPerson, lastDemoPerson)
	if err != nil {
		log.Fatal(err)
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			log.Fatal(err)
		}
		keys = append(keys, k)
	}
	rows.Close()
	for _, k := range keys {
		deleteAvatarFiles(ctx, media, k)
	}
	fmt.Printf("Removed %d demo profile photos.\n", len(keys))
}

func deleteAvatarFiles(ctx context.Context, media *storage.Store, key string) {
	for _, k := range []string{key, imaging.LogoSmallKey(key)} {
		if err := media.Delete(ctx, k); err != nil {
			log.Printf("delete %s: %v", k, err)
		}
	}
}
