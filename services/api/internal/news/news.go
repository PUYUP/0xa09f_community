// Package news tells people what happened with what they follow (follows,
// 00066): an item, a workshop, a model or a person.
//
// Everything that happens is in activities already. Every minute the new
// ones are taken (Run), a moment after they were made, so that what is taken
// back at once reaches nobody. They become one unread line per follow under
// the bell ("4 updates from Tube Lab"), however much happens there, and once
// a day one email with the lines not looked at yet (mail.go), unless turned
// off in Email settings.
package news

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/paths"
	"a09f/api/internal/store"
)

// Kind is its notification kind (notify/registry.go).
const Kind = "follow.news"

// batch: activities looked at in one transaction.
const batch = 200

// Run tells followers until ctx ends: every so often, what is older than wait.
// Several instances at once share the work.
func Run(ctx context.Context, pool *pgxpool.Pool, every, wait time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		for {
			n, err := tell(ctx, pool, time.Now().Add(-wait))
			if err != nil && ctx.Err() == nil {
				slog.Warn("telling followers", "err", err) // nothing was marked told: again next time
			}
			if err != nil || n < batch {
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

// tell takes what happened until then and adds it to its followers' lines.
func tell(ctx context.Context, pool *pgxpool.Pool, until time.Time) (int, error) {
	var n int
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := store.New(tx)
		ids, err := q.TakeUntold(ctx, store.TakeUntoldParams{Until: until, MaxRows: batch})
		if err != nil || len(ids) == 0 {
			return err
		}
		n = len(ids)
		rows, err := q.NewsFor(ctx, ids)
		if err != nil {
			return err
		}
		for _, l := range lines(rows) {
			data, err := json.Marshal(l.data)
			if err != nil {
				return err
			}
			if err := q.AddNews(ctx, store.AddNewsParams{RecipientID: l.to, FollowID: l.follow, ActorID: pgtype.Int8{Int64: l.actor, Valid: l.actor != 0}, Data: data}); err != nil {
				return err
			}
		}
		return nil
	})
	return n, err
}

type line struct {
	to, follow, actor int64
	count             int
	data              map[string]string
}

// lines makes one of everything that is for the same follow, about the last
// thing that happened. What it says is a snapshot, as for any notification.
func lines(rows []store.NewsForRow) []*line {
	var out []*line
	at := map[int64]*line{}
	for _, r := range rows {
		if !r.Notify {
			continue
		}
		l := at[r.FollowID]
		if l == nil {
			l = &line{to: r.UserID, follow: r.FollowID}
			at[r.FollowID] = l
			out = append(out, l)
		}
		l.count++
		l.actor, l.data = r.ActorID, describe(r)
		l.data["count"] = strconv.Itoa(l.count)
	}
	return out
}

// describe is what Text needs: what is followed (of, name, home), and what
// happened (type, item, title, workshop, url).
func describe(r store.NewsForRow) map[string]string {
	d := map[string]string{"of": r.Of, "type": r.Type, "item": r.AssetName, "title": r.EntryTitle, "workshop": r.WorkshopName}
	item := ""
	if r.AssetID != 0 && r.WorkshopSlug != "" {
		item = paths.Item(r.WorkshopSlug, r.AssetKind, r.AssetID)
	}
	d["url"] = item
	switch r.Type {
	case "entry":
		d["url"] = paths.Entry(r.WorkshopSlug, r.AssetKind, r.AssetID, r.EntryID)
	case "help", "solved":
		d["url"] = item + "?tab=discussion"
	case "post":
		d["url"] = "/p/" + strconv.FormatInt(r.PostID, 10)
	}
	switch r.Of {
	case "item":
		d["name"], d["home"] = r.AssetName, item
	case "workshop":
		d["name"], d["home"] = r.WorkshopName, "/w/"+r.WorkshopSlug
	case "person":
		d["name"], d["home"] = cmp.Or(r.ActorName, "@"+r.ActorHandle), "/u/"+r.ActorHandle
	case "model":
		d["name"], d["home"] = strings.TrimSpace(r.Brand+" "+r.Model+" "+r.Generation), paths.Model(r.Field, r.BrandKey, r.ModelKey, r.GenerationKey)
	}
	for k, v := range d {
		if v == "" {
			delete(d, k)
		}
	}
	return d
}

// Text is a line under the bell and in the email: what happened, or how much
// did, and where it leads to.
func Text(actor string, d map[string]string) (text, url string) {
	name := cmp.Or(d["name"], "something you follow")
	if n, _ := strconv.Atoi(d["count"]); n > 1 {
		from := "from"
		if d["of"] == "item" || d["of"] == "model" {
			from = "on"
		}
		text = fmt.Sprintf("%d updates %s %s", n, from, name)
		if d["of"] != "person" {
			text += ", the latest by " + actor
		}
		return text + ".", cmp.Or(d["home"], "/following")
	}
	item, at := cmp.Or(d["item"], "an item"), ""
	if w := d["workshop"]; w != "" && d["of"] != "item" {
		at = " at " + w
	}
	switch d["type"] {
	case "item":
		text = fmt.Sprintf("%s started %s%s.", actor, item, at)
	case "entry":
		text = fmt.Sprintf("%s added to the logbook of %s%s.", actor, item, at)
		if t := d["title"]; t != "" {
			text = fmt.Sprintf("%s added “%s” to the logbook of %s%s.", actor, t, item, at)
		}
	case "help":
		text = fmt.Sprintf("%s asked for help with %s%s.", actor, item, at)
	case "solved":
		text = fmt.Sprintf("%s closed a problem with %s%s as solved.", actor, item, at)
	case "post":
		text = fmt.Sprintf("%s shared photos%s.", actor, at)
	default:
		text = fmt.Sprintf("%s has news from %s.", actor, name)
	}
	return text, cmp.Or(d["url"], d["home"], "/following")
}
