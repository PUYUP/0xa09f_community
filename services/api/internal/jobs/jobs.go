// Package jobs is the durable background queue (River, stored in Postgres).
//
// Jobs are inserted with InsertTx in the same transaction as the change that
// causes them, so an email is queued if and only if the invitation (or
// notification) was saved. Failed jobs are retried with backoff.
package jobs

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"a09f/api/internal/mail"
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

// NewClient builds the queue client with every worker registered. Call
// Start to begin working jobs; inserting works without starting.
func NewClient(pool *pgxpool.Pool, sender *mail.Sender) (*Client, error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, &sendEmailWorker{sender: sender})
	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: workers,
		Logger:  slog.Default(),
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
