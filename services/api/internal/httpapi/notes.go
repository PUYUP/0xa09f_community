package httpapi

// Working notes: noted while working on an item, a line at a time, each
// saved at once (nothing lost to a refresh or a flat battery), seen by
// whoever may see the item, and posted to its logbook as one entry when the
// work is done ("Finish": POST /v1/assets/:id/log with draft_id), or
// discarded. One open set per person and item (log_drafts). Only the posted
// entry reaches the Feed, notifications and counts.

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

// principal: the signed-in person's id.
func principal(c *gin.Context) (int64, bool) {
	p, ok := authn.FromContext(c)
	return p.UserID, ok
}

const (
	maxNoteBody   = 2000
	maxNotePhotos = maxPhotosPerEntry // they all go into the one entry
)

type draftNote struct {
	ID        int64     `json:"id"`
	DraftID   int64     `json:"draft_id"`
	Body      string    `json:"body"`
	Photo     *logPhoto `json:"photo,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type logDraft struct {
	ID     int64          `json:"id"`
	Author *commentAuthor `json:"author"`
	Mine   bool           `json:"mine,omitempty"`
	// The entry being written (saved as it is typed) and the status chosen.
	Body      string      `json:"body,omitempty"`
	Status    string      `json:"status,omitempty"`
	Title     string      `json:"title,omitempty"`
	WorkedOn  string      `json:"worked_on,omitempty"` // "2019-04-27"; absent: the day it is posted
	Milestone bool        `json:"milestone,omitempty"`
	JobID     int64       `json:"job_id,omitempty"`
	Finished  bool        `json:"finished_job,omitempty"`
	Minutes   int32       `json:"minutes,omitempty"`
	Odometer  *distance   `json:"odometer,omitempty"`
	StartedAt time.Time   `json:"started_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Notes     []draftNote `json:"notes"`
}

func (s *Server) toDraftNote(n draftNoteRow) draftNote {
	out := draftNote{ID: n.ID, DraftID: n.DraftID, Body: n.Body, CreatedAt: n.CreatedAt}
	if n.PhotoKey.Valid {
		out.Photo = &logPhoto{ID: n.PhotoID, URL: s.store.URL(n.PhotoKey.String), ThumbURL: s.store.URL(n.PhotoThumb.String), Width: n.PhotoW.Int32, Height: n.PhotoH.Int32, Caption: n.Body, Scene: n.PhotoScene}
	}
	return out
}

// withDrafts adds an item's open working notes (whoever may see the item).
func (s *Server) withDrafts(ctx context.Context, r *assetResponse, ac assetCtx) error {
	ds, err := s.q.ListAssetDrafts(ctx, pgInt8(ac.a.ID))
	if err != nil || len(ds) == 0 {
		return err
	}
	ids := make([]int64, len(ds))
	at := map[int64]int{}
	for i, d := range ds {
		ids[i] = d.ID
		at[d.ID] = i
		r.Drafts = append(r.Drafts, logDraft{
			ID: d.ID, Author: &commentAuthor{Handle: d.AuthorHandle, Name: d.AuthorName}, Mine: d.AuthorID == ac.user.UserID,
			Body: d.Body, Status: d.Status, Title: d.Title, WorkedOn: dayText(d.WorkedOn), Milestone: d.Milestone,
			JobID: d.JobID.Int64, Finished: d.FinishedJob, Minutes: d.Minutes.Int32, Odometer: toDistance(d.Odometer, d.OdometerUnit.String),
			StartedAt: d.StartedAt, UpdatedAt: d.UpdatedAt, Notes: []draftNote{},
		})
		if !r.Drafts[i].Mine && !ac.seesHours() {
			r.Drafts[i].Minutes = 0
		}
	}
	notes, err := s.q.ListDraftNotes(ctx, ids)
	if err != nil {
		return err
	}
	for _, n := range notes {
		i := at[n.DraftID]
		r.Drafts[i].Notes = append(r.Drafts[i].Notes, s.toDraftNote(n))
	}
	return nil
}

