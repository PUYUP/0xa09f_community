package httpapi

// Quick logs: a logbook entry started before choosing what it is about. At
// the bench one writes and photographs straight away ("Quick log" in New
// entry); choosing the repair, project or tool can wait. A quick log is a
// draft (log_drafts) with a workshop and no item. The workshop's people see
// them on its "Unfinished logs" page, with their own drafts on its items, and
// any of them who may write can assign one to an item: it becomes its
// author's draft there (joined to the one they had), to finish and post.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/imaging"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

type quickLog struct {
	ID        int64          `json:"id"`
	Author    *commentAuthor `json:"author"`
	Mine      bool           `json:"mine,omitempty"`
	Body      string         `json:"body"`
	StartedAt time.Time      `json:"started_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Notes     []draftNote    `json:"notes"`
	CanAssign bool           `json:"can_assign"` // anyone in the workshop who may write
	CanEdit   bool           `json:"can_edit"`   // its author
}

type itemDraft struct {
	ID        int64     `json:"id"`
	Item      writeItem `json:"item"`
	Body      string    `json:"body,omitempty"`
	Notes     int32     `json:"notes"`
	LastNote  string    `json:"last_note,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

func tmpDraftPhotoPrefix(draftID int64) string {
	return "tmp/draft-photo/" + strconv.FormatInt(draftID, 10) + "/"
}

// loadWorkshopID: a workshop by id, for its people only (quick logs are theirs).
func (s *Server) loadWorkshopID(c *gin.Context, id int64) (workshopCtx, bool) {
	ctx := c.Request.Context()
	w, err := s.q.GetWorkshopByID(ctx, id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return workshopCtx{}, false
	}
	if err != nil {
		internalError(c, err)
		return workshopCtx{}, false
	}
	p, signedIn := authn.FromContext(c)
	var role workshop.Role
	if signedIn {
		r, err := s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return workshopCtx{}, false
		}
		role = workshop.Role(r)
	}
	if !role.Valid() {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return workshopCtx{}, false
	}
	return workshopCtx{w: w, role: role, user: p}, true
}

// mayReachDraft: the caller may see where a draft is: its item, or (a quick
// log) its workshop, as one of its people. A quick log whose workshop is
// gone is its author's alone (checked by the caller).
func (s *Server) mayReachDraft(c *gin.Context, assetID, workshopID pgtype.Int8) bool {
	if assetID.Valid {
		_, ok := s.loadAssetID(c, assetID.Int64)
		return ok
	}
	if !workshopID.Valid {
		return true
	}
	_, ok := s.loadWorkshopID(c, workshopID.Int64)
	return ok
}

