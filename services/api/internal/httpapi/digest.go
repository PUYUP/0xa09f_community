package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"a09f/api/internal/authn"
	"a09f/api/internal/digest"
	"a09f/api/internal/jobs"
	"a09f/api/internal/news"
	"a09f/api/internal/store"
)

// POST /v1/me/digest: send oneself this week's summary now, to see what it
// looks like (whether or not it is turned on); with ?what=follows, today's
// email about what one follows. At most once in 15 minutes.
// {"sent": false} when nothing happened.
func (s *Server) sendMyDigest(c *gin.Context) {
	p, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	build, slotKey := digest.Build, "digest-now"
	if c.Query("what") == "follows" {
		build, slotKey = news.Mail, "follows-now"
	}
	msg, ok, err := build(ctx, s.q, s.frontendURL, p.UserID, time.Now())
	if err != nil {
		internalError(c, err)
		return
	}
	if !ok {
		c.JSON(http.StatusOK, gin.H{"sent": false})
		return
	}
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		slot, err := q.TakeEmailSlot(ctx, store.TakeEmailSlotParams{RecipientID: p.UserID, ThreadKey: slotKey})
		if err != nil {
			return err
		}
		if !slot.SendNow {
			return errTooSoon
		}
		_, err = s.jobs.InsertTx(ctx, tx, jobs.SendEmailArgs{To: msg.To, Subject: msg.Subject, Body: msg.Body}, nil)
		return err
	})
	if err == errTooSoon {
		apiError(c, http.StatusTooManyRequests, "too_soon", "It was sent a moment ago. Look in your inbox (and spam folder).")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"sent": true})
}

type tooSoon struct{}

func (tooSoon) Error() string { return "too soon" }

var errTooSoon error = tooSoon{}
