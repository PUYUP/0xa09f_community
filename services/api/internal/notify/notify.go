package notify

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/jobs"
	"a09f/api/internal/store"
)

// Input is one notification to create (bp_notifications_add_notification).
type Input struct {
	Recipient   int64
	Kind        string
	Actor       int64 // 0 = nobody (system)
	ItemID      int64
	SecondaryID int64
	Data        map[string]string
}

type Notifier struct {
	q           *store.Queries
	jobs        *jobs.Client
	frontendURL string
}

func New(q *store.Queries, jobsClient *jobs.Client, frontendURL string) *Notifier {
	return &Notifier{q: q, jobs: jobsClient, frontendURL: frontendURL}
}

// Add records the notification and, if the recipient gets this kind by
// email, queues the email. Run it inside the transaction of the change it
// reports, so both happen or neither does.
func (n *Notifier) Add(ctx context.Context, tx pgx.Tx, in Input) error {
	kind := Get(in.Kind)
	if kind == nil {
		return fmt.Errorf("notify: unknown kind %q", in.Kind)
	}
	if in.Recipient == in.Actor {
		return nil // never notify people about their own actions
	}
	data, err := json.Marshal(in.Data)
	if err != nil {
		return err
	}
	q := n.q.WithTx(tx)
	if _, err := q.UpsertNotification(ctx, store.UpsertNotificationParams{
		RecipientID:     in.Recipient,
		Kind:            in.Kind,
		ActorID:         pgtype.Int8{Int64: in.Actor, Valid: in.Actor != 0},
		ItemID:          in.ItemID,
		SecondaryItemID: in.SecondaryID,
		Data:            data,
	}); err != nil {
		return err
	}

	if !kind.Emailable || kind.OwnEmail {
		return nil
	}
	on, err := EmailEnabled(ctx, q, in.Recipient, kind)
	if err != nil || !on {
		return err
	}
	recipient, err := q.GetProfile(ctx, in.Recipient)
	if err != nil {
		return err
	}
	if recipient.Email == "" {
		return nil
	}
	v := View{Kind: in.Kind, Count: 1, ItemID: in.ItemID, SecondaryID: in.SecondaryID, Data: in.Data}
	if in.Actor != 0 {
		if actor, err := q.GetProfile(ctx, in.Actor); err == nil {
			v.ActorName = DisplayName(actor.DisplayName, actor.Handle)
		}
	}
	subject, body := kind.EmailMessage(v, n.frontendURL)
	_, err = n.jobs.InsertTx(ctx, tx, jobs.SendEmailArgs{To: recipient.Email, Subject: subject, Body: body}, nil)
	return err
}

// EmailEnabled applies the member's choice, or the kind's default.
func EmailEnabled(ctx context.Context, q *store.Queries, user int64, kind *Kind) (bool, error) {
	if kind.EmailLocked {
		return kind.EmailDefault, nil
	}
	enabled, err := q.GetNotificationPreference(ctx, store.GetNotificationPreferenceParams{
		UserID: user, Kind: kind.Key, Channel: "email",
	})
	if err == pgx.ErrNoRows {
		return kind.EmailDefault, nil
	}
	return enabled, err
}

// DisplayName is how a member is shown to others: their chosen name, else
// @handle. Never their email.
func DisplayName(displayName, handle string) string {
	switch {
	case displayName != "":
		return displayName
	case handle != "":
		return "@" + handle
	}
	return "Someone"
}
