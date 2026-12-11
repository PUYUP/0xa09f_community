package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type sitemapEntry struct {
	Path      string    `json:"path"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GET /v1/sitemap: the public pages search engines may index, for the web
// app's /sitemap.xml. One sitemap holds at most 50,000 URLs; split it into a
// sitemap index before the platform gets near that.
func (s *Server) sitemap(c *gin.Context) {
	ctx := c.Request.Context()
	workshops, err := s.q.ListSitemapWorkshops(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	profiles, err := s.q.ListSitemapProfiles(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]sitemapEntry, 0, len(workshops)+len(profiles))
	for _, w := range workshops {
		out = append(out, sitemapEntry{Path: "/workshops/" + w.Slug, UpdatedAt: w.UpdatedAt})
	}
	for _, p := range profiles {
		out = append(out, sitemapEntry{Path: "/u/" + p.Handle, UpdatedAt: p.UpdatedAt})
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"pages": out})
}
