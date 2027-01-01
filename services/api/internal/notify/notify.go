package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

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

// throttleWindow matches the 15 minutes of TakeEmailSlot.
const throttleWindow = 15 * time.Minute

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

	return n.email(ctx, tx, kind, in)
}

// Email sends the email of a kind that has no line in the notification list
// (a private message: the Messages icon shows those), with the same
// preferences and throttle as Add.
func (n *Notifier) Email(ctx context.Context, tx pgx.Tx, in Input) error {
	kind := Get(in.Kind)
	if kind == nil {
		return fmt.Errorf("notify: unknown kind %q", in.Kind)
	}
	if in.Recipient == in.Actor {
		return nil
	}
	return n.email(ctx, tx, kind, in)
}

// email queues the email for a notification, if the recipient gets this
// kind by email.
func (n *Notifier) email(ctx context.Context, tx pgx.Tx, kind *Kind, in Input) error {
	q := n.q.WithTx(tx)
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
	if kind.Throttled {
		key := "a:" + in.Data["item_id"]
		if e := in.Data["entry_id"]; e != "" {
			key = "e:" + e
		}
		if p := in.Data["post_id"]; p != "" {
			key = "p:" + p
		}
		if k := in.Data["thread_key"]; k != "" {
			key = k
		}
		slot, err := q.TakeEmailSlot(ctx, store.TakeEmailSlotParams{RecipientID: in.Recipient, ThreadKey: key})
		if err != nil {
			return err
		}
		if !slot.SendNow {
			if slot.Pending != 1 {
				return nil // the digest is already planned
			}
			_, url := kind.Render(v)
			_, err = n.jobs.InsertTx(ctx, tx, jobs.ThreadDigestArgs{
				RecipientID: in.Recipient, ThreadKey: key, To: recipient.Email,
				ItemName: in.Data["item_name"], Noun: in.Data["noun"], URL: n.frontendURL + url,
				SettingsURL: n.frontendURL + "/settings/notifications",
			}, &river.InsertOpts{ScheduledAt: slot.SentAt.Add(throttleWindow), MaxAttempts: 10})
			return err
		}
	}
	subject, body := kind.EmailMessage(v, n.frontendURL)
	_, err = n.jobs.InsertTx(ctx, tx, jobs.SendEmailArgs{To: recipient.Email, Subject: subject, Body: body}, nil)
	return err
}

// Like tells the author that someone liked their post, entry or comment
// (kind LikeOn...).
func (n *Notifier) Like(ctx context.Context, tx pgx.Tx, in Input) error { return n.Once(ctx, tx, in) }

// Once tells someone what a person did with something of theirs (liked it,
// follows it). One row per person (SecondaryID), so the list groups them;
// nobody is told twice about the same person, who may take it back and do it
// again.
func (n *Notifier) Once(ctx context.Context, tx pgx.Tx, in Input) error {
	if in.Recipient == 0 || in.Recipient == in.Actor {
		return nil
	}
	in.SecondaryID = in.Actor
	told, err := n.q.WithTx(tx).NotificationExists(ctx, store.NotificationExistsParams{
		RecipientID: in.Recipient, Kind: in.Kind, ItemID: in.ItemID, SecondaryItemID: in.SecondaryID,
	})
	if err != nil || told {
		return err
	}
	return n.Add(ctx, tx, in)
}

// Unlike removes the notification of a like taken back, if not seen yet.
func (n *Notifier) Unlike(ctx context.Context, tx pgx.Tx, kind string, itemID, actor int64) error {
	return n.q.WithTx(tx).DeleteUnreadNotification(ctx, store.DeleteUnreadNotificationParams{
		Kind: kind, ItemID: itemID, SecondaryItemID: actor,
	})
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
