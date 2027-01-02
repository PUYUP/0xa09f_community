package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/paths"
	"a09f/api/internal/store"
)

type sitemapEntry struct {
	Path      string    `json:"path"`
	UpdatedAt time.Time `json:"updated_at"`
}

// The public pages search engines may index, for the web app's sitemaps:
// public workshops with their lists that are not empty, profiles with
// something on them, their items with something to read (the view
// findable_items), the long logbooks among those from the start, the models
// and brands, and posts on profiles or in public workshops. A sitemap file
// holds at most 50,000 addresses, so each kind comes in files of sitemapChunk,
// listed by a sitemap index.
const sitemapChunk = 40000

// A workshop gives up to five addresses (its page and four lists), so a
// workshops file holds a fifth as many workshops.
const sitemapWorkshopChunk = sitemapChunk / 5

type sitemapSection struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
}

func chunks(n, per int32) int {
	return int((n + per - 1) / per)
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
	stories, err := s.q.CountSitemapStories(ctx, storyPageSize)
	if err != nil {
		internalError(c, err)
		return
	}
	models, err := s.q.CountSitemapModels(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	brands, err := s.q.CountSitemapBrands(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	posts, err := s.q.CountSitemapPosts(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"sections": []sitemapSection{
		{Name: "workshops", Files: chunks(workshops, sitemapWorkshopChunk)}, {Name: "profiles", Files: chunks(profiles, sitemapChunk)},
		{Name: "items", Files: chunks(items, sitemapChunk)}, {Name: "stories", Files: chunks(stories, sitemapChunk)},
		{Name: "models", Files: chunks(models, sitemapChunk)},
		{Name: "brands", Files: chunks(brands, sitemapChunk)}, {Name: "posts", Files: chunks(posts, sitemapChunk)},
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
		per := int32(sitemapWorkshopChunk)
		rows, err := s.q.ListSitemapWorkshops(ctx, store.ListSitemapWorkshopsParams{MaxRows: per, SkipRows: int32(file-1) * per})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, w := range rows {
			out = append(out, sitemapEntry{Path: "/w/" + w.Slug, UpdatedAt: w.UpdatedAt})
			// Its lists, when they have something in them (an empty one is noindex).
			for _, l := range []struct {
				name string
				at   time.Time
			}{{"repairs", w.RepairsAt}, {"projects", w.ProjectsAt}, {"tools", w.ToolsAt}, {"logbook", w.LogbookAt}} {
				if !l.at.IsZero() {
					out = append(out, sitemapEntry{Path: "/w/" + w.Slug + "/" + l.name, UpdatedAt: l.at})
				}
			}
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
	case "stories":
		rows, err := s.q.ListSitemapStories(ctx, store.ListSitemapStoriesParams{PartSize: storyPageSize, MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			path := fmt.Sprintf("/w/%s/%s/%d/story", r.WorkshopSlug, itemSection(r.Kind), r.ID)
			if r.Part > 1 {
				path += fmt.Sprintf("?part=%d", r.Part)
			}
			out = append(out, sitemapEntry{Path: path, UpdatedAt: r.UpdatedAt})
		}
	case "models":
		rows, err := s.q.ListSitemapModels(ctx, store.ListSitemapModelsParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, m := range rows {
			out = append(out, sitemapEntry{Path: paths.Model(m.Field, m.BrandKey, m.ModelKey, m.GenerationKey), UpdatedAt: m.UpdatedAt})
		}
	case "brands":
		rows, err := s.q.ListSitemapBrands(ctx, store.ListSitemapBrandsParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, b := range rows {
			out = append(out, sitemapEntry{Path: paths.Brand(b.Field, b.BrandKey), UpdatedAt: b.UpdatedAt})
		}
	case "posts":
		rows, err := s.q.ListSitemapPosts(ctx, store.ListSitemapPostsParams{MaxRows: limit, SkipRows: offset})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, p := range rows {
			out = append(out, sitemapEntry{Path: fmt.Sprintf("/p/%d", p.ID), UpdatedAt: p.UpdatedAt})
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

// itemSection is where an item's page lives.
func itemSection(kind string) string { return paths.Section(kind) }
