package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/imaging"
	"a09f/api/internal/storage"
)

// seedDrawings adds the drawings of a manifest (see drawingEntry) to demo
// logbook entries: the picture as a photo of the entry, the scene next to it,
// as the drawing editor saves them. Again with the same manifest, a drawing
// already there is left alone.
func seedDrawings(ctx context.Context, pool *pgxpool.Pool, media *storage.Store, manifest, workshop string) {
	if workshop == "" {
		log.Fatal("-drawings needs -workshop")
	}
	raw, err := os.ReadFile(manifest)
	if err != nil {
		log.Fatal(err)
	}
	var drawings []drawingEntry
	if err := json.Unmarshal(raw, &drawings); err != nil {
		log.Fatal(err)
	}
	dir := filepath.Dir(manifest)
	added := 0
	for _, d := range drawings {
		// The entry it belongs to, or (no match given) the item itself.
		var content, asset int64
		err := pool.QueryRow(ctx, `
			SELECT CASE WHEN $4::text = '' THEN a.content_id ELSE e.content_id END, a.id FROM assets a
			JOIN workshops w ON w.id = a.workshop_id LEFT JOIN asset_log_entries e ON e.asset_id = a.id
			WHERE w.slug = $1 AND (extract(microseconds FROM a.created_at)::bigint % 1000000) = $2
			  AND $3 IN (a.name, concat_ws(' ', a.brand, a.model)) AND ($4 = '' OR e.body LIKE '%' || $4 || '%' OR e.title = $4)
			ORDER BY e.created_at, e.id LIMIT 1`, workshop, demoMark, d.Item, d.Match).Scan(&content, &asset)
		if err == pgx.ErrNoRows {
			log.Printf("%s, %q: no such demo item or entry, skipped", d.Item, d.Match)
			continue
		} else if err != nil {
			log.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(d.Image), filepath.Ext(d.Image))
		base := fmt.Sprintf("logs/%d/demo-draw-%d-%s", asset, content, name)
		if d.Match == "" {
			base = fmt.Sprintf("assets/%d/demo-%s", asset, name)
		}
		key, thumb := base+".jpg", base+"-thumb.jpg"
		var there bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM media WHERE key = $1)`, key).Scan(&there); err != nil {
			log.Fatal(err)
		}
		if there {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.Base(d.Image)))
		if err != nil {
			log.Fatal(err)
		}
		var scene []byte // none: a photo, not a drawing
		if d.Scene != "" {
			if scene, err = os.ReadFile(filepath.Join(dir, filepath.Base(d.Scene))); err != nil {
				log.Fatal(err)
			}
			if len(scene) > imaging.MaxSceneBytes || !json.Valid(scene) {
				log.Fatalf("%s: not a scene the editor would save", d.Scene)
			}
		}
		photo, err := imaging.ProcessPhoto(data)
		if err != nil {
			log.Fatalf("%s: %v", d.Image, err)
		}
		putPhoto(ctx, media, key, thumb, photo)
		if scene != nil {
			if err := media.Put(ctx, imaging.SceneKey(key), "application/json", scene); err != nil {
				log.Fatal(err)
			}
		}
		// Added a little after the entry was written, by whoever wrote it.
		if _, err := pool.Exec(ctx, `
			INSERT INTO media (content_id, role, key, thumb_key, width, height, caption, scene, position, created_by, created_at)
			SELECT c.id, 'photo', $2, $3, $4, $5, $6, $7,
			       (SELECT coalesce(max(m.position), 0) + 1 FROM media m WHERE m.content_id = c.id AND m.role = 'photo'),
			       c.author_id, c.created_at + interval '10 minutes'
			FROM contents c WHERE c.id = $1`,
			content, key, thumb, photo.Width, photo.Height, d.Caption, scene != nil); err != nil {
			log.Fatal(err)
		}
		added++
	}
	fmt.Printf("Added %d drawings and photos to %s.\n", added, workshop)
}
