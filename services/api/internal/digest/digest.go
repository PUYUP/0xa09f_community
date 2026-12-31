// Package digest sends the weekly summary email: once a week (Monday 07:00
// UTC) to everyone who turned it on (Email settings: "Weekly summary",
// notification kind digest.weekly, off unless chosen). What happened in
// their workshops in the last 7 days: repairs and projects started and
// finished, the most talked-about logbook entries, who needs help and what
// was solved; for someone in no workshop yet, the same from the public
// ones. Nothing happened: no email.
//
// A periodic job (AllArgs) queues one job per person (Args), unique per
// person and week, so a restart or a retry never sends twice.
package digest

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"a09f/api/internal/mail"
	"a09f/api/internal/store"
)

// Kind is the notification setting that turns the summary on.
const Kind = "digest.weekly"

// Args: one person's summary for one week (ISO week, e.g. "2026-W50").
type Args struct {
	UserID int64  `json:"user_id"`
	Week   string `json:"week"`
}

// GroupableKinds are the notification kinds counted as one line per item,
// as the bell counts them. Set at startup from notify (which this package
// cannot import: notify queues jobs, and jobs run the digest).
var GroupableKinds []string

func (Args) Kind() string { return "weekly_digest" }

func (Args) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 5, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// AllArgs: queue this week's summaries (the periodic job).
type AllArgs struct{}

func (AllArgs) Kind() string { return "weekly_digest_all" }

func (AllArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 3} }

// Monday 07:00 UTC, every week.
type weekly struct{}

func (weekly) Next(t time.Time) time.Time {
	t = t.UTC()
	next := time.Date(t.Year(), t.Month(), t.Day(), 7, 0, 0, 0, time.UTC)
	for next.Weekday() != time.Monday || !next.After(t) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// PeriodicJob is the weekly run, for river.Config.PeriodicJobs.
func PeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(weekly{}, func() (river.JobArgs, *river.InsertOpts) { return AllArgs{}, nil }, nil)
}

func isoWeek(t time.Time) string {
	y, w := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", y, w)
}

type AllWorker struct {
	river.WorkerDefaults[AllArgs]
	Q *store.Queries
}

func (w *AllWorker) Work(ctx context.Context, job *river.Job[AllArgs]) error {
	ids, err := w.Q.DigestRecipients(ctx)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	week := isoWeek(time.Now())
	params := make([]river.InsertManyParams, 0, len(ids))
	for _, id := range ids {
		params = append(params, river.InsertManyParams{Args: Args{UserID: id, Week: week}})
	}
	_, err = river.ClientFromContext[pgx.Tx](ctx).InsertMany(ctx, params)
	return err
}

type Worker struct {
	river.WorkerDefaults[Args]
	Q           *store.Queries
	Sender      *mail.Sender
	FrontendURL string
}

func (w *Worker) Work(ctx context.Context, job *river.Job[Args]) error {
	// Turned off since it was queued: nothing.
	on, err := w.Q.GetNotificationPreference(ctx, store.GetNotificationPreferenceParams{UserID: job.Args.UserID, Kind: Kind, Channel: "email"})
	if err == pgx.ErrNoRows || (err == nil && !on) {
		return nil
	}
	if err != nil {
		return err
	}
	msg, ok, err := Build(ctx, w.Q, w.FrontendURL, job.Args.UserID, time.Now())
	if err != nil || !ok {
		return err
	}
	return w.Sender.Send(msg)
}

