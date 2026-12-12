package httpapi

// Help wanted: a repair or project its people are stuck on ("No sound after
// recapping, the bias reads 0 V"). Anyone who may see it finds it on the
// Needs help list across workshops and in the Feed, and answers in its
// discussion. Its workshop's people and whoever commented on it are told.
// Its people clear it when solved (marking a comment as the one that helped
// does it too), or when no longer needed.

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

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
	Since time.Time `json:"since"`
	By    string    `json:"by,omitempty"` // who asked (detail only)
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
		if err := q.SetHelpWanted(ctx, store.SetHelpWantedParams{ID: ac.a.ID, Note: note, By: ac.user.UserID}); err != nil {
			return err
		}
		if ac.a.HelpWantedAt.Valid || ac.w == nil {
			return nil // a changed note: nobody is told again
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
	short := note
	if r := []rune(short); len(r) > 140 {
		short = strings.TrimSpace(string(r[:140])) + "\u2026"
	}
	data := workshopData(*ac.w, "item_name", ac.a.Name, "item_section", itemSection(ac.a.Kind),
		"item_id", strconv.FormatInt(ac.a.ID, 10), "note", short)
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

// DELETE /v1/assets/:id/help: solved, or no longer needed.
func (s *Server) clearHelpWanted(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if err := s.q.ClearHelpWanted(c.Request.Context(), ac.a.ID); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type helpItem struct {
	ID            int64        `json:"id"`
	Kind          string       `json:"kind"`
	Name          string       `json:"name"`
	Status        string       `json:"status,omitempty"`
	CoverThumbURL *string      `json:"cover_thumb_url"`
	Workshop      feedWorkshop `json:"workshop"`
	Help          helpWanted   `json:"help"`
	Answers       int32        `json:"answers"`
	LastAnswerAt  *time.Time   `json:"last_answer_at,omitempty"`
}

// GET /v1/help?kind=device|project&before=<item id>: the Needs help list.
func (s *Server) listHelpWanted(c *gin.Context) {
	kind := c.Query("kind")
	if kind != "" && !hasStatus(kind) {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown kind.")
		return
	}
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
	rows, err := s.q.ListHelpWanted(ctx, store.ListHelpWantedParams{Kind: kind, Viewer: viewer.UserID, Before: before, MaxRows: helpPageSize + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	total, err := s.q.CountHelpWanted(ctx, viewer.UserID)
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
			ID: r.ID, Kind: r.Kind, Name: r.Name, Status: r.Status,
			Workshop: feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName},
			Help:     helpWanted{Note: r.HelpNote, Since: r.HelpWantedAt, By: byLabel(r.ByName, r.ByHandle)},
			Answers:  r.Answers,
		}
		if r.Answers > 0 {
			t := r.LastAnswerAt
			it.LastAnswerAt = &t
		}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			it.CoverThumbURL = &u
		}
		out = append(out, it)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "has_more": more, "total": total})
}
