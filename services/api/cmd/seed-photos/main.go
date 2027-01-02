// Command seed-photos adds photos to the demo inventory made by
// scripts/seed_demo_workshop.py, or removes them again. Development only.
//
//	API_DEBUG=true go run ./cmd/seed-photos -manifest photos/manifest.json
//	API_DEBUG=true go run ./cmd/seed-photos -remove -workshop 0xa09f-lab-hsyx
//	API_DEBUG=true go run ./cmd/seed-photos -log-manifest logphotos/manifest.json -workshop 0xa09f-lab-hsyx
//	API_DEBUG=true go run ./cmd/seed-photos -remove-log -workshop 0xa09f-lab-hsyx
//	API_DEBUG=true go run ./cmd/seed-photos -before-after -workshop 0xa09f-lab-hsyx
//	API_DEBUG=true go run ./cmd/seed-photos -drawings drawings/manifest.json -workshop 0xa09f-lab-hsyx
//	API_DEBUG=true go run ./cmd/seed-photos -avatars ../../scripts/demo_avatars
//	API_DEBUG=true go run ./cmd/seed-photos -remove-avatars
//
// -avatars gives the demo people of scripts/seed_demo_community.py (ids from
// 900001) the profile photo <handle>.png in that folder: illustrations, as
// they are not real people.
//
// -before-after gives the demo repairs finished ("done") that have a photo
// of the item and an earlier logbook photo an "after" photo on the entry
// that finished them: a copy of the item's cover (its own files, so removing
// the entry never removes the item's photo). -remove-log removes them too.
//
// The drawings manifest lists {item, match, image, scene, caption}:
// drawings made in the drawing editor (its exported picture and its
// Excalidraw scene), each added to the first demo logbook entry of that
// demo item (its name, or brand and model) whose text contains `match`, so they open again in the editor
// (Edit drawing). -remove-log removes them too. Without a scene it is a photo;
// without `match` it goes to the item itself (-remove removes it), and `match`
// may also be the entry's title. The demo garage's pictures are listed like
// this, in scripts/demo_garage/pictures.json.
//
// The logbook manifest lists {match, file, caption}: the photo goes to demo
// logbook entries whose text contains `match` (a few per photo, each entry at
// most one demo photo), as if taken just after the entry was written.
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
	"strings"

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

type logPhotoEntry struct {
	Match   string `json:"match"`
	File    string `json:"file"`
	Caption string `json:"caption"`
}

type drawingEntry struct {
	Item    string `json:"item"`  // its name, or brand and model
	Match   string `json:"match"` // text or title of the entry; empty: the item itself
	Image   string `json:"image"`
	Scene   string `json:"scene"` // empty: a photo
	Caption string `json:"caption"`
}

// entriesPerPhoto: how many matching logbook entries one photo goes to.
const entriesPerPhoto = 2

