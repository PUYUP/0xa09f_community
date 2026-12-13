package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/store"
)

type sitemapEntry struct {
	Path      string    `json:"path"`
	UpdatedAt time.Time `json:"updated_at"`
}

// The public pages search engines may index, for the web app's sitemaps:
// public workshops, profiles with something on them, the devices and
// tools of public workshops, and their device models. A sitemap file holds at most 50,000 addresses,
// so each kind comes in files of sitemapChunk, listed by a sitemap index.
const sitemapChunk = 40000

type sitemapSection struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
}

func chunks(n int32) int {
	return int((n + sitemapChunk - 1) / sitemapChunk)
}

// GET /v1/sitemap: the index, how many files each kind takes.
func (s *Server) sitemap(c *gin.Context) {
	ctx := c.Request.Context()
	workshops, err := s.q.CountSitemapWorkshops(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	profiles, err := s.q.CountSitemapProfiles(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	items, err := s.q.CountSitemapAssets(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	models, err := s.q.CountSitemapModels(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"sections": []sitemapSection{
		{Name: "workshops", Files: chunks(workshops)}, {Name: "profiles", Files: chunks(profiles)}, {Name: "items", Files: chunks(items)},
		{Name: "models", Files: chunks(models)},
	}})
}

// GET /v1/sitemap/:section/:file (file from 1): one sitemap's addresses.
func (s *Server) sitemapFile(c *gin.Context) {
	file, err := strconv.Atoi(c.Param("file"))
	if err != nil || file < 1 || file > 10000 {
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	ctx := c.Request.Context()
	limit, offset := int32(sitemapChunk), int32((file-1)*sitemapChunk)
	var out []sitemapEntry
	switch c.Param("section") {
	case "workshops":
		rows, err := s.q.ListSitemapWorkshops(ctx, store.ListSitemapWorkshopsParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, w := range rows {
			out = append(out, sitemapEntry{Path: "/w/" + w.Slug, UpdatedAt: w.UpdatedAt})
		}
	case "profiles":
		rows, err := s.q.ListSitemapProfiles(ctx, store.ListSitemapProfilesParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, p := range rows {
			out = append(out, sitemapEntry{Path: "/u/" + p.Handle, UpdatedAt: p.UpdatedAt})
		}
	case "items":
		rows, err := s.q.ListSitemapAssets(ctx, store.ListSitemapAssetsParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, a := range rows {
			out = append(out, sitemapEntry{Path: fmt.Sprintf("/w/%s/%s/%d", a.WorkshopSlug, itemSection(a.Kind), a.ID), UpdatedAt: a.UpdatedAt})
		}
	case "models":
		rows, err := s.q.ListSitemapModels(ctx, store.ListSitemapModelsParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, m := range rows {
			out = append(out, sitemapEntry{Path: "/models/" + m.BrandKey + "/" + m.ModelKey, UpdatedAt: m.UpdatedAt})
		}
	default:
		apiError(c, http.StatusNotFound, "not_found", "Not found.")
		return
	}
	if out == nil {
		out = []sitemapEntry{}
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"pages": out})
}

// itemSection is where an item's page lives: repairs (devices), projects,
// or the inventory (tools and parts).
func itemSection(kind string) string {
	switch kind {
	case "device":
		return "repairs"
	case "project":
		return "projects"
	}
	return "inventory"
}
