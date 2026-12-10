package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
)

const discoverPerPage = 24

type discoverQuery struct {
	Page int32  `form:"page" binding:"omitempty,min=1,max=10000"`
	Q    string `form:"q"` // full-text search, see searchQuery
}

// GET /v1/discover/workshops?q=...&page=N: workshops to look around in. Readable
// signed out (public ones only). There is no "join": people become members
// by being invited by the workshop.
func (s *Server) discoverWorkshops(c *gin.Context) {
	var in discoverQuery
	if err := c.ShouldBindQuery(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_page", "The page must be a number from 1.")
		return
	}
	if in.Page == 0 {
		in.Page = 1
	}
	viewer, signedIn := authn.FromContext(c)
	query := searchQuery(in.Q)
	ctx := c.Request.Context()
	total, err := s.q.CountDiscoverWorkshops(ctx, store.CountDiscoverWorkshopsParams{SignedIn: signedIn, ViewerID: viewer.UserID, Query: query})
	if err != nil {
		internalError(c, err)
		return
	}
	rows, err := s.q.ListDiscoverWorkshops(ctx, store.ListDiscoverWorkshopsParams{
		SignedIn: signedIn, ViewerID: viewer.UserID, Query: query,
		MaxRows: discoverPerPage, SkipRows: (in.Page - 1) * discoverPerPage,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]workshopResponse, 0, len(rows))
	for _, r := range rows {
		resp := s.toWorkshopResponse(store.Workshop{
			Slug: r.Slug, Name: r.Name, Description: r.Description, Visibility: r.Visibility,
			CreatedAt: r.CreatedAt, LogoKey: r.LogoKey,
		}, "")
		resp.Permissions = nil
		count := r.MemberCount
		resp.MemberCount = &count
		resp.OwnerName = notify.DisplayName(r.OwnerDisplayName, r.OwnerHandle)
		resp.OwnerHandle = r.OwnerHandle
		out = append(out, resp)
	}
	c.JSON(http.StatusOK, gin.H{"workshops": out, "page": in.Page, "per_page": discoverPerPage, "total": total})
}
