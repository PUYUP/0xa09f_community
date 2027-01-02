package httpapi

// "New entry" from anywhere (the header): one call gives the dialog what it
// needs. The workshops one may write in, for the one chosen its repairs and
// projects still going and what one wrote about lately, and one's drafts
// across workshops (to continue).

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

type writeItem struct {
	ID            int64   `json:"id"`
	Kind          string  `json:"kind"`
	VehicleType   string  `json:"vehicle_type,omitempty"`
	Name          string  `json:"name"`
	Status        string  `json:"status,omitempty"`
	CoverThumbURL *string `json:"cover_thumb_url"`
}

type myDraft struct {
	ID        int64        `json:"id"`
	Item      *writeItem   `json:"item,omitempty"` // nil: a quick log, not assigned yet
	Workshop  feedWorkshop `json:"workshop"`
	Body      string       `json:"body,omitempty"`
	Notes     int32        `json:"notes"`
	LastNote  string       `json:"last_note,omitempty"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// GET /v1/me/write?workshop=<slug>
func (s *Server) myWrite(c *gin.Context) {
	p, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	ws, err := s.q.ListWritableWorkshops(ctx, p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	out := gin.H{"workshops": []feedWorkshop{}, "workshop": "", "bench": []writeItem{}, "recent": []writeItem{}, "drafts": []myDraft{}}
	list := make([]feedWorkshop, 0, len(ws))
	var chosen *store.ListWritableWorkshopsRow
	for i, w := range ws {
		list = append(list, feedWorkshop{Slug: w.Slug, Name: w.Name})
		if w.Slug == c.Query("workshop") || (chosen == nil && i == 0) {
			chosen = &ws[i]
		}
	}
	out["workshops"] = list
	thumb := func(k string) *string {
		if k == "" {
			return nil
		}
		u := s.store.URL(k)
		return &u
	}
	if chosen != nil {
		out["workshop"] = chosen.Slug
		bench, err := s.q.ListBench(ctx, pgInt8(chosen.ID))
		if err != nil {
			internalError(c, err)
			return
		}
		b := make([]writeItem, 0, len(bench))
		for _, r := range bench {
			b = append(b, writeItem{ID: r.ID, Kind: r.Kind, Name: r.Name, Status: r.Status, CoverThumbURL: thumb(r.CoverThumbKey)})
		}
		out["bench"] = b
		recent, err := s.q.ListMyRecentItems(ctx, store.ListMyRecentItemsParams{UserID: pgInt8(p.UserID), WorkshopID: pgInt8(chosen.ID)})
		if err != nil {
			internalError(c, err)
			return
		}
		rc := make([]writeItem, 0, len(recent))
		for _, r := range recent {
			rc = append(rc, writeItem{ID: r.ID, Kind: r.Kind, Name: r.Name, Status: r.Status, CoverThumbURL: thumb(r.CoverThumbKey)})
		}
		out["recent"] = rc
	}
	drafts, err := s.q.ListMyDrafts(ctx, p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	d := make([]myDraft, 0, len(drafts))
	for _, r := range drafts {
		var item *writeItem
		if r.AssetID != 0 {
			item = &writeItem{ID: r.AssetID, Kind: r.AssetKind, VehicleType: r.VehicleType, Name: r.AssetName}
		}
		d = append(d, myDraft{
			ID: r.ID, Item: item,
			Workshop: feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName},
			Body:     excerpt(r.Body, 160), Notes: r.Notes, LastNote: excerpt(r.LastNote, 120), UpdatedAt: r.UpdatedAt,
		})
	}
	out["drafts"] = d
	c.JSON(http.StatusOK, out)
}

func pgInt8(n int64) pgtype.Int8 { return pgtype.Int8{Int64: n, Valid: true} }
