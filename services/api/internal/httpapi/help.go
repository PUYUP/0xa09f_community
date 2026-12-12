package httpapi

// Help wanted: a repair or project its people are stuck on ("No sound after
// recapping, the bias reads 0 V"). Anyone who may see it finds it on the
// Needs help list across workshops and in the Feed, and answers in its
// discussion. Its workshop's people and whoever commented on it are told.
// Its people close it: solved (marking a comment as the one that helped
// does it too, and keeps which one) or withdrawn. Each request is kept
// (help_requests): the item's help history, and the Solved list.

import (
	"context"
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
	Note  string    `json:"note"`
	Since time.Time `json:"since,omitempty"`
	By    string    `json:"by,omitempty"` // who asked (detail only)
}

// helpAnswer is the comment that solved a help request.
type helpAnswer struct {
	CommentID int64  `json:"comment_id"`
	Body      string `json:"body"` // empty when removed or hidden since
	By        string `json:"by"`
	Handle    string `json:"handle,omitempty"`
	URL       string `json:"url"`
}

type helpHistoryItem struct {
	ID       int64       `json:"id"`
	Note     string      `json:"note"`
	AskedAt  time.Time   `json:"asked_at"`
	AskedBy  string      `json:"asked_by,omitempty"`
	ClosedAt time.Time   `json:"closed_at"`
	Outcome  string      `json:"outcome"` // solved, withdrawn
	Helped   *helpAnswer `json:"helped,omitempty"`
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

// withHelp adds an item's open help request and its help history.
func (s *Server) withHelp(ctx context.Context, r *assetResponse, ac assetCtx) error {
	open, err := s.q.GetOpenHelpRequest(ctx, ac.a.ID)
	switch {
	case err == nil:
		r.Help = &helpWanted{Note: open.Note, Since: open.AskedAt, By: byLabel(open.AskedByName, open.AskedByHandle)}
	case !isNotFound(err):
		return err
	}
	rows, err := s.q.ListHelpHistory(ctx, ac.a.ID)
	if err != nil {
		return err
	}
	slug := ""
	if ac.w != nil {
		slug = ac.w.Slug
	}
	for _, h := range rows {
		it := helpHistoryItem{ID: h.ID, Note: h.Note, AskedAt: h.AskedAt, AskedBy: byLabel(h.AskedByName, h.AskedByHandle), ClosedAt: h.ClosedAt, Outcome: h.Outcome}
		if slug != "" {
			it.Helped = helpAnswerOf(slug, ac.a.Kind, ac.a.ID, h.HelpedCommentID, h.HelpedEntryID, h.HelpedBody, h.HelperHandle, h.HelperName)
		}
		r.HelpHistory = append(r.HelpHistory, it)
	}
	return nil
}

// PUT /v1/assets/:id/help {note}: ask for help, or change what is asked.
func (s *Server) setHelpWanted(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasStatus(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "invalid", "Only repairs and projects can ask for help.")
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	note := strings.TrimSpace(in.Note)
	switch {
	case note == "":
		apiError(c, http.StatusBadRequest, "invalid", "Say what you are stuck on, so people know how to help.")
		return
	case len([]rune(note)) > maxHelpNote:
		apiError(c, http.StatusBadRequest, "invalid", "Keep it under 1000 characters; details can go in the discussion.")
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		open, err := q.GetOpenHelpRequest(ctx, ac.a.ID)
		if err == nil { // a changed note: nobody is told again
			return q.SetHelpRequestNote(ctx, store.SetHelpRequestNoteParams{ID: open.ID, Note: note})
		}
		if !isNotFound(err) {
			return err
		}
		if _, err := q.AddHelpRequest(ctx, store.AddHelpRequestParams{AssetID: ac.a.ID, Note: note, AskedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}}); err != nil {
			return err
		}
		if ac.w == nil {
			return nil
		}
		return s.notifyHelpAsked(ctx, tx, q, ac, note)
	})
	if err != nil {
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
		muted, err := q.IsThreadMuted(ctx, store.IsThreadMutedParams{UserID: to, AssetID: ac.a.ID, EntryID: 0})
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

// DELETE /v1/assets/:id/help?outcome=solved|withdrawn: close the request
// (solved by default). It stays in the item's help history.
func (s *Server) clearHelpWanted(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	outcome := c.DefaultQuery("outcome", "solved")
	if outcome != "solved" && outcome != "withdrawn" {
		apiError(c, http.StatusBadRequest, "invalid", "Solved or withdrawn.")
		return
	}
	if _, err := s.q.CloseHelpRequest(c.Request.Context(), store.CloseHelpRequestParams{
		AssetID: ac.a.ID, ClosedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Outcome: pgtype.Text{String: outcome, Valid: true},
	}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type helpItem struct {
	RequestID     int64        `json:"request_id"`
	ID            int64        `json:"id"`
	Kind          string       `json:"kind"`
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
	viewer, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	rows, err := s.q.ListHelpRequests(ctx, store.ListHelpRequestsParams{Solved: solved, Kind: kind, Viewer: viewer.UserID, Before: before, MaxRows: helpPageSize + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	total, err := s.q.CountHelpRequests(ctx, store.CountHelpRequestsParams{Solved: false, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	solvedTotal, err := s.q.CountHelpRequests(ctx, store.CountHelpRequestsParams{Solved: true, Viewer: viewer.UserID})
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
			RequestID: r.RequestID, ID: r.ID, Kind: r.Kind, Name: r.Name, Status: r.Status,
			Workshop: feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName},
			Help:     helpWanted{Note: r.Note, Since: r.AskedAt, By: byLabel(r.AskedByName, r.AskedByHandle)},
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
