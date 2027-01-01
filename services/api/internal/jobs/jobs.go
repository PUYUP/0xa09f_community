// Package jobs is the durable background queue (River, stored in Postgres).
//
// Jobs are inserted with InsertTx in the same transaction as the change that
// causes them, so an email is queued if and only if the invitation (or
// notification) was saved. Failed jobs are retried with backoff.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"a09f/api/internal/digest"
	"a09f/api/internal/mail"
	"a09f/api/internal/news"
	"a09f/api/internal/store"
)

type Client = river.Client[pgx.Tx]

// SendEmailArgs sends one plain-text email.
type SendEmailArgs struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (SendEmailArgs) Kind() string { return "send_email" }

func (SendEmailArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 10}
}

type sendEmailWorker struct {
	river.WorkerDefaults[SendEmailArgs]
	sender *mail.Sender
}

func (w *sendEmailWorker) Work(_ context.Context, job *river.Job[SendEmailArgs]) error {
	return w.sender.Send(mail.Message{To: job.Args.To, Subject: job.Args.Subject, Body: job.Args.Body})
}

// ThreadDigestArgs sends, once a conversation's 15 quiet minutes are over,
// one email for the comments held back meanwhile (see email_throttle).
type ThreadDigestArgs struct {
	RecipientID int64  `json:"recipient_id"`
	ThreadKey   string `json:"thread_key"`
	To          string `json:"to"`
	ItemName    string `json:"item_name"`
	Noun        string `json:"noun,omitempty"` // what was held back: "comment" (default) or "message"
	URL         string `json:"url"`            // the conversation, absolute
	SettingsURL string `json:"settings_url"`   // where emails are chosen
}

func (ThreadDigestArgs) Kind() string { return "thread_digest" }

func (ThreadDigestArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 10}
}

type threadDigestWorker struct {
	river.WorkerDefaults[ThreadDigestArgs]
	pool   *pgxpool.Pool
	sender *mail.Sender
}

func (w *threadDigestWorker) Work(ctx context.Context, job *river.Job[ThreadDigestArgs]) error {
	a := job.Args
	var n int
	err := w.pool.QueryRow(ctx, `
		WITH old AS (
			SELECT pending FROM email_throttle
			WHERE recipient_id = $1 AND thread_key = $2 AND pending > 0 FOR UPDATE
		)
		UPDATE email_throttle t SET pending = 0, sent_at = now() FROM old
		WHERE t.recipient_id = $1 AND t.thread_key = $2
		RETURNING old.pending`, a.RecipientID, a.ThreadKey).Scan(&n)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // already told (a newer email went out)
	}
	if err != nil {
		return err
	}
	noun := a.Noun
	if noun == "" {
		noun = "comment"
	}
	what := "1 new " + noun
	if n > 1 {
		what = fmt.Sprintf("%d new %ss", n, noun)
	}
	on := "on" // comments on an item; messages from a person
	if noun == "message" {
		on = "from"
	}
	body := fmt.Sprintf("Hello,\n\n%s %s %s since our last email.\n\nOpen a09f: %s\n\nYou can choose which emails you get at %s\n\na09f\n",
		what, on, a.ItemName, a.URL, a.SettingsURL)
	return w.sender.Send(mail.Message{To: a.To, Subject: fmt.Sprintf("[a09f] %s %s %s", what, on, a.ItemName), Body: body})
}

// NewClient builds the queue client with every worker registered. Call
// Start to begin working jobs; inserting works without starting.
func NewClient(pool *pgxpool.Pool, sender *mail.Sender, frontendURL string) (*Client, error) {
	q := store.New(pool)
	workers := river.NewWorkers()
	river.AddWorker(workers, &sendEmailWorker{sender: sender})
	river.AddWorker(workers, &threadDigestWorker{pool: pool, sender: sender})
	river.AddWorker(workers, &digest.AllWorker{Q: q})
	river.AddWorker(workers, &digest.Worker{Q: q, Sender: sender, FrontendURL: frontendURL})
	river.AddWorker(workers, &news.AllMailWorker{Q: q})
	river.AddWorker(workers, &news.MailWorker{Q: q, Sender: sender, FrontendURL: frontendURL})
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:       map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers:      workers,
		PeriodicJobs: []*river.PeriodicJob{digest.PeriodicJob(), news.PeriodicJob()},
		Logger:       slog.Default(),
	})
}

// Migrate creates or upgrades River's own tables (in the app schema).
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return err
	}
	_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	return err
}
