// Package sentout tells a workshop when parts of a vehicle should have been
// back from who works on them: its owner and admins, and whoever wrote it
// down. Once for each promised day, the day after it.
package sentout

import (
	"context"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/notify"
	"a09f/api/internal/paths"
	"a09f/api/internal/remind"
	"a09f/api/internal/store"
)

// Run looks every so often until ctx ends.
func Run(ctx context.Context, pool *pgxpool.Pool, n *notify.Notifier, every time.Duration) {
	remind.Every(ctx, every, "parts that should be back", func(ctx context.Context) (int, error) { return tell(ctx, pool, n) })
}

func tell(ctx context.Context, pool *pgxpool.Pool, n *notify.Notifier) (int, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	q := store.New(tx)
	late, err := q.TakeOverdueSentOut(ctx)
	if err != nil {
		return 0, err
	}
	for _, o := range late {
		if o.LeftOut == 0 { // all back meanwhile
			continue
		}
		people, err := q.CalibrationPeople(ctx, store.CalibrationPeopleParams{WorkshopID: o.WorkshopID, Writer: o.CreatedBy})
		if err != nil {
			return 0, err
		}
		data := map[string]string{"item_name": o.AssetName, "item_section": paths.Section(o.AssetKind), "item_id": strconv.FormatInt(o.AssetID, 10),
			"workshop_slug": o.WorkshopSlug, "workshop_name": o.WorkshopName, "shop": o.Shop, "parts": strconv.Itoa(int(o.LeftOut)), "promised_on": o.PromisedOn.Time.Format(time.DateOnly)}
		for _, to := range people {
			if err := n.Add(ctx, tx, notify.Input{Recipient: to, Kind: notify.SentOutOverdue, ItemID: o.AssetID, SecondaryID: o.ID, Data: data}); err != nil {
				return 0, err
			}
		}
	}
	return len(late), tx.Commit(ctx)
}
