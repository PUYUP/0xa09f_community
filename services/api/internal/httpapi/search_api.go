package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

// GET /v1/search?q=…&type=all|models|items|entries|comments|posts|workshops|people&page=1
//
// Search across a09f: only what the viewer may see. "all" gives the first
// few of each kind; a kind gives a page of 20. counts are per kind, for the
// tabs. A device's owner (name, address, contact) is never searched.

const (
	searchPageSize = 20
	searchAllSize  = 3
	searchMaxPage  = 50
)

var searchTypes = map[string]bool{"all": true, "models": true, "items": true, "entries": true, "comments": true, "posts": true, "workshops": true, "people": true}

type searchWorkshopRef struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type searchItem struct {
	ID            int64             `json:"id"`
	Kind          string            `json:"kind"`
	Field         string            `json:"field"`
	VehicleType   string            `json:"vehicle_type,omitempty"`
	Name          string            `json:"name"`
	Brand         string            `json:"brand,omitempty"`
	Model         string            `json:"model,omitempty"`
	Status        string            `json:"status,omitempty"`
	Outcome       string            `json:"outcome,omitempty"`
	Workshop      searchWorkshopRef `json:"workshop"`
	CoverThumbURL *string           `json:"cover_thumb_url"`
	Snippet       string            `json:"snippet,omitempty"` // from its notes, when they match
}

type searchModel struct {
	Brand         string `json:"brand"`
	Model         string `json:"model"`
	Generation    string `json:"generation,omitempty"` // a vehicle's
	BrandKey      string `json:"brand_key"`
	ModelKey      string `json:"model_key"`
	GenerationKey string `json:"generation_key,omitempty"`
	Field         string `json:"field"`
	Repairs       int32  `json:"repairs"`
	Projects      int32  `json:"projects"`
	Fixed         int32  `json:"fixed"`
	Tools         int32  `json:"tools"`
}

type searchAssetRef struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Field       string `json:"field,omitempty"`
	VehicleType string `json:"vehicle_type,omitempty"`
	Name        string `json:"name"`
}

type searchEntry struct {
	ID        int64             `json:"id"`
	Title     string            `json:"title,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	Asset     searchAssetRef    `json:"asset"`
	Workshop  searchWorkshopRef `json:"workshop"`
	Author    *commentAuthor    `json:"author,omitempty"`
	Snippet   string            `json:"snippet"`
}

type searchComment struct {
	ID        int64              `json:"id"`
	CreatedAt time.Time          `json:"created_at"`
	IsReply   bool               `json:"is_reply"`
	Author    *commentAuthor     `json:"author,omitempty"`
	Asset     *searchAssetRef    `json:"asset,omitempty"`    // on an item (or one of its logbook entries)
	EntryID   int64              `json:"entry_id,omitempty"` // on a logbook entry
	PostID    int64              `json:"post_id,omitempty"`  // on a post
	Workshop  *searchWorkshopRef `json:"workshop,omitempty"`
	Snippet   string             `json:"snippet"`
}

type searchPost struct {
	ID            int64              `json:"id"`
	CreatedAt     time.Time          `json:"created_at"`
	Author        commentAuthor      `json:"author"`
	Workshop      *searchWorkshopRef `json:"workshop,omitempty"` // absent: on the author's profile
	CoverThumbURL *string            `json:"cover_thumb_url"`
	Snippet       string             `json:"snippet"`
}

type searchWorkshop struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Visibility  string   `json:"visibility"`
	LogoURL     *string  `json:"logo_url"`
	Fields      []string `json:"fields"`
	OwnerHandle string   `json:"owner_handle,omitempty"`
	OwnerName   string   `json:"owner_name,omitempty"`
}

type searchPerson struct {
	Handle      string  `json:"handle"`
	DisplayName string  `json:"display_name"`
	Bio         string  `json:"bio"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
}

func (a *searchPerson) avatarSlot() (string, **string) { return a.Handle, &a.AvatarURL }

type searchResponse struct {
	Query     string                `json:"query"`
	Type      string                `json:"type"`
	Page      int                   `json:"page"`
	Counts    store.SearchCountsRow `json:"counts"`
	Models    []searchModel         `json:"models"`
	Items     []searchItem          `json:"items"`
	Entries   []searchEntry         `json:"entries"`
	Comments  []searchComment       `json:"comments"`
	Posts     []searchPost          `json:"posts"`
	Workshops []searchWorkshop      `json:"workshops"`
	People    []searchPerson        `json:"people"`
	HasMore   bool                  `json:"has_more"`
}

func authorOf(handle, name string) *commentAuthor {
	if handle == "" {
		return nil // their account is gone
	}
	return &commentAuthor{Handle: handle, Name: name}
}

