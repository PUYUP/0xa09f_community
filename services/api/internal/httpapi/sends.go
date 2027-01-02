package httpapi

// What a device kept while it had no connection (the web's outbox: photos
// and quick logs) is sent when it has one again, and sent again when an
// answer got lost on the way. The device gives each thing a send_id of its
// own; device_sends remembers them, so that nothing is kept twice, whatever
// became of it since (posted, removed, joined to another draft).

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

type deviceSend struct {
	SendID string `json:"send_id"` // a UUID; "": not from such a device
	By     int64  `json:"by"`      // whose it is: another person may be signed in by now
}

var errSentTwice = errors.New("sent twice at once")

// sentBefore reads what a device says about a thing it sends: its id, and
// what became of it if it was sent before.
func (s *Server) sentBefore(c *gin.Context, user int64, in deviceSend) (id pgtype.UUID, before *store.DeviceSend, ok bool) {
	if in.By != 0 && in.By != user {
		apiError(c, http.StatusConflict, "other_person", "Someone else kept this on this device. It is sent when they log in.")
		return id, nil, false
	}
	if in.SendID == "" {
		return id, nil, true
	}
	if id.Scan(in.SendID) != nil || !id.Valid {
		apiError(c, http.StatusBadRequest, "invalid", "The send_id is not a UUID.")
		return id, nil, false
	}
	ctx := c.Request.Context()
	d, err := s.q.GetDeviceSend(ctx, store.GetDeviceSendParams{UserID: user, SendID: id})
	if err == nil {
		return id, &d, true
	}
	if !isNotFound(err) {
		internalError(c, err)
		return id, nil, false
	}
	if err := s.q.ForgetOldDeviceSends(ctx, user); err != nil {
		internalError(c, err)
		return id, nil, false
	}
	return id, nil, true
}

// answerKeptNote: a note sent before, as it is now; gone when it was posted
// with its entry or removed since.
func (s *Server) answerKeptNote(c *gin.Context, d store.DeviceSend) {
	if !d.NoteID.Valid {
		c.JSON(http.StatusOK, gin.H{"id": 0, "gone": true})
		return
	}
	n, err := s.q.GetDraftNote(c.Request.Context(), d.NoteID.Int64)
	if isNotFound(err) {
		c.JSON(http.StatusOK, gin.H{"id": 0, "gone": true})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, s.toDraftNote(draftNoteRow{ID: n.ID, DraftID: n.DraftID, Body: n.Body, PhotoKey: n.PhotoKey, CreatedAt: n.CreatedAt,
		PhotoThumb: n.PhotoThumb, PhotoW: n.PhotoW, PhotoH: n.PhotoH, PhotoScene: n.PhotoScene, PhotoID: n.PhotoID}))
}
