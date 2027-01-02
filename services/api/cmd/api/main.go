// Command api is the a09f Go API.
//
//	api          migrate, then serve
//	api migrate  migrate only, then exit
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/calibration"
	"a09f/api/internal/config"
	"a09f/api/internal/db"
	"a09f/api/internal/digest"
	"a09f/api/internal/httpapi"
	"a09f/api/internal/imaging"
	"a09f/api/internal/jobs"
	"a09f/api/internal/mail"
	"a09f/api/internal/news"
	"a09f/api/internal/notify"
	"a09f/api/internal/sentout"
	"a09f/api/internal/storage"
	"a09f/api/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		return nil
	}

	verifier, err := authn.NewVerifier(cfg.JWTPublicKeyFile, cfg.JWTIssuer, cfg.JWTAudience)
	if err != nil {
		return err
	}

	// Background jobs (emails) run in this same process.
	digest.GroupableKinds = notify.GroupableKinds()
	queue, err := jobs.NewClient(pool, mail.New(cfg.SMTP), cfg.FrontendURL)
	if err != nil {
		return err
	}
	if err := queue.Start(ctx); err != nil {
		return err
	}
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = queue.Stop(stopCtx)
	}()

	media := storage.New(cfg.S3)
	if cfg.S3CreateBucket {
		if err := media.EnsureBucket(ctx); err != nil {
			return fmt.Errorf("object storage: %w", err)
		}
	}

	go cleanAbandonedUploads(ctx, media, store.New(pool))
	// What is new, to who follows it: a moment after it was written (people
	// take things back). In development at once.
	every, wait := time.Minute, 2*time.Minute
	if cfg.Debug {
		every, wait = time.Second, time.Second
	}
	go news.Run(ctx, pool, every, wait)
	// Tools due for calibration, to who keeps them.
	look := time.Hour
	if cfg.Debug {
		look = time.Second
	}
	go calibration.Run(ctx, pool, notify.New(store.New(pool), queue, cfg.FrontendURL), look)
	// Parts of a vehicle that should have been back, likewise.
	go sentout.Run(ctx, pool, notify.New(store.New(pool), queue, cfg.FrontendURL), look)
	go func() {
		backfillPhotoSizes(ctx, media, pool)
		backfillLogoSizes(ctx, media, pool)
	}()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.New(pool, verifier, queue, media, cfg.FrontendURL).Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", cfg.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
	return nil
}

// cleanAbandonedUploads deletes temporary uploads (tmp/: presigned uploads
// that were never confirmed, e.g. a tab closed mid-way) older than a day,
// and photos processed for a post that was never shared (rows in media on
// no content, held by nothing), once at start and then every hour. Running
// on several instances at once is harmless. Works on any S3 store, no
// bucket lifecycle rule needed.
func cleanAbandonedUploads(ctx context.Context, media *storage.Store, q *store.Queries) {
	const maxAge = 24 * time.Hour
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		n, err := media.DeleteOlderThan(ctx, "tmp/", time.Now().Add(-maxAge))
		if err != nil && ctx.Err() == nil {
			slog.Warn("cleaning abandoned uploads", "err", err)
		} else if n > 0 {
			slog.Info("cleaned abandoned uploads", "removed", n)
		}
		if stray, err := q.DeleteStrayPhotos(ctx, time.Now().Add(-maxAge)); err != nil && ctx.Err() == nil {
			slog.Warn("cleaning unused photos", "err", err)
		} else if len(stray) > 0 {
			for _, p := range stray {
				_ = media.Delete(ctx, p.Key)
				if k := imaging.SceneKey(p.Key); k != "" {
					_ = media.Delete(ctx, k)
				}
				if p.ThumbKey != "" {
					_ = media.Delete(ctx, p.ThumbKey)
					for _, k := range imaging.VariantKeys(p.ThumbKey) {
						_ = media.Delete(ctx, k)
					}
				}
			}
			slog.Info("cleaned unused photos", "removed", len(stray))
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