// POST /v1/assets/:id/notes {body, photo_key}: one more note (the notes are
// started with the first).
func (s *Server) addDraftNote(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	s.keepNote(c, ac.user.UserID, tmpLogPhotoPrefix(ac.a.ID), fmt.Sprintf("logs/%d/", ac.a.ID), func(ctx context.Context) (int64, error) {
		d, err := s.q.OpenLogDraft(ctx, store.OpenLogDraftParams{AssetID: pgInt8(ac.a.ID), AuthorID: ac.user.UserID})
		return d.ID, err
	})
}

// keepNote reads a note (a line, a photo with its caption, a drawing) and
// keeps it in the author's draft, which draft gives. Uploads are under
// tmpPrefix and go to prefix. With a send_id (deviceSend), a note that was
// kept before is answered as it is now.
func (s *Server) keepNote(c *gin.Context, author int64, tmpPrefix, prefix string, draft func(context.Context) (int64, error)) {
	var in struct {
		Body     string `json:"body"`
		PhotoKey string `json:"photo_key"`
		SceneKey string `json:"scene_key"` // a drawing: its scene, uploaded beside the photo
		deviceSend
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body := strings.TrimSpace(plainSpaces(in.Body))
	switch {
	case strings.ContainsRune(body, 0):
		apiError(c, http.StatusBadRequest, "invalid", "The text contains characters that cannot be stored.")
		return
	case body == "" && in.PhotoKey == "":
		apiError(c, http.StatusBadRequest, "invalid", "Write a note or add a photo.")
		return
	case len([]rune(body)) > maxNoteBody:
		apiError(c, http.StatusBadRequest, "invalid", "A note can be at most 2000 characters. Split it in two.")
		return
	}
	// Finished even when the connection goes: the device asks again and hears it is kept.
	c.Request = c.Request.WithContext(context.WithoutCancel(c.Request.Context()))
	ctx := c.Request.Context()
	send, before, ok := s.sentBefore(c, author, in.deviceSend)
	if !ok {
		return
	}
	if before != nil {
		s.answerKeptNote(c, *before)
		return
	}
	draftID, err := draft(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	var photo storedPhoto
	if in.PhotoKey != "" {
		n, err := s.q.CountDraftNotes(ctx, draftID)
		if err != nil {
			internalError(c, err)
			return
		}
		if n.Photos >= maxNotePhotos {
			apiError(c, http.StatusBadRequest, "too_many_photos", fmt.Sprintf("An entry can carry %d photos. Post the one being written first.", maxNotePhotos))
			return
		}
		stored, ok := s.storePhotos(c, tmpPrefix, prefix, []string{in.PhotoKey})
		if !ok {
			return
		}
		photo = stored[0]
	}
	if !s.withScene(c, tmpPrefix, in.SceneKey, photo) {
		return
	}
	txt := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
	has := photo.key != ""
	var n store.AddDraftNoteRow
	twice := false
	err = s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if send.Valid {
			added, err := q.AddDeviceSend(ctx, store.AddDeviceSendParams{UserID: author, SendID: send, DraftID: pgInt8(draftID)})
			if err != nil {
				return err
			}
			if twice = added == 0; twice {
				return nil
			}
		}
		var err error
		if n, err = q.AddDraftNote(ctx, store.AddDraftNoteParams{
			DraftID: draftID, Body: body, PhotoKey: txt(photo.key), PhotoThumb: txt(photo.thumb),
			PhotoW: pgtype.Int4{Int32: photo.width, Valid: has}, PhotoH: pgtype.Int4{Int32: photo.height, Valid: has},
			Scene: in.SceneKey != "",
		}); err != nil {
			return err
		}
		if send.Valid {
			if err := q.SetDeviceSendNote(ctx, store.SetDeviceSendNoteParams{UserID: author, SendID: send, NoteID: pgInt8(n.ID)}); err != nil {
				return err
			}
		}
		return q.TouchDraft(ctx, draftID)
	})
	if has && (err != nil || twice) {
		s.deleteQuietly(photo.key)
		s.deleteQuietly(photo.thumb)
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if twice { // the same one, sent twice at once: the other was first
		kept, err := s.q.GetDeviceSend(ctx, store.GetDeviceSendParams{UserID: author, SendID: send})
		if err != nil {
			internalError(c, err)
			return
		}
		s.answerKeptNote(c, kept)
		return
	}
	s.peopleJSON(c, http.StatusCreated, s.toDraftNote(draftNoteRow{
		ID: n.ID, DraftID: draftID, Body: body, PhotoKey: txt(photo.key), CreatedAt: n.CreatedAt,
		PhotoThumb: txt(photo.thumb), PhotoW: pgtype.Int4{Int32: photo.width, Valid: has}, PhotoH: pgtype.Int4{Int32: photo.height, Valid: has},
		PhotoScene: in.SceneKey != "", PhotoID: n.PhotoID,
	}))
}

// DELETE /v1/notes/:nid: take back one of one's notes (the last one ends them).
func (s *Server) deleteDraftNote(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("nid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Note not found.")
		return
	}
	ctx := c.Request.Context()
	n, err := s.q.GetDraftNote(ctx, id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Note not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if !s.mayReachDraft(c, n.AssetID, n.WorkshopID) {
		return
	}
	if p, _ := principal(c); p != n.AuthorID {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote a note can take it back.")
		return
	}
	if err := s.q.DeleteDraftNote(ctx, id); err != nil {
		internalError(c, err)
		return
	}
	if n.PhotoKey.Valid {
		s.deleteQuietly(n.PhotoKey.String)
		s.deleteQuietly(n.PhotoThumb.String)
	}
	_ = s.q.DeleteEmptyDraft(ctx, n.DraftID) // nothing left in it: no draft
	c.Status(http.StatusNoContent)
}

// PUT /v1/assets/:id/draft {body, status}: the entry being written, saved
// as it is typed (started as a draft if none). Empty, with no notes: gone.
func (s *Server) saveDraftEntry(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	var in struct {
		Body      string `json:"body"`
		Status    string `json:"status"`
		Title     string `json:"title"`
		WorkedOn  string `json:"worked_on"`
		Milestone bool   `json:"milestone"`

		JobID       int64 `json:"job_id"`
		FinishedJob bool  `json:"finished_job"`
		Minutes     int32 `json:"minutes"`

		Odometer *odometerInput `json:"odometer"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	title := ""
	if msg == "" {
		title, msg = cleanEntryTitle(in.Title)
	}
	var workedOn pgtype.Date
	if in.WorkedOn != "" && msg == "" {
		if d, err := time.Parse(time.DateOnly, in.WorkedOn); err != nil {
			msg = "Choose the date of the work."
		} else {
			workedOn = pgtype.Date{Time: d, Valid: true}
		}
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	if in.Status != "" && !statusesFor(ac.a.Kind)[in.Status] {
		apiError(c, http.StatusBadRequest, "invalid", "Choose a status.")
		return
	}
	work, ok := s.workOf(c, ac, in.JobID, in.FinishedJob, in.Minutes)
	if !ok {
		return
	}
	odo, ok := odometerOf(c, ac.a, in.Odometer)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	d, err := s.q.SetDraftEntry(ctx, store.SetDraftEntryParams{AssetID: pgInt8(ac.a.ID), AuthorID: ac.user.UserID, Body: body, Status: in.Status, Title: title, WorkedOn: workedOn, Milestone: in.Milestone,
		JobID: work.job, FinishedJob: work.finished, Minutes: work.minutes, Odometer: odo.value, OdometerUnit: odo.unit})
	if err != nil {
		internalError(c, err)
		return
	}
	if body == "" && in.Status == "" && title == "" && !odo.value.Valid {
		if err := s.q.DeleteEmptyDraft(ctx, d.ID); err != nil {
			internalError(c, err)
			return
		}
		if _, err := s.q.GetLogDraft(ctx, d.ID); isNotFound(err) {
			s.peopleJSON(c, http.StatusOK, gin.H{"id": 0})
			return
		}
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"id": d.ID, "updated_at": d.UpdatedAt})
}

// POST /v1/assets/:id/draft/lines {line}: one more line at the end of one's
// draft (a quick note from elsewhere: the header's New entry).
func (s *Server) appendDraftLine(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	var in struct {
		Line string `json:"line"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	line, msg := cleanLogBody(in.Line)
	if msg == "" && line == "" {
		msg = "Write something first."
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	d, err := s.q.AppendDraftLine(c.Request.Context(), store.AppendDraftLineParams{AssetID: pgInt8(ac.a.ID), AuthorID: ac.user.UserID, Line: line})
	if isNotFound(err) {
		apiError(c, http.StatusBadRequest, "too_long", "Your draft is as long as one entry can be (20000 characters). Post it first.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"id": d.ID, "updated_at": d.UpdatedAt})
}

// DELETE /v1/drafts/:did: discard one's working notes (and their photos).
func (s *Server) discardDraft(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("did"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Notes not found.")
		return
	}
	ctx := c.Request.Context()
	d, err := s.q.GetLogDraft(ctx, id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Notes not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if p, _ := principal(c); p != d.AuthorID {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote the notes can discard them.")
		return
	}
	notes, err := s.q.ListDraftNotes(ctx, []int64{d.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if err := s.q.DeleteLogDraft(ctx, d.ID); err != nil {
		internalError(c, err)
		return
	}
	for _, n := range notes {
		if n.PhotoKey.Valid {
			s.deleteQuietly(n.PhotoKey.String)
			s.deleteQuietly(n.PhotoThumb.String)
		}
	}
	c.Status(http.StatusNoContent)
}

// draftText is the notes as an entry's text: one line each with its time in
// the writer's time zone (and the day, when they span several).
func draftText(notes []draftNoteRow, tz string) string {
	loc, err := time.LoadLocation(tz)
	if tz == "" || err != nil {
		loc = time.UTC
	}
	days := map[string]bool{}
	for _, n := range notes {
		days[n.CreatedAt.In(loc).Format("2006-01-02")] = true
	}
	var b strings.Builder
	lastDay := ""
	for _, n := range notes {
		t := n.CreatedAt.In(loc)
		if len(days) > 1 && t.Format("2006-01-02") != lastDay {
			if lastDay != "" {
				b.WriteString("\n")
			}
			lastDay = t.Format("2006-01-02")
			b.WriteString(t.Format("Mon 2 Jan") + "\n")
		}
		body := n.Body
		if body == "" {
			body = "(photo)"
		}
		b.WriteString(t.Format("15:04") + "  " + body + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// loadOwnNote: :nid, one of the caller's notes on an item they may see.
func (s *Server) loadOwnNote(c *gin.Context) (store.GetDraftNoteRow, bool) {
	id, err := strconv.ParseInt(c.Param("nid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Note not found.")
		return store.GetDraftNoteRow{}, false
	}
	n, err := s.q.GetDraftNote(c.Request.Context(), id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Note not found.")
		return n, false
	}
	if err != nil {
		internalError(c, err)
		return n, false
	}
	if !s.mayReachDraft(c, n.AssetID, n.WorkshopID) {
		return n, false
	}
	if p, _ := principal(c); p != n.AuthorID {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote a note can change it.")
		return n, false
	}
	return n, true
}

// PATCH /v1/notes/:nid {body}: change one's note (a photo's: its caption,
// which it keeps in the entry).
func (s *Server) editDraftNote(c *gin.Context) {
	n, ok := s.loadOwnNote(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanCaption(in.Body)
	if !n.PhotoKey.Valid && body == "" {
		msg = "A note needs some text."
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid_caption", msg)
		return
	}
	if err := s.q.SetDraftNoteBody(c.Request.Context(), store.SetDraftNoteBodyParams{ID: n.ID, Body: body}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// PUT /v1/assets/:id/draft/order {ids}: one's notes (photos) in this order;
// they go into the entry so. Ids not in one's draft are ignored.
func (s *Server) orderDraftNotes(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.IDs) > maxNotePhotos*2 {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	ctx := c.Request.Context()
	d, err := s.q.GetMyDraft(ctx, store.GetMyDraftParams{AssetID: pgInt8(ac.a.ID), AuthorID: ac.user.UserID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "There is no draft to order.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if err := s.q.SetDraftNoteOrder(ctx, store.SetDraftNoteOrderParams{Ids: in.IDs, DraftID: d.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
