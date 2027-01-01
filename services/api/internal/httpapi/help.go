package httpapi

// Help wanted: a repair or project its people are stuck on ("No sound after
// recapping, the bias reads 0 V"). Anyone who may see it finds it on the
// Needs help list across workshops and in the Feed, and answers in its
// discussion. Its workshop's people and whoever commented on it are told.
// Each request is a thread in the item's discussion (its first comment says
// what is stuck; answers are its replies), up to 3 open at once. Its people
// close it: solved (marking a reply as the one that helped does it, and
// keeps which one) or withdrawn. Requests are kept (help_requests): the
// thread stays marked, and solved ones make the Solved list.

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

const (
	maxHelpNote  = 1000
	helpPageSize = 20
)

type helpWanted struct {
	ID        int64     `json:"id,omitempty"`
	Note      string    `json:"note"`
	Since     time.Time `json:"since,omitempty"`
	By        string    `json:"by,omitempty"`         // who asked
	CommentID int64     `json:"comment_id,omitempty"` // its thread in the discussion
	Answers   int32     `json:"answers"`              // replies in that thread
}

// maxOpenHelp: separate problems, separate threads; a few at once.
const maxOpenHelp = 3

// helpAnswer is the comment that solved a help request.
type helpAnswer struct {
	CommentID int64  `json:"comment_id"`
	Body      string `json:"body"` // empty when removed or hidden since
	By        string `json:"by"`
	Handle    string `json:"handle,omitempty"`
	URL       string `json:"url"`
}

func helpAnswerOf(slug, kind string, assetID, commentID, entryID int64, body, handle, name string) *helpAnswer {
	if commentID == 0 {
		return nil
	}
	base := "/w/" + slug + "/" + itemSection(kind) + "/" + strconv.FormatInt(assetID, 10)
	url := base + "?tab=discussion#comment-" + strconv.FormatInt(commentID, 10)
	if entryID != 0 {
		url = base + "/log/" + strconv.FormatInt(entryID, 10) + "#comment-" + strconv.FormatInt(commentID, 10)
	}
	by := byLabel(name, handle)
	if by == "" {
		by = "Someone"
	}
	return &helpAnswer{CommentID: commentID, Body: excerpt(body, 280), By: by, Handle: handle, URL: url}
}

func excerpt(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return strings.TrimSpace(string(r[:n])) + "\u2026"
}

// withHelp adds an item's open help requests (each a thread in its discussion).
func (s *Server) withHelp(ctx context.Context, r *assetResponse, ac assetCtx) error {
	rows, err := s.q.ListOpenHelp(ctx, ac.a.ID)
	if err != nil {
		return err
	}
	for _, h := range rows {
		r.HelpOpen = append(r.HelpOpen, helpWanted{ID: h.ID, Note: h.Note, Since: h.AskedAt, By: byLabel(h.AskedByName, h.AskedByHandle), CommentID: h.CommentID, Answers: h.Answers})
	}
	return nil
}