// loadQuickLog: :did, a quick log (not assigned) the caller may see, with its workshop.
func (s *Server) loadQuickLog(c *gin.Context) (store.LogDraft, workshopCtx, bool) {
	id, err := strconv.ParseInt(c.Param("did"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Quick log not found.")
		return store.LogDraft{}, workshopCtx{}, false
	}
	d, err := s.q.GetLogDraft(c.Request.Context(), id)
	if isNotFound(err) || (err == nil && (d.AssetID.Valid || !d.WorkshopID.Valid)) {
		apiError(c, http.StatusNotFound, "not_found", "Quick log not found.")
		return d, workshopCtx{}, false
	}
	if err != nil {
		internalError(c, err)
		return d, workshopCtx{}, false
	}
	wc, ok := s.loadWorkshopID(c, d.WorkshopID.Int64)
	return d, wc, ok
}

func (s *Server) toQuickLog(d store.LogDraft, author commentAuthor, wc workshopCtx, notes []draftNote) quickLog {
	if notes == nil {
		notes = []draftNote{}
	}
	return quickLog{
		ID: d.ID, Author: &author, Mine: d.AuthorID == wc.user.UserID, Body: d.Body,
		StartedAt: d.StartedAt, UpdatedAt: d.UpdatedAt, Notes: notes,
		CanAssign: wc.role.Can(workshop.EditContent), CanEdit: d.AuthorID == wc.user.UserID,
	}
}

func (s *Server) draftNotesOf(c *gin.Context, ids []int64) (map[int64][]draftNote, bool) {
	out := map[int64][]draftNote{}
	if len(ids) == 0 {
		return out, true
	}
	notes, err := s.q.ListDraftNotes(c.Request.Context(), ids)
	if err != nil {
		internalError(c, err)
		return nil, false
	}
	for _, n := range notes {
		out[n.DraftID] = append(out[n.DraftID], s.toDraftNote(n))
	}
	return out, true
}

// POST /v1/workshops/:slug/quick-logs {body}: start a quick log (with its
// first words, if any; a photo can come first, added right after). One kept on
// a device without a connection comes with its send_id, when it was written
// (started_at) and that day if it is not today (worked_on).
func (s *Server) createQuickLog(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditContent) {
		return
	}
	var in struct {
		Body      string     `json:"body"`
		StartedAt *time.Time `json:"started_at"`
		WorkedOn  string     `json:"worked_on"`
		deviceSend
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	var started pgtype.Timestamptz
	if in.StartedAt != nil {
		if started = (pgtype.Timestamptz{Time: *in.StartedAt, Valid: true}); in.StartedAt.Before(oldestReceipt) {
			msg = "That is not when it was written."
		}
	}
	var workedOn pgtype.Date
	if in.WorkedOn != "" && msg == "" {
		t, ok := cleanDay(in.WorkedOn, time.Now())
		if workedOn = (pgtype.Date{Time: t, Valid: ok}); !ok {
			msg = "Choose the date of the work."
		}
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	send, before, ok := s.sentBefore(c, wc.user.UserID, in.deviceSend)
	if !ok {
		return
	}
	var d store.LogDraft
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if before != nil {
			return nil
		}
		var err error
		if d, err = q.CreateQuickLog(ctx, store.CreateQuickLogParams{WorkshopID: pgInt8(wc.w.ID), AuthorID: wc.user.UserID, Body: body, StartedAt: started, WorkedOn: workedOn}); err != nil || !send.Valid {
			return err
		}
		added, err := q.AddDeviceSend(ctx, store.AddDeviceSendParams{UserID: wc.user.UserID, SendID: send, DraftID: pgInt8(d.ID)})
		if err == nil && added == 0 { // the same one, sent twice at once: the other was first
			return errSentTwice
		}
		return err
	})
	if errors.Is(err, errSentTwice) {
		var kept store.DeviceSend
		kept, err = s.q.GetDeviceSend(ctx, store.GetDeviceSendParams{UserID: wc.user.UserID, SendID: send})
		before = &kept
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if before != nil {
		c.JSON(http.StatusOK, gin.H{"id": before.DraftID.Int64, "gone": !before.DraftID.Valid})
		return
	}
	me, err := s.q.GetProfile(c.Request.Context(), wc.user.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusCreated, s.toQuickLog(d, commentAuthor{Handle: me.Handle, Name: me.DisplayName}, wc, nil))
}

// GET /v1/workshops/:slug/unfinished: its quick logs (anyone's) and one's own
// drafts on its items. The workshop's people only.
func (s *Server) listUnfinished(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	if !wc.role.Valid() {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	ctx := c.Request.Context()
	rows, err := s.q.ListQuickLogs(ctx, pgInt8(wc.w.ID))
	if err != nil {
		internalError(c, err)
		return
	}
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	notes, ok := s.draftNotesOf(c, ids)
	if !ok {
		return
	}
	logs := make([]quickLog, 0, len(rows))
	for _, r := range rows {
		d := store.LogDraft{ID: r.ID, AuthorID: r.AuthorID, StartedAt: r.StartedAt, UpdatedAt: r.UpdatedAt, Body: r.Body}
		logs = append(logs, s.toQuickLog(d, commentAuthor{Handle: r.AuthorHandle, Name: r.AuthorName}, wc, notes[r.ID]))
	}
	mine, err := s.q.ListMyItemDraftsIn(ctx, store.ListMyItemDraftsInParams{WorkshopID: pgInt8(wc.w.ID), AuthorID: wc.user.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	drafts := make([]itemDraft, 0, len(mine))
	for _, r := range mine {
		drafts = append(drafts, itemDraft{
			ID: r.ID, Item: writeItem{ID: r.AssetID, Kind: r.AssetKind, VehicleType: r.VehicleType, Name: r.AssetName},
			Body: excerpt(r.Body, 160), Notes: r.Notes, LastNote: excerpt(r.LastNote, 120), UpdatedAt: r.UpdatedAt,
		})
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"quick_logs": logs, "drafts": drafts, "can_write": wc.role.Can(workshop.EditContent)})
}

// GET /v1/drafts/:did: a quick log (the workshop's people).
func (s *Server) getQuickLog(c *gin.Context) {
	d, wc, ok := s.loadQuickLog(c)
	if !ok {
		return
	}
	notes, ok := s.draftNotesOf(c, []int64{d.ID})
	if !ok {
		return
	}
	author, err := s.q.GetProfile(c.Request.Context(), d.AuthorID)
	if err != nil {
		internalError(c, err)
		return
	}
	out := s.toQuickLog(d, commentAuthor{Handle: author.Handle, Name: author.DisplayName}, wc, notes[d.ID])
	s.peopleJSON(c, http.StatusOK, gin.H{"quick_log": out, "workshop": feedWorkshop{Slug: wc.w.Slug, Name: wc.w.Name}})
}

// PUT /v1/drafts/:did {body}: its text, saved as it is typed (its author).
func (s *Server) saveQuickLog(c *gin.Context) {
	d, wc, ok := s.loadQuickLog(c)
	if !ok {
		return
	}
	if d.AuthorID != wc.user.UserID {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote it can change it.")
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	u, err := s.q.SetQuickLogBody(c.Request.Context(), store.SetQuickLogBodyParams{ID: d.ID, Body: body})
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID, "updated_at": u.UpdatedAt})
}

// loadDraftToAdd: :did, a draft its author adds a photo or a line to, and
// where its photos go. Also one that was assigned to an item meanwhile: what
// was waiting on a device still joins it.
func (s *Server) loadDraftToAdd(c *gin.Context) (d store.LogDraft, photos string, ok bool) {
	id, err := strconv.ParseInt(c.Param("did"), 10, 64)
	if err == nil {
		d, err = s.q.GetLogDraft(c.Request.Context(), id)
	}
	if err != nil || (!d.AssetID.Valid && !d.WorkshopID.Valid) {
		if err != nil && !isNotFound(err) && id > 0 {
			internalError(c, err)
			return d, "", false
		}
		apiError(c, http.StatusNotFound, "not_found", "Quick log not found.")
		return d, "", false
	}
	if d.AssetID.Valid {
		ac, ok := s.loadAssetID(c, d.AssetID.Int64)
		if !ok || !requireAssetEdit(c, ac) {
			return d, "", false
		}
		photos = fmt.Sprintf("logs/%d/", ac.a.ID)
	} else {
		wc, ok := s.loadWorkshopID(c, d.WorkshopID.Int64)
		if !ok {
			return d, "", false
		}
		photos = fmt.Sprintf("logs/w%d/", wc.w.ID)
	}
	if p, _ := principal(c); p != d.AuthorID {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote it can add to it.")
		return d, "", false
	}
	return d, photos, true
}

// POST /v1/drafts/:did/photos/upload {content_type, size}: where to
// upload a photo for it (its author).
func (s *Server) presignQuickLogPhoto(c *gin.Context) {
	d, _, ok := s.loadDraftToAdd(c)
	if !ok {
		return
	}
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if !logoTypes[in.ContentType] {
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a PNG, JPEG or WebP photo.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxPhotoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A photo can be at most 15 MB.")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpDraftPhotoPrefix(d.ID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// POST /v1/drafts/:did/notes {body, photo_key}: a photo (with a caption) or a
// line, kept in it like an item's working notes (its author).
func (s *Server) addQuickLogNote(c *gin.Context) {
	d, photos, ok := s.loadDraftToAdd(c)
	if !ok {
		return
	}
	s.keepNote(c, d.AuthorID, tmpDraftPhotoPrefix(d.ID), photos, func(context.Context) (int64, error) { return d.ID, nil })
}

// POST /v1/drafts/:did/assign {asset_id}: file a quick log under one of the
// workshop's repairs, projects or tools (anyone in it who may write). It
// becomes its author's draft there, joined to the one they already had.
func (s *Server) assignQuickLog(c *gin.Context) {
	d, wc, ok := s.loadQuickLog(c)
	if !ok {
		return
	}
	if !require(c, wc, workshop.EditContent) {
		return
	}
	var in struct {
		AssetID int64 `json:"asset_id"`
	}
	if c.ShouldBindJSON(&in) != nil || in.AssetID <= 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Choose a repair, project or tool.")
		return
	}
	ctx := c.Request.Context()
	a, err := s.q.GetAsset(ctx, in.AssetID)
	if isNotFound(err) || (err == nil && (!a.WorkshopID.Valid || a.WorkshopID.Int64 != wc.w.ID)) {
		apiError(c, http.StatusBadRequest, "invalid", "Choose a repair, project or tool of this workshop.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if !hasLogbook(a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook. Choose a repair, project or tool.")
		return
	}
	draftID := d.ID
	err = s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		existing, err := q.GetMyDraft(ctx, store.GetMyDraftParams{AssetID: pgInt8(a.ID), AuthorID: d.AuthorID})
		if isNotFound(err) {
			return q.AssignDraft(ctx, store.AssignDraftParams{ID: d.ID, AssetID: pgInt8(a.ID)})
		}
		if err != nil {
			return err
		}
		draftID = existing.ID
		if len([]rune(existing.Body))+len([]rune(d.Body)) > maxLogBody {
			apiError(c, http.StatusBadRequest, "too_long", "With the draft already there it is longer than one entry can be (20000 characters). Post that one first.")
			return errHandled{}
		}
		if err := q.MoveDeviceSends(ctx, store.MoveDeviceSendsParams{IntoID: existing.ID, FromID: d.ID}); err != nil {
			return err
		}
		if err := q.MergeDraftInto(ctx, store.MergeDraftIntoParams{IntoID: existing.ID, FromID: d.ID}); err != nil {
			return err
		}
		return q.DeleteLogDraft(ctx, d.ID)
	})
	if !answered(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"draft_id": draftID, "item": writeItem{ID: a.ID, Kind: a.Kind, Name: a.Name}, "mine": d.AuthorID == wc.user.UserID})
}
