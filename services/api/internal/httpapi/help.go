package httpapi

// Help wanted: a repair or project its people are stuck on ("No sound after
// recapping, the bias reads 0 V"). Anyone who may see it finds it on the
// Needs help list across workshops and in the Feed, and answers in its
// discussion. Its people clear it when solved, or when no longer needed.

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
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
	if err := s.q.SetHelpWanted(c.Request.Context(), store.SetHelpWantedParams{ID: ac.a.ID, Note: note, By: ac.user.UserID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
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
