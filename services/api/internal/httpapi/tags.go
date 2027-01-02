package httpapi

// Hashtags: #smps, #tubes... written in an item's notes, a logbook entry or
// a comment (outside code), or put on an item by hand (its Tags). One list
// of tags and one table of what carries them (taggings: a column per kind
// of thing), kept in step whenever the text is saved. A tag's page lists
// what carries it; suggestions help reuse tags as they are typed. Both only
// show what the viewer may look at.

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

const (
	maxTagsPerText = 20
	maxManualTags  = 15
)

type tagRef struct {
	Name   string `json:"name"`  // the key: lower case
	Label  string `json:"label"` // as written
	Manual bool   `json:"manual,omitempty"`
}

var (
	hashtagPattern = regexp.MustCompile(`(?:^|[^\p{L}\p{N}_&/#])#([\p{L}\p{N}][\p{L}\p{N}_-]{1,39})`)
	codeFence      = regexp.MustCompile("(?s)```.*?(```|$)")
	inlineCode     = regexp.MustCompile("`[^`\n]*`")
	tagName        = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}_-]{1,39}$`)
)

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// extractTags: the #tags written in a text (not in code), once each.
func extractTags(text string) []tagRef {
	text = codeFence.ReplaceAllString(text, " ")
	text = inlineCode.ReplaceAllString(text, " ")
	seen := map[string]bool{}
	var out []tagRef
	for _, m := range hashtagPattern.FindAllStringSubmatch(text, -1) {
		label := strings.TrimRight(m[1], "-_")
		name := strings.ToLower(label)
		if len([]rune(name)) < 2 || !hasLetter(name) || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, tagRef{Name: name, Label: label})
		if len(out) == maxTagsPerText {
			break
		}
	}
	return out
}

// normTag: a tag typed by hand ("#SMPS", "smps"), or false if it is not one.
func normTag(s string) (tagRef, bool) {
	label := strings.TrimRight(strings.TrimPrefix(strings.TrimSpace(s), "#"), "-_")
	if !tagName.MatchString(label) || !hasLetter(label) {
		return tagRef{}, false
	}
	return tagRef{Name: strings.ToLower(label), Label: label}, true
}

// syncTags makes the tags of a piece of content (an item, an entry, a
// comment: its content_id) from one source exactly these.
func syncTags(ctx context.Context, q *store.Queries, contentID int64, source string, tags []tagRef) error {
	names := make([]string, 0, len(tags))
	labels := make([]string, 0, len(tags))
	for _, tg := range tags {
		names = append(names, tg.Name)
		labels = append(labels, tg.Label)
	}
	if err := q.DropTaggingsExcept(ctx, store.DropTaggingsExceptParams{
		ContentID: contentID, Source: source, Names: names,
	}); err != nil {
		return err
	}
	if len(names) == 0 {
		return nil
	}
	if err := q.UpsertTags(ctx, store.UpsertTagsParams{Names: names, Labels: labels}); err != nil {
		return err
	}
	return q.AddTaggings(ctx, store.AddTaggingsParams{
		ContentID: contentID, Source: source, Names: names,
	})
}

// ---- reading -----------------------------------------------------------------------

type taggedItem struct {
	Kind    string            `json:"kind"` // item, entry, comment
	At      time.Time         `json:"at"`
	Item    *modelItem        `json:"item,omitempty"`
	Entry   *workshopLogEntry `json:"entry,omitempty"`
	Comment *taggedComment    `json:"comment,omitempty"`
	Post    *taggedPost       `json:"post,omitempty"`
}

type taggedPost struct {
	feedPost
	Author   commentAuthor `json:"author"`
	Workshop *feedWorkshop `json:"workshop,omitempty"`
}

type taggedComment struct {
	ID     int64          `json:"id"`
	Body   string         `json:"body"`
	Author *commentAuthor `json:"author,omitempty"`
	URL    string         `json:"url"`
	Item   modelItemRef   `json:"item"`
}

// GET /v1/tags/:name?kind=item|entry|comment&before=<time>
func (s *Server) getTag(c *gin.Context) {
	tg, ok := normTag(c.Param("name"))
	if !ok {
		apiError(c, http.StatusNotFound, "not_found", "No such tag.")
		return
	}
	ctx := c.Request.Context()
	tag, err := s.q.GetTag(ctx, tg.Name)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Nothing is tagged #"+tg.Label+" yet.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	kind := c.Query("kind")
	if kind != "" && kind != "item" && kind != "entry" && kind != "comment" && kind != "post" {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown kind.")
		return
	}
	before := time.Now().Add(time.Hour)
	if raw := c.Query("before"); raw != "" {
		if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
			before = t
		}
	}
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	viewer, _ := authn.FromContext(c)
	counts, err := s.q.CountTagged(ctx, store.CountTaggedParams{TagID: tag.ID, Viewer: viewer.UserID, Field: field})
	if err != nil {
		internalError(c, err)
		return
	}
	if field == "" && counts.Items+counts.Entries+counts.Comments+counts.Posts == 0 {
		apiError(c, http.StatusNotFound, "not_found", "Nothing is tagged #"+tag.Label+" yet.")
		return
	}
	const page = 24
	rows, err := s.q.ListTagged(ctx, store.ListTaggedParams{TagID: tag.ID, Viewer: viewer.UserID, Field: field, Kind: kind, Before: before, MaxRows: page + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > page
	if more {
		rows = rows[:page]
	}
	// by content id: what each listed row is
	var assetIDs, entryIDs, commentIDs, postIDs []int64
	for _, r := range rows {
		switch r.Kind {
		case "item":
			assetIDs = append(assetIDs, r.ContentID)
		case "entry":
			entryIDs = append(entryIDs, r.ContentID)
		case "post":
			postIDs = append(postIDs, r.ContentID)
		default:
			commentIDs = append(commentIDs, r.ContentID)
		}
	}
	items := map[int64]*modelItem{}
	if len(assetIDs) > 0 {
		as, err := s.q.ListAssetsByContent(ctx, assetIDs)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, a := range as {
			mi := &modelItem{ID: a.ID, Kind: a.Kind, Field: a.Field, VehicleType: a.VehicleType, Name: a.Name, Status: a.Status, Outcome: a.Outcome, Workshop: feedWorkshop{Slug: a.WorkshopSlug, Name: a.WorkshopName}}
			if a.CoverThumbKey != "" {
				u := s.store.URL(a.CoverThumbKey)
				mi.CoverThumbURL = &u
			}
			items[a.ContentID] = mi
		}
	}
	entries := map[int64]*workshopLogEntry{}
	if len(entryIDs) > 0 {
		es, err := s.q.ListEntriesByContent(ctx, entryIDs)
		if err != nil {
			internalError(c, err)
			return
		}
		resp := make([]logEntryResponse, 0, len(es))
		ids := make([]int64, 0, len(es))
		for _, r := range es {
			e := logEntryResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, By: byLabel(r.ByName, r.ByHandle)}
			if r.Status.Valid {
				e.Status = &r.Status.String
			}
			resp = append(resp, e)
			ids = append(ids, r.ID)
		}
		if err := s.decorateLog(c, resp, ids, false); err != nil {
			internalError(c, err)
			return
		}
		for i, r := range es {
			we := &workshopLogEntry{logEntryResponse: resp[i], AssetID: r.AssetID, AssetKind: r.AssetKind, AssetField: r.AssetField, VehicleType: r.VehicleType, AssetName: r.AssetName, AssetStatus: r.AssetStatus, WorkshopSlug: r.WorkshopSlug}
			if r.CoverThumbKey != "" {
				u := s.store.URL(r.CoverThumbKey)
				we.CoverThumbURL = &u
			}
			entries[r.ContentID] = we
		}
	}
	comments := map[int64]*taggedComment{}
	if len(commentIDs) > 0 {
		cs, err := s.q.ListCommentsByContent(ctx, commentIDs)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range cs {
			base := "/w/" + r.WorkshopSlug + "/" + itemSection(r.AssetKind) + "/" + itoa64(r.AssetID)
			url := base + "?tab=discussion#comment-" + itoa64(r.ID)
			if r.EntryID != 0 {
				url = base + "/log/" + itoa64(r.EntryID) + "#comment-" + itoa64(r.ID)
			}
			if r.PostID != 0 {
				url = "/p/" + itoa64(r.PostID) + "#comment-" + itoa64(r.ID)
			}
			tc := &taggedComment{ID: r.ID, Body: excerpt(r.Body, 400), URL: url, Item: modelItemRef{ID: r.AssetID, Kind: r.AssetKind, VehicleType: r.VehicleType, Name: r.AssetName, Workshop: feedWorkshop{Slug: r.WorkshopSlug}}}
			if r.AuthorHandle != "" {
				tc.Author = &commentAuthor{Handle: r.AuthorHandle, Name: r.AuthorName}
			}
			comments[r.ContentID] = tc
		}
	}
	posts := map[int64]*taggedPost{}
	if len(postIDs) > 0 {
		ps, err := s.q.ListPostsByContent(ctx, store.ListPostsByContentParams{Ids: postIDs, Viewer: viewer.UserID})
		if err != nil {
			internalError(c, err)
			return
		}
		pics, err := s.postPhotos(c, postIDs)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, p := range ps {
			tp := &taggedPost{feedPost: feedPost{ID: p.ID, Caption: excerpt(p.Caption, 400), Photos: pics[p.ContentID], Likes: p.Likes, Liked: p.Liked, Comments: p.Comments},
				Author: commentAuthor{Handle: p.AuthorHandle, Name: p.AuthorName}}
			if p.WorkshopSlug != "" {
				tp.Workshop = &feedWorkshop{Slug: p.WorkshopSlug, Name: p.WorkshopName}
			}
			posts[p.ContentID] = tp
		}
	}
	out := make([]taggedItem, 0, len(rows))
	for _, r := range rows {
		it := taggedItem{Kind: r.Kind, At: r.At}
		switch r.Kind {
		case "item":
			it.Item = items[r.ContentID]
		case "entry":
			it.Entry = entries[r.ContentID]
		case "post":
			it.Post = posts[r.ContentID]
		default:
			it.Comment = comments[r.ContentID]
		}
		if it.Item == nil && it.Entry == nil && it.Comment == nil && it.Post == nil {
			continue
		}
		out = append(out, it)
	}
	res := gin.H{"tag": tagRef{Name: tag.Name, Label: tag.Label}, "counts": counts, "items": out, "has_more": more}
	if more {
		res["before"] = rows[len(rows)-1].At
	}
	s.peopleJSON(c, http.StatusOK, res)
}

// GET /v1/tags?q=<prefix>: suggestions while typing #… (the most used
// first); without q, the tags used most in the last 30 days.
func (s *Server) listTags(c *gin.Context) {
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	viewer, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	type use struct {
		Name  string `json:"name"`
		Label string `json:"label"`
		Uses  int32  `json:"uses"`
	}
	out := []use{}
	if q := strings.TrimPrefix(strings.TrimSpace(c.Query("q")), "#"); q != "" {
		prefix := strings.ToLower(q)
		if !regexp.MustCompile(`^[\p{L}\p{N}_-]{1,40}$`).MatchString(prefix) {
			s.peopleJSON(c, http.StatusOK, gin.H{"tags": out})
			return
		}
		rows, err := s.q.SuggestTags(ctx, store.SuggestTagsParams{Prefix: prefix, Viewer: viewer.UserID, Field: field})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			out = append(out, use{Name: r.Name, Label: r.Label, Uses: r.Uses})
		}
		s.peopleJSON(c, http.StatusOK, gin.H{"tags": out})
		return
	}
	rows, err := s.q.TrendingTags(ctx, store.TrendingTagsParams{Since: time.Now().Add(-30 * 24 * time.Hour), Viewer: viewer.UserID, Field: field, MaxRows: 30})
	if err != nil {
		internalError(c, err)
		return
	}
	for _, r := range rows {
		out = append(out, use{Name: r.Name, Label: r.Label, Uses: r.Uses})
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"tags": out})
}