// Build writes one person's summary of the 7 days before now; ok is false
// when nothing happened (no email then).
func Build(ctx context.Context, q *store.Queries, site string, userID int64, now time.Time) (mail.Message, bool, error) {
	p, err := q.GetProfile(ctx, userID)
	if err != nil {
		return mail.Message{}, false, err
	}
	if p.Email == "" {
		return mail.Message{}, false, nil
	}
	ids, err := q.DigestWorkshopIDs(ctx, userID)
	if err != nil {
		return mail.Message{}, false, err
	}
	public := len(ids) == 0
	since := now.Add(-7 * 24 * time.Hour)
	counts, err := q.DigestCounts(ctx, store.DigestCountsParams{Since: since, Public: public, WorkshopIds: ids})
	if err != nil {
		return mail.Message{}, false, err
	}
	top, err := q.DigestTopEntries(ctx, store.DigestTopEntriesParams{Since: since, Public: public, WorkshopIds: ids})
	if err != nil {
		return mail.Message{}, false, err
	}
	help, err := q.DigestOpenHelp(ctx, store.DigestOpenHelpParams{Public: public, WorkshopIds: ids})
	if err != nil {
		return mail.Message{}, false, err
	}
	solved, err := q.DigestSolved(ctx, store.DigestSolvedParams{Since: pgtype.Timestamptz{Time: since, Valid: true}, Public: public, WorkshopIds: ids})
	if err != nil {
		return mail.Message{}, false, err
	}
	allHelp, err := q.CountHelpRequests(ctx, store.CountHelpRequestsParams{Solved: false, Viewer: userID})
	if err != nil {
		return mail.Message{}, false, err
	}
	unread, err := q.CountUnreadNotifications(ctx, store.CountUnreadNotificationsParams{RecipientID: userID, Groupable: GroupableKinds})
	if err != nil {
		return mail.Message{}, false, err
	}
	happened := counts.Started+counts.Entries+counts.Comments+counts.Solved > 0 || len(help) > 0
	if !happened && unread == 0 {
		return mail.Message{}, false, nil
	}

	name := p.DisplayName
	if name == "" {
		name = "@" + p.Handle
	}
	where := "your workshops"
	if public {
		where = "the open workshops"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Hello %s,\n\nHere is your week on a09f (%s to %s).\n", name, since.UTC().Format("2 Jan"), now.UTC().Format("2 Jan 2006"))

	if counts.Started+counts.Entries+counts.Comments+counts.Solved+counts.Finished > 0 {
		fmt.Fprintf(&b, "\nIN %s\n", strings.ToUpper(where))
		if counts.Started > 0 || counts.Finished > 0 {
			fmt.Fprintf(&b, "- %s started, %s fixed or working\n", plural(counts.Started, "repair or project", "repairs and projects"), strconv.Itoa(int(counts.Finished)))
		}
		if counts.Entries > 0 || counts.Comments > 0 {
			fmt.Fprintf(&b, "- %s, %s\n", plural(counts.Entries, "logbook entry", "logbook entries"), plural(counts.Comments, "comment", "comments"))
		}
		if counts.Solved > 0 {
			fmt.Fprintf(&b, "- %s solved with help\n", plural(counts.Solved, "problem", "problems"))
		}
	}

	var talked []store.DigestTopEntriesRow
	for _, e := range top {
		if e.Likes+e.Comments > 0 {
			talked = append(talked, e)
		}
	}
	if len(talked) > 0 {
		b.WriteString("\nMOST TALKED ABOUT\n")
		for _, e := range talked {
			fmt.Fprintf(&b, "- %s (%s): %s\n  %s, %s\n  %s\n", e.AssetName, e.WorkshopName, quote(e.Body, 120),
				plural(e.Comments, "comment", "comments"), plural(e.Likes, "like", "likes"),
				site+itemPath(e.WorkshopSlug, e.AssetKind, e.AssetID)+"/log/"+strconv.FormatInt(e.ID, 10))
		}
	}

	if len(help) > 0 {
		b.WriteString("\nNEEDS HELP\n")
		for _, h := range help {
			fmt.Fprintf(&b, "- %s (%s): %s\n  %s\n", h.AssetName, h.WorkshopName, quote(h.Note, 160),
				site+itemPath(h.WorkshopSlug, h.AssetKind, h.AssetID)+"?tab=discussion")
		}
	}
	if allHelp > int32(len(help)) {
		fmt.Fprintf(&b, "\n%s across a09f: %s/help\n", plural(allHelp, "repair or project needs help", "repairs and projects need help"), site)
	}

	if len(solved) > 0 {
		b.WriteString("\nSOLVED THIS WEEK\n")
		for _, s := range solved {
			by := ""
			if helper := label(s.HelperName, s.HelperHandle); helper != "" {
				by = " with help from " + helper
			}
			fmt.Fprintf(&b, "- %s (%s)%s: %s\n  %s\n", s.AssetName, s.WorkshopName, by, quote(s.Note, 120),
				site+itemPath(s.WorkshopSlug, s.AssetKind, s.AssetID))
		}
	}

	if unread > 0 {
		fmt.Fprintf(&b, "\nYou have %s: %s/notifications\n", plural(unread, "unread notification", "unread notifications"), site)
	}
	fmt.Fprintf(&b, "\nSee everything: %s/\n\nYou get this summary because you turned it on. Turn it off at %s/settings/notifications\n\na09f\n", site, site)

	subject := "[a09f] Your week"
	switch {
	case counts.Started > 0:
		subject += ": " + plural(counts.Started, "new repair or project", "new repairs and projects")
	case len(help) > 0:
		subject += ": " + plural(int32(len(help)), "request for help", "requests for help")
	case counts.Entries+counts.Comments > 0:
		subject += ": " + plural(counts.Entries+counts.Comments, "new update", "new updates")
	}
	return mail.Message{To: p.Email, Subject: subject, Body: b.String()}, true, nil
}

func plural(n int32, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(int(n)) + " " + many
}

func label(name, handle string) string {
	if name != "" {
		return name
	}
	if handle != "" {
		return "@" + handle
	}
	return ""
}

// quote is a short one-line excerpt in quotes.
func quote(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		s = strings.TrimSpace(string(r[:n])) + "…"
	}
	if s == "" {
		return "(photos)"
	}
	return "“" + s + "”"
}

func itemPath(slug, kind string, id int64) string {
	section := "tools"
	switch kind {
	case "device":
		section = "repairs"
	case "project":
		section = "projects"
	case "part":
		section = "parts"
	}
	return "/w/" + slug + "/" + section + "/" + strconv.FormatInt(id, 10)
}
