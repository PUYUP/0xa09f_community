// Package calibration tells a workshop when a tool's calibration is due: its
// owner and admins, and whoever wrote the last one down. Once for each date,
// two weeks ahead (TakeDueCalibrations): there is time to send it away.
package calibration

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/notify"
	"a09f/api/internal/paths"
	"a09f/api/internal/store"
)

// batch: calibrations taken in one transaction (TakeDueCalibrations).
const batch = 100

// Run looks every so often until ctx ends. Several instances at once share
// the work.
func Run(ctx context.Context, pool *pgxpool.Pool, n *notify.Notifier, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		for {
			told, err := tell(ctx, pool, n)
			if err != nil && ctx.Err() == nil {
				slog.Warn("calibrations due", "err", err) // nothing was marked told: again next time
			}
			if err != nil || told < batch {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func tell(ctx context.Context, pool *pgxpool.Pool, n *notify.Notifier) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	q := store.New(tx)
	due, err := q.TakeDueCalibrations(ctx)
	if err != nil {
		return 0, err
	}
	for _, d := range due {
		if !d.Current { // calibrated again since, or retired
			continue
		}
		people, err := q.CalibrationPeople(ctx, store.CalibrationPeopleParams{WorkshopID: d.WorkshopID, Writer: d.CreatedBy})
		if err != nil {
			return 0, err
		}
		data := map[string]string{"item_name": Name(d.AssetName, d.Label, int(d.Units)), "item_section": paths.Section("tool"), "item_id": strconv.FormatInt(d.AssetID, 10),
			"workshop_slug": d.WorkshopSlug, "workshop_name": d.WorkshopName, "due_on": d.DueOn.Time.Format(time.DateOnly)}
		for _, to := range people {
			if err := n.Add(ctx, tx, notify.Input{Recipient: to, Kind: notify.CalibrationDue, ItemID: d.AssetID, SecondaryID: d.UnitID, Data: data}); err != nil {
				return 0, err
			}
		}
	}
	return len(due), tx.Commit(ctx)
}

// Name of a unit among several: "Fluke 87V (Bench)".
func Name(tool, unit string, units int) string {
	if units < 2 || unit == "" {
		return tool
	}
	return fmt.Sprintf("%s (%s)", tool, unit)
}