func main() {
	manifest := flag.String("manifest", "", "manifest.json to add photos from")
	remove := flag.Bool("remove", false, "remove the photos of the demo assets instead")
	workshop := flag.String("workshop", "", "workshop slug (with -remove, -log-manifest, -remove-log)")
	logManifest := flag.String("log-manifest", "", "manifest.json of logbook photos to add")
	removeLog := flag.Bool("remove-log", false, "remove the photos of the demo logbook entries instead")
	beforeAfter := flag.Bool("before-after", false, "give finished demo repairs an after photo (a copy of their cover)")
	drawings := flag.String("drawings", "", "manifest.json of drawings to add to demo logbook entries (with -workshop)")
	avatars := flag.String("avatars", "", "folder of <handle>.png profile photos for the demo people")
	removeAvatarsFlag := flag.Bool("remove-avatars", false, "remove the demo people's profile photos instead")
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

	if *avatars != "" {
		seedAvatars(ctx, pool, media, *avatars)
		return
	}
	if *removeAvatarsFlag {
		removeAvatars(ctx, pool, media)
		return
	}

	if *removeLog {
		rows, err := pool.Query(ctx, `
			SELECT p.id, p.key, p.thumb_key FROM media p
			JOIN asset_log_entries e ON e.content_id = p.content_id
			JOIN assets a ON a.id = e.asset_id JOIN workshops w ON w.id = a.workshop_id
			WHERE p.role = 'photo' AND w.slug = $1 AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2`, *workshop, demoMark)
		if err != nil {
			log.Fatal(err)
		}
		n := 0
		for rows.Next() {
			var id int64
			var key, thumb string
			if err := rows.Scan(&id, &key, &thumb); err != nil {
				log.Fatal(err)
			}
			deletePhoto(ctx, media, key, thumb)
			n++
		}
		rows.Close()
		if _, err := pool.Exec(ctx, `
			DELETE FROM media p USING asset_log_entries e, assets a, workshops w
			WHERE p.role = 'photo' AND e.content_id = p.content_id AND a.id = e.asset_id AND w.id = a.workshop_id AND w.slug = $1
			  AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2`, *workshop, demoMark); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Removed %d demo logbook photos (and their files) from %s.\n", n, *workshop)
		return
	}

	if *beforeAfter {
		rows, err := pool.Query(ctx, `
			SELECT DISTINCT ON (a.id) a.id, e.id, ph.key, ph.thumb_key, ph.width, ph.height
			FROM assets a
			JOIN workshops w ON w.id = a.workshop_id
			JOIN asset_log_entries e ON e.asset_id = a.id AND e.status = 'done'
			JOIN media ph ON ph.content_id = a.content_id AND ph.role = 'photo'
			WHERE w.slug = $1 AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2
			  AND NOT EXISTS (SELECT 1 FROM media p WHERE p.content_id = e.content_id AND p.role = 'photo')
			  AND EXISTS (SELECT 1 FROM media p JOIN asset_log_entries pe ON pe.content_id = p.content_id
			              WHERE pe.asset_id = a.id AND p.role = 'photo' AND p.created_at <= e.created_at)
			ORDER BY a.id, e.created_at DESC, ph.position, ph.id`, *workshop, demoMark)
		if err != nil {
			log.Fatal(err)
		}
		type pick struct {
			asset, entry int64
			key, thumb   string
			w, h         int32
		}
		var picks []pick
		for rows.Next() {
			var p pick
			if err := rows.Scan(&p.asset, &p.entry, &p.key, &p.thumb, &p.w, &p.h); err != nil {
				log.Fatal(err)
			}
			picks = append(picks, p)
		}
		rows.Close()
		added := 0
		for i, p := range picks {
			base := fmt.Sprintf("logs/%d/after-%d-%d", p.asset, p.entry, i)
			if err := media.Copy(ctx, p.key, base+".jpg", "image/jpeg"); err != nil {
				log.Fatal(err)
			}
			if err := media.Copy(ctx, p.thumb, base+"-thumb.jpg", "image/jpeg"); err != nil {
				log.Fatal(err)
			}
			for i, k := range imaging.VariantKeys(base + "-thumb.jpg") {
				if src := imaging.VariantKeys(p.thumb); len(src) == 2 {
					_ = media.Copy(ctx, src[i], k, "image/jpeg")
				}
			}
			if _, err := pool.Exec(ctx, `
				INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, created_at)
				SELECT e.content_id, 'photo', $2, $3, $4, $5, 'Finished', e.created_at FROM asset_log_entries e WHERE e.id = $1`,
				p.entry, base+".jpg", base+"-thumb.jpg", p.w, p.h); err != nil {
				log.Fatal(err)
			}
			added++
		}
		fmt.Printf("Gave %d finished demo repairs in %s an after photo.\n", added, *workshop)
		return
	}

	if *drawings != "" {
		seedDrawings(ctx, pool, media, *drawings, *workshop)
		return
	}

	if *logManifest != "" {
		raw, err := os.ReadFile(*logManifest)
		if err != nil {
			log.Fatal(err)
		}
		var photos []logPhotoEntry
		if err := json.Unmarshal(raw, &photos); err != nil {
			log.Fatal(err)
		}
		dir := filepath.Dir(*logManifest)
		added := 0
		for i, ph := range photos {
			data, err := os.ReadFile(filepath.Join(dir, filepath.Base(ph.File)))
			if err != nil {
				log.Fatal(err)
			}
			photo, err := imaging.ProcessPhoto(data)
			if err != nil {
				log.Printf("%s: %v, skipped", ph.File, err)
				continue
			}
			// Demo entries matching the text that have no photo yet, spread over the year.
			rows, err := pool.Query(ctx, `
				SELECT e.id, e.asset_id FROM asset_log_entries e
				JOIN assets a ON a.id = e.asset_id JOIN workshops w ON w.id = a.workshop_id
				WHERE w.slug = $1 AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2
				  AND e.body LIKE '%' || $3 || '%'
				  AND NOT EXISTS (SELECT 1 FROM media p WHERE p.content_id = e.content_id AND p.role = 'photo')
				ORDER BY md5(e.id::text || $4::text) LIMIT $5`, *workshop, demoMark, ph.Match, fmt.Sprint(i), entriesPerPhoto)
			if err != nil {
				log.Fatal(err)
			}
			type target struct{ entry, asset int64 }
			var targets []target
			for rows.Next() {
				var t target
				if err := rows.Scan(&t.entry, &t.asset); err != nil {
					log.Fatal(err)
				}
				targets = append(targets, t)
			}
			rows.Close()
			for _, t := range targets {
				base := fmt.Sprintf("logs/%d/demo-%d-%s", t.asset, t.entry, strings.TrimSuffix(filepath.Base(ph.File), filepath.Ext(ph.File)))
				key, thumb := base+".jpg", base+"-thumb.jpg"
				putPhoto(ctx, media, key, thumb, photo)
				if _, err := pool.Exec(ctx, `
					INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, created_by, created_at)
					SELECT e.content_id, 'photo', $2, $3, $4, $5, $6, e.created_by, e.created_at + interval '5 minutes'
					FROM asset_log_entries e WHERE e.id = $1`,
					t.entry, key, thumb, photo.Width, photo.Height, ph.Caption); err != nil {
					log.Fatal(err)
				}
				added++
			}
		}
		fmt.Printf("Added %d photos to demo logbook entries of %s.\n", added, *workshop)
		return
	}

	if *remove {
		rows, err := pool.Query(ctx, `
			SELECT p.id, p.key, p.thumb_key FROM media p
			JOIN assets a ON a.content_id = p.content_id JOIN workshops w ON w.id = a.workshop_id
			WHERE p.role = 'photo' AND w.slug = $1 AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2`, *workshop, demoMark)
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
			deletePhoto(ctx, media, p.key, p.thumb)
			if _, err := pool.Exec(ctx, `DELETE FROM media WHERE id = $1`, p.id); err != nil {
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
		putPhoto(ctx, media, key, thumb, photo)
		// Taken a little after the item was added, by whoever added it.
		if _, err := pool.Exec(ctx, `
			INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, position, created_by, created_at)
			SELECT a.content_id, 'photo', $2, $3, $4, $5, $6,
			       (SELECT coalesce(max(m.position), 0) + 1 FROM media m WHERE m.content_id = a.content_id AND m.role = 'photo'),
			       a.created_by, a.created_at + interval '20 minutes'
			FROM assets a WHERE a.id = $1`,
			e.AssetID, key, thumb, photo.Width, photo.Height, e.Caption); err != nil {
			log.Fatal(err)
		}
		added++
	}
	fmt.Printf("Added %d photos (%d skipped).\n", added, skipped)
}

// putPhoto stores every size of a processed photo (see imaging.VariantKeys).
func putPhoto(ctx context.Context, media *storage.Store, key, thumb string, photo imaging.Photo) {
	v := imaging.VariantKeys(thumb)
	for _, f := range []struct {
		key  string
		data []byte
	}{{key, photo.Large}, {thumb, photo.Thumb}, {v[0], photo.Medium}, {v[1], photo.Small}} {
		if err := media.Put(ctx, f.key, "image/jpeg", f.data); err != nil {
			log.Fatal(err)
		}
	}
}

// deletePhoto removes every size of a stored photo, and its drawing's scene if it has one.
func deletePhoto(ctx context.Context, media *storage.Store, key, thumb string) {
	for _, k := range append([]string{key, thumb, imaging.SceneKey(key)}, imaging.VariantKeys(thumb)...) {
		if k == "" {
			continue
		}
		_ = media.Delete(ctx, k)
	}
}