func (s *Server) search(c *gin.Context) {
	typ := c.DefaultQuery("type", "all")
	if !searchTypes[typ] {
		apiError(c, http.StatusBadRequest, "invalid_type", "Unknown kind of result.")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	page = max(1, min(page, searchMaxPage))
	out := searchResponse{
		Query: c.Query("q"), Type: typ, Page: page,
		Models: []searchModel{}, Items: []searchItem{}, Entries: []searchEntry{}, Comments: []searchComment{},
		Posts: []searchPost{}, Workshops: []searchWorkshop{}, People: []searchPerson{},
	}
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	query := searchQuery(out.Query)
	if query == "" {
		c.JSON(http.StatusOK, out)
		return
	}
	marks := searchMarks(out.Query)
	p, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	var err error
	if out.Counts, err = s.q.SearchCounts(ctx, store.SearchCountsParams{Query: query, Viewer: p.UserID, Field: field}); err != nil {
		internalError(c, err)
		return
	}

	// "all": a few of each; a kind: one page, one more to know if there is a next.
	lim, off := int32(searchAllSize), int32(0)
	if typ != "all" {
		lim, off = searchPageSize+1, int32((page-1)*searchPageSize)
	}
	want := func(t string) bool { return typ == "all" || typ == t }
	url := func(key string) *string {
		if key == "" {
			return nil
		}
		u := s.store.URL(key)
		return &u
	}
	n := 0

	if want("models") {
		rows, err := s.q.SearchModels(ctx, store.SearchModelsParams{Query: query, Viewer: p.UserID, Field: field, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			out.Models = append(out.Models, searchModel{Brand: r.Brand, Model: r.Model, BrandKey: r.BrandKey, ModelKey: r.ModelKey, Generation: r.Generation, GenerationKey: r.GenerationKey, Field: r.Field,
				Repairs: r.Repairs, Projects: r.Projects, Fixed: r.Fixed, Tools: r.Tools})
		}
		n = len(rows)
	}
	if want("items") {
		rows, err := s.q.SearchItems(ctx, store.SearchItemsParams{Query: query, Marks: marks, Viewer: p.UserID, Field: field, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			out.Items = append(out.Items, searchItem{ID: r.ID, Kind: r.Kind, Field: r.Field, VehicleType: r.VehicleType, Name: r.Name, Brand: r.Brand, Model: r.Model, Status: r.Status, Outcome: r.Outcome,
				Workshop: searchWorkshopRef{Slug: r.WorkshopSlug, Name: r.WorkshopName}, CoverThumbURL: url(r.CoverThumbKey), Snippet: r.Snippet})
		}
		n = len(rows)
	}
	if want("entries") {
		rows, err := s.q.SearchEntries(ctx, store.SearchEntriesParams{Query: query, Marks: marks, Viewer: p.UserID, Field: field, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			out.Entries = append(out.Entries, searchEntry{ID: r.ID, Title: r.Title, CreatedAt: r.CreatedAt,
				Asset: searchAssetRef{ID: r.AssetID, Kind: r.AssetKind, Field: r.AssetField, VehicleType: r.VehicleType, Name: r.AssetName}, Workshop: searchWorkshopRef{Slug: r.WorkshopSlug, Name: r.WorkshopName},
				Author: authorOf(r.AuthorHandle, r.AuthorName), Snippet: r.Snippet})
		}
		n = len(rows)
	}
	if want("comments") {
		rows, err := s.q.SearchComments(ctx, store.SearchCommentsParams{Query: query, Marks: marks, Viewer: p.UserID, Field: field, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			sc := searchComment{ID: r.ID, CreatedAt: r.CreatedAt, IsReply: r.IsReply, Author: authorOf(r.AuthorHandle, r.AuthorName),
				EntryID: r.EntryID, PostID: r.PostID, Snippet: r.Snippet}
			if r.AssetID != 0 {
				sc.Asset = &searchAssetRef{ID: r.AssetID, Kind: r.AssetKind, VehicleType: r.VehicleType, Name: r.AssetName}
			}
			if r.WorkshopSlug != "" {
				sc.Workshop = &searchWorkshopRef{Slug: r.WorkshopSlug, Name: r.WorkshopName}
			}
			out.Comments = append(out.Comments, sc)
		}
		n = len(rows)
	}
	if want("posts") {
		rows, err := s.q.SearchPosts(ctx, store.SearchPostsParams{Query: query, Marks: marks, Viewer: p.UserID, Field: field, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			sp := searchPost{ID: r.ID, CreatedAt: r.CreatedAt, Author: commentAuthor{Handle: r.AuthorHandle, Name: r.AuthorName},
				CoverThumbURL: url(r.CoverThumbKey), Snippet: r.Snippet}
			if r.WorkshopSlug != "" {
				sp.Workshop = &searchWorkshopRef{Slug: r.WorkshopSlug, Name: r.WorkshopName}
			}
			out.Posts = append(out.Posts, sp)
		}
		n = len(rows)
	}
	if want("workshops") {
		rows, err := s.q.SearchWorkshops(ctx, store.SearchWorkshopsParams{Query: query, Viewer: p.UserID, Field: field, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			sw := searchWorkshop{Slug: r.Slug, Name: r.Name, Description: r.Description, Visibility: r.Visibility, Fields: r.Fields, OwnerHandle: r.OwnerHandle, OwnerName: r.OwnerName}
			if r.LogoKey.Valid {
				sw.LogoURL = url(r.LogoKey.String)
			}
			out.Workshops = append(out.Workshops, sw)
		}
		n = len(rows)
	}
	if want("people") {
		rows, err := s.q.SearchPeople(ctx, store.SearchPeopleParams{Query: query, Lim: lim, Off: off})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			out.People = append(out.People, searchPerson{Handle: r.Handle, DisplayName: r.DisplayName, Bio: r.Bio})
		}
		n = len(rows)
	}

	if typ != "all" && n > searchPageSize {
		out.HasMore = true
		out.Models = trim(out.Models)
		out.Items = trim(out.Items)
		out.Entries = trim(out.Entries)
		out.Comments = trim(out.Comments)
		out.Posts = trim(out.Posts)
		out.Workshops = trim(out.Workshops)
		out.People = trim(out.People)
	}
	s.peopleJSON(c, http.StatusOK, out)
}

// trim drops the extra row fetched to know whether there is a next page.
func trim[T any](xs []T) []T {
	if len(xs) > searchPageSize {
		return xs[:searchPageSize]
	}
	return xs
}
