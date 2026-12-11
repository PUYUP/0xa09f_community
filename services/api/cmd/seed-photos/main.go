// Command seed-photos adds photos to the demo inventory made by
// scripts/seed_demo_workshop.py, or removes them again. Development only.
//
//	API_DEBUG=true go run ./cmd/seed-photos -manifest photos/manifest.json
//	API_DEBUG=true go run ./cmd/seed-photos -remove -workshop 0xa09f-lab-hsyx
//
// The manifest lists {asset_id, file, caption}; files sit next to it. Each
// photo goes through the same processing as an upload (format check,
// orientation, metadata stripped, large + thumbnail JPEGs) and is stored in
// the configured object store. Only demo assets (created_at microseconds
// 424242) are touched, so real items are never changed.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"a09f/api/internal/config"
	"a09f/api/internal/db"
	"a09f/api/internal/imaging"
	"a09f/api/internal/storage"
)

const demoMark = 424242

type entry struct {
	AssetID int64  `json:"asset_id"`
	File    string `json:"file"`
	Caption string `json:"caption"`
}

func main() {
	manifest := flag.String("manifest", "", "manifest.json to add photos from")
	remove := flag.Bool("remove", false, "remove the photos of the demo assets instead")
	workshop := flag.String("workshop", "", "workshop slug (with -remove)")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if !cfg.Debug {
		log.Fatal("development only: set API_DEBUG=true")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	media := storage.New(cfg.S3)

	if *remove {
		rows, err := pool.Query(ctx, `
			SELECT p.id, p.key, p.thumb_key FROM asset_photos p
			JOIN assets a ON a.id = p.asset_id JOIN workshops w ON w.id = a.workshop_id
			WHERE w.slug = $1 AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2`, *workshop, demoMark)
		if err != nil {
			log.Fatal(err)
		}
		type photo struct {
			id         int64
			key, thumb string
		}
		var photos []photo
		for rows.Next() {
			var p photo
			if err := rows.Scan(&p.id, &p.key, &p.thumb); err != nil {
				log.Fatal(err)
			}
			photos = append(photos, p)
		}
		rows.Close()
		for _, p := range photos {
			_ = media.Delete(ctx, p.key)
			_ = media.Delete(ctx, p.thumb)
			if _, err := pool.Exec(ctx, `DELETE FROM asset_photos WHERE id = $1`, p.id); err != nil {
				log.Fatal(err)
			}
		}
		fmt.Printf("Removed %d demo photos (and their files) from %s.\n", len(photos), *workshop)
		return
	}

	raw, err := os.ReadFile(*manifest)
	if err != nil {
		log.Fatal(err)
	}
	var entries []entry
	if err := json.Unmarshal(raw, &entries); err != nil {
		log.Fatal(err)
	}
	dir := filepath.Dir(*manifest)
	added, skipped := 0, 0
	for _, e := range entries {
		var demo bool
		if err := pool.QueryRow(ctx, `SELECT (extract(microseconds FROM created_at)::bigint % 1000000) = $2 FROM assets WHERE id = $1`,
			e.AssetID, demoMark).Scan(&demo); err != nil || !demo {
			log.Printf("asset %d: not a demo asset, skipped", e.AssetID)
			skipped++
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.Base(e.File)))
		if err != nil {
			log.Fatal(err)
		}
		photo, err := imaging.ProcessPhoto(data)
		if err != nil {
			log.Printf("asset %d, %s: %v, skipped", e.AssetID, e.File, err)
			skipped++
			continue
		}
		base := fmt.Sprintf("assets/%d/demo-%s", e.AssetID, filepath.Base(e.File[:len(e.File)-len(filepath.Ext(e.File))]))
		key, thumb := base+".jpg", base+"-thumb.jpg"
		if err := media.Put(ctx, key, "image/jpeg", photo.Large); err != nil {
			log.Fatal(err)
		}
		if err := media.Put(ctx, thumb, "image/jpeg", photo.Thumb); err != nil {
			log.Fatal(err)
		}
		// Taken a little after the item was added, by whoever added it.
		if _, err := pool.Exec(ctx, `
			INSERT INTO asset_photos (asset_id, key, thumb_key, width, height, caption, position, created_by, created_at)
			SELECT a.id, $2, $3, $4, $5, $6,
			       (SELECT coalesce(max(position), 0) + 1 FROM asset_photos WHERE asset_id = a.id),
			       a.created_by, a.created_at + interval '20 minutes'
			FROM assets a WHERE a.id = $1`,
			e.AssetID, key, thumb, photo.Width, photo.Height, e.Caption); err != nil {
			log.Fatal(err)
		}
		added++
	}
	fmt.Printf("Added %d photos (%d skipped).\n", added, skipped)
}