func cleanHelpNote(c *gin.Context) (string, bool) {
	var in struct {
		Note string `json:"note"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return "", false
	}
	note := strings.TrimSpace(in.Note)
	switch {
	case note == "":
		apiError(c, http.StatusBadRequest, "invalid", "Say what you are stuck on, so people know how to help.")
		return "", false
	case len([]rune(note)) > maxHelpNote:
		apiError(c, http.StatusBadRequest, "invalid", "Keep it under 1000 characters; details can go in the replies.")
		return "", false
	}
	return note, true
}

var errHelpFull = errors.New("help full")

// POST /v1/assets/:id/help {note}: ask for help with one problem. It starts
// a thread in the item's discussion; up to 3 open at once.
func (s *Server) askHelp(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasStatus(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "invalid", "Only repairs and projects can ask for help.")
		return
	}
	note, ok := cleanHelpNote(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if msg := s.commentRateLimit(ctx, ac.user.UserID); msg != "" {
		apiError(c, http.StatusTooManyRequests, "too_many", msg)
		return
	}
	var id int64
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // one at a time per item
			return err
		}
		n, err := q.CountOpenHelp(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxOpenHelp {
			return errHelpFull
		}
		cm, err := q.AddComment(ctx, store.AddCommentParams{
			Thread: ac.a.ContentID, AuthorID: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Body: note,
		})
		if err != nil {
			return err
		}
		if err := syncTags(ctx, q, cm.ContentID, "text", extractTags(note)); err != nil {
			return err
		}
		h, err := q.AddHelpRequest(ctx, store.AddHelpRequestParams{
			AssetID: ac.a.ID, Note: note, AskedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, CommentID: pgtype.Int8{Int64: cm.ID, Valid: true},
		})
		if err != nil {
			return err
		}
		id = h.ID
		if ac.w == nil {
			return nil
		}
		return s.notifyHelpAsked(ctx, tx, q, ac, note)
	})
	if errors.Is(err, errHelpFull) {
		apiError(c, http.StatusConflict, "help_full", "This item already asks for help with 3 problems. Close one first.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

// loadHelp resolves :rid and its item, for the item's people.
func (s *Server) loadHelp(c *gin.Context) (assetCtx, store.HelpRequest, bool) {
	id, err := strconv.ParseInt(c.Param("rid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Help request not found.")
		return assetCtx{}, store.HelpRequest{}, false
	}
	h, err := s.q.GetHelpRequest(c.Request.Context(), id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Help request not found.")
		return assetCtx{}, h, false
	}
	if err != nil {
		internalError(c, err)
		return assetCtx{}, h, false
	}
	ac, ok := s.loadAssetID(c, h.AssetID)
	if !ok || !requireAssetEdit(c, ac) {
		return ac, h, false
	}
	return ac, h, true
}

// PATCH /v1/help/:rid {note}: change what is asked (its thread's first comment too).
func (s *Server) editHelp(c *gin.Context) {
	_, h, ok := s.loadHelp(c)
	if !ok {
		return
	}
	note, ok := cleanHelpNote(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if err := q.SetHelpRequestNote(ctx, store.SetHelpRequestNoteParams{ID: h.ID, Note: note}); err != nil {
			return err
		}
		if h.CommentID.Valid {
			cm, err := q.EditComment(ctx, store.EditCommentParams{ID: h.CommentID.Int64, Body: note})
			if isNotFound(err) {
				return nil // the thread was removed: the note alone changes
			}
			if err != nil {
				return err
			}
			if err := syncTags(ctx, q, cm.ContentID, "text", extractTags(note)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/help/:rid?outcome=solved|withdrawn: close one request (solved
// by default). Its thread stays in the discussion, marked.
func (s *Server) closeHelp(c *gin.Context) {
	ac, h, ok := s.loadHelp(c)
	if !ok {
		return
	}
	outcome := c.DefaultQuery("outcome", "solved")
	if outcome != "solved" && outcome != "withdrawn" {
		apiError(c, http.StatusBadRequest, "invalid", "Solved or withdrawn.")
		return
	}
	if _, err := s.q.CloseHelpRequest(c.Request.Context(), store.CloseHelpRequestParams{
		ID: h.ID, ClosedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Outcome: pgtype.Text{String: outcome, Valid: true},
	}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// notifyHelpAsked tells the workshop's people and whoever commented on the
// item (not who muted its discussion, never the asker).
func (s *Server) notifyHelpAsked(ctx context.Context, tx pgx.Tx, q *store.Queries, ac assetCtx, note string) error {
	people, err := q.HelpAudience(ctx, store.HelpAudienceParams{
		WorkshopID: ac.w.ID, AssetID: ac.a.ID, WithCommenters: workshop.Visibility(ac.w.Visibility) != workshop.Private,
	})
	if err != nil {
		return err
	}
	data := workshopData(*ac.w, "item_name", ac.a.Name, "item_section", itemSection(ac.a.Kind),
		"item_id", strconv.FormatInt(ac.a.ID, 10), "note", excerpt(note, 140))
	for _, to := range people {
		if to == ac.user.UserID {
			continue
		}
		muted, err := q.IsThreadMuted(ctx, store.IsThreadMutedParams{UserID: to, Thread: ac.a.ContentID})
		if err != nil {
			return err
		}
		if muted {
			continue
		}
		if err := s.notify.Add(ctx, tx, notify.Input{Recipient: to, Kind: notify.HelpAsked, Actor: ac.user.UserID, ItemID: ac.a.ID, Data: data}); err != nil {
			return err
		}
	}
	return nil
}

type helpItem struct {
	RequestID     int64        `json:"request_id"`
	ID            int64        `json:"id"`
	Kind          string       `json:"kind"`
	Field         string       `json:"field"`
	Name          string       `json:"name"`
	Status        string       `json:"status,omitempty"`
	CoverThumbURL *string      `json:"cover_thumb_url"`
	Workshop      feedWorkshop `json:"workshop"`
	Help          helpWanted   `json:"help"`
	Answers       int32        `json:"answers"`
	SolvedAt      *time.Time   `json:"solved_at,omitempty"`
	Helped        *helpAnswer  `json:"helped,omitempty"`
}

// GET /v1/help?show=solved&kind=device|project&before=<request id>: the
// Needs help list (newest asked first), or what was solved (newest first).
func (s *Server) listHelpWanted(c *gin.Context) {
	kind := c.Query("kind")
	if kind != "" && !hasStatus(kind) {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown kind.")
		return
	}
	solved := c.Query("show") == "solved"
	var before int64
	if raw := c.Query("before"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n <= 0 {
			apiError(c, http.StatusBadRequest, "invalid", "Unknown page.")
			return
		}
		before = n
	}
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	viewer, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	rows, err := s.q.ListHelpRequests(ctx, store.ListHelpRequestsParams{Solved: solved, Kind: kind, Field: field, Viewer: viewer.UserID, Before: before, MaxRows: helpPageSize + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	total, err := s.q.CountHelpRequests(ctx, store.CountHelpRequestsParams{Solved: false, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	solvedTotal, err := s.q.CountHelpRequests(ctx, store.CountHelpRequestsParams{Solved: true, Field: field, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > helpPageSize
	if more {
		rows = rows[:helpPageSize]
	}
	out := make([]helpItem, 0, len(rows))
	for _, r := range rows {
		it := helpItem{
			RequestID: r.RequestID, ID: r.ID, Kind: r.Kind, Field: r.Field, Name: r.Name, Status: r.Status,
			Workshop: feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName},
			Help:     helpWanted{ID: r.RequestID, Note: r.Note, Since: r.AskedAt, By: byLabel(r.AskedByName, r.AskedByHandle), CommentID: r.CommentID, Answers: r.Answers},
			Answers:  r.Answers,
			Helped:   helpAnswerOf(r.WorkshopSlug, r.Kind, r.ID, r.HelpedCommentID, r.HelpedEntryID, r.HelpedBody, r.HelperHandle, r.HelperName),
		}
		if solved {
			t := r.ClosedAt
			it.SolvedAt = &t
		}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			it.CoverThumbURL = &u
		}
		out = append(out, it)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "has_more": more, "total": total, "solved_total": solvedTotal})
}
