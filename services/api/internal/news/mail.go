package news

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"a09f/api/internal/mail"
	"a09f/api/internal/store"
)

// The daily email: what is new with what one follows and was not looked at on
// the site. Nothing new, or all of it seen: no email.

// MailArgs: one person's email of one day. Unique, so that a restart or a
// retry never sends twice.
type MailArgs struct {
	UserID int64  `json:"user_id"`
	Day    string `json:"day"`
}

func (MailArgs) Kind() string { return "follow_news_mail" }

func (MailArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 5, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// AllMailArgs queues the emails of a day.
type AllMailArgs struct{}

func (AllMailArgs) Kind() string { return "follow_news_mail_all" }

func (AllMailArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 3} }

// 16:00 UTC, every day.
type daily struct{}

func (daily) Next(t time.Time) time.Time {
	t = t.UTC()
	next := time.Date(t.Year(), t.Month(), t.Day(), 16, 0, 0, 0, time.UTC)
	if !next.After(t) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// PeriodicJob is the daily run, for river.Config.PeriodicJobs.
func PeriodicJob() *river.PeriodicJob {
	return river.NewPeriodicJob(daily{}, func() (river.JobArgs, *river.InsertOpts) { return AllMailArgs{}, nil }, nil)
}

type AllMailWorker struct {
	river.WorkerDefaults[AllMailArgs]
	Q *store.Queries
}

func (w *AllMailWorker) Work(ctx context.Context, _ *river.Job[AllMailArgs]) error {
	now := time.Now()
	ids, err := w.Q.NewsMailRecipients(ctx, now.Add(-24*time.Hour))
	if err != nil || len(ids) == 0 {
		return err
	}
	params := make([]river.InsertManyParams, 0, len(ids))
	for _, id := range ids {
		params = append(params, river.InsertManyParams{Args: MailArgs{UserID: id, Day: now.UTC().Format("2006-01-02")}})
	}
	_, err = river.ClientFromContext[pgx.Tx](ctx).InsertMany(ctx, params)
	return err
}

type MailWorker struct {
	river.WorkerDefaults[MailArgs]
	Q           *store.Queries
	Sender      *mail.Sender
	FrontendURL string
}

func (w *MailWorker) Work(ctx context.Context, job *river.Job[MailArgs]) error {
	// Turned off since it was queued: nothing.
	on, err := w.Q.GetNotificationPreference(ctx, store.GetNotificationPreferenceParams{UserID: job.Args.UserID, Kind: Kind, Channel: "email"})
	if errors.Is(err, pgx.ErrNoRows) {
		on, err = true, nil
	}
	if err != nil || !on {
		return err
	}
	msg, ok, err := Mail(ctx, w.Q, w.FrontendURL, job.Args.UserID, time.Now())
	if err != nil || !ok {
		return err
	}
	return w.Sender.Send(msg)
}

// Mail writes one person's email of the day before now; false: nothing new.
func Mail(ctx context.Context, q *store.Queries, site string, userID int64, now time.Time) (mail.Message, bool, error) {
	p, err := q.GetProfile(ctx, userID)
	if err != nil || p.Email == "" {
		return mail.Message{}, false, err
	}
	rows, err := q.ListUnreadNews(ctx, store.ListUnreadNewsParams{RecipientID: userID, Since: now.Add(-24 * time.Hour)})
	if err != nil || len(rows) == 0 {
		return mail.Message{}, false, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Hello %s,\n\nNew with what you follow on a09f:\n", cmp.Or(p.DisplayName, "@"+p.Handle))
	first := ""
	for _, r := range rows {
		data := map[string]string{}
		if err := json.Unmarshal(r.Data, &data); err != nil {
			return mail.Message{}, false, err
		}
		actor := cmp.Or(r.ActorName, "Someone")
		if r.ActorName == "" && r.ActorHandle != "" {
			actor = "@" + r.ActorHandle
		}
		text, url := Text(actor, data)
		first = cmp.Or(first, strings.TrimSuffix(text, "."))
		fmt.Fprintf(&b, "\n- %s\n  %s%s\n", text, site, url)
	}
	fmt.Fprintf(&b, "\nChoose what you follow: %s/following\n\nYou get this email at most once a day, when there is something new. Turn it off at %s/settings/notifications\n\na09f\n", site, site)
	subject := "[a09f] " + first
	if len(rows) > 1 {
		subject = fmt.Sprintf("[a09f] News from %d things you follow", len(rows))
	}
	return mail.Message{To: p.Email, Subject: subject, Body: b.String()}, true, nil
}
