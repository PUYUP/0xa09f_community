// Package remind runs what tells people that a day has come: a calibration
// that is due, parts that should have been back.
package remind

import (
	"context"
	"log/slog"
	"time"
)

// Batch is how many a round may take at once; a full one is followed by
// another right away.
const Batch = 100

// Every calls tell every so often until ctx ends. tell says how many it took;
// one that fails has marked nothing and is tried again next time. Several
// instances at once share the work (the queries skip what is locked).
func Every(ctx context.Context, every time.Duration, what string, tell func(context.Context) (int, error)) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		for {
			took, err := tell(ctx)
			if err != nil && ctx.Err() == nil {
				slog.Warn(what, "err", err)
			}
			if err != nil || took < Batch {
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
