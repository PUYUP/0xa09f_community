package httpapi

// How original each part of a vehicle is, in the words of FIVA's Charter of
// Turin: what is new must be told from what is old, with its year. Anyone who
// sees the vehicle reads the list; which bag a part is in goes to its
// workshop's people only.

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

const maxOriginality = 500

// originalityMarks, in the order they are offered.
var originalityMarks = []struct{ key, label string }{
	{"original", "Original"},
	{"restored", "Original, restored"},
	{"nb", "New, after the original (NB)"},
	{"fr", "New, made without the original (FR)"},
	{"cs", "Added to hold the structure (CS)"},
	{"modified", "Modified"},
}

func markLabel(key string) string {
	for _, m := range originalityMarks {
		if m.key == key {
			return m.label
		}
	}
	return ""
}

type originalPart struct {
	ID        int64  `json:"id"`
	Component string `json:"component"`
	Mark      string `json:"mark"`
	Year      int32  `json:"year,omitempty"` // of the part, or of the work on it
	Note      string `json:"note,omitempty"`
	// The workshop's people only: the bag it was said with.
	BagID int64 `json:"bag_id,omitempty"`
	Bag   int32 `json:"bag,omitempty"`
}

// cleanMark checks a mark and its year (0: not known).
func cleanMark(mark string, year int32) (string, string) {
	if markLabel(mark) == "" {
		return "mark", "Choose how original it is."
	}
	if year != 0 && (year < 1885 || int(year) > time.Now().Year()+1) {
		return "year", "Enter a year from 1885 on, not in the future."
	}
	return "", ""
}

// originality lists a vehicle's parts for who reads it (members: with their bags).
func (s *Server) originality(ctx context.Context, item int64, members bool) ([]originalPart, error) {
	rows, err := s.q.ListOriginality(ctx, item)
	if err != nil {
		return nil, err
	}
	out := make([]originalPart, 0, len(rows))
	for _, r := range rows {
		p := originalPart{ID: r.ID, Component: r.Component, Mark: r.Mark, Year: r.Year.Int32, Note: r.Note}
		if members {
			p.BagID, p.Bag = r.RemovedPartID.Int64, r.Bag
		}
		out = append(out, p)
	}
	return out, nil
}

// withOriginality adds the list to a vehicle (detail).
func (s *Server) withOriginality(ctx context.Context, ac assetCtx, r *assetResponse) (err error) {
	if isVehicle(ac.a.Field, ac.a.Kind) {
		r.Originality, err = s.originality(ctx, ac.a.ID, ac.canSeeOwner)
	}
	return err
}

type originalityInput struct {
	Component string `json:"component"`
	Mark      string `json:"mark"`
	Year      int32  `json:"year"` // 0: not known
	Note      string `json:"note"`
}

func (in *originalityInput) clean() (string, string) {
	var ok bool
	if in.Component, ok = oneLine(in.Component, 120); !ok || in.Component == "" {
		return "component", "Name the part, in at most 120 characters."
	}
	if in.Note, ok = oneLine(in.Note, 500); !ok {
		return "note", "The note can be at most 500 characters."
	}
	return cleanMark(in.Mark, in.Year)
}

func (s *Server) readOriginality(c *gin.Context) (ac assetCtx, in originalityInput, ok bool) {
	if ac, ok = s.loadVehicleWork(c, true); !ok {
		return
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return ac, in, false
	}
	if field, msg := in.clean(); msg != "" {
		badField(c, field, msg)
		return ac, in, false
	}
	return ac, in, true
}

// POST /v1/assets/:id/originality
func (s *Server) addOriginality(c *gin.Context) {
	ac, in, ok := s.readOriginality(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	n, err := s.q.CountOriginality(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	if n >= maxOriginality {
		apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("The list can have at most %d parts.", maxOriginality))
		return
	}
	id, err := s.q.AddOriginality(ctx, store.AddOriginalityParams{AssetID: ac.a.ID, Component: in.Component, Mark: in.Mark, Year: optionalNumber(in.Year), Note: in.Note,
		CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}})
	if err != nil {
		internalError(c, err)
		return
	}
	_ = s.q.TouchAsset(ctx, ac.a.ID)
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func originalityNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "That part is no longer in the list.")
}

// PUT /v1/assets/:id/originality/:oid. Said with a bag: the bag says it too.
func (s *Server) updateOriginality(c *gin.Context) {
	ac, in, ok := s.readOriginality(c)
	if !ok {
		return
	}
	n, err := s.q.SetOriginality(c.Request.Context(), store.SetOriginalityParams{ID: idParam(c, "oid"), AssetID: ac.a.ID, Component: in.Component, Mark: in.Mark, Year: optionalNumber(in.Year), Note: in.Note})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		originalityNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/assets/:id/originality/:oid
func (s *Server) deleteOriginality(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	n, err := s.q.DeleteOriginality(c.Request.Context(), store.DeleteOriginalityParams{ID: idParam(c, "oid"), AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		originalityNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}
