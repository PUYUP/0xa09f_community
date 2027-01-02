package httpapi

// The Feed: one timeline, the way social networks show it. A workshop's
// (GET /v1/workshops/:slug/feed) and everyone's (GET /v1/feed: the public
// workshops, "a09f members" ones when signed in, and one's own).
//
// Read from activities (filled by triggers, see migration 00027): one index
// scan per page however large the workshops grow. A deleted entry, comment
// or item takes its row with it; hidden or removed comments are left out
// when read, and a workshop made private leaves everyone's feed at once.
// Comments in a row on the same conversation are shown once ("Budi and 2
// others commented"), with the newest.

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
)

const feedPageSize = 20

type feedWorkshop struct {
	Slug    string  `json:"slug"`
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url"`
	// Only on a post's own page: whether search engines may list it.
	Visibility string `json:"visibility,omitempty"`
}

type feedAsset struct {
	ID            int64   `json:"id"`
	Kind          string  `json:"kind"`
	Field         string  `json:"field,omitempty"`
	VehicleType   string  `json:"vehicle_type,omitempty"`
	Name          string  `json:"name"`
	Status        string  `json:"status,omitempty"`
	Outcome       string  `json:"outcome,omitempty"` // repairs that are done
	CoverThumbURL *string `json:"cover_thumb_url"`
}

type feedComment struct {
	ID       int64      `json:"id"`
	EntryID  int64      `json:"entry_id,omitempty"` // 0: the item's discussion
	IsReply  bool       `json:"is_reply,omitempty"`
	Body     string     `json:"body"`
	Photos   []logPhoto `json:"photos,omitempty"`
	Count    int        `json:"count"`            // comments in this group (>= 1)
	Others   []string   `json:"others,omitempty"` // the other people who commented, newest first (up to 3)
	MoreThan int        `json:"more_people,omitempty"`
}

type feedItem struct {
	// entry: a logbook entry (first: the item was started with it);
	// comment: one or more comments on one conversation; item: an item
	// added without a logbook entry; help: a repair or project asking for
	// help; solved: its help request solved (maybe by a comment); post:
	// photos shared (Asset is empty; Workshop too when on a profile).
	Type     string            `json:"type"`
	Key      string            `json:"key"`
	At       time.Time         `json:"at"`
	Actor    *commentAuthor    `json:"actor,omitempty"`
	First    bool              `json:"first,omitempty"`
	Asset    feedAsset         `json:"asset"`
	Workshop feedWorkshop      `json:"workshop"`
	Entry    *workshopLogEntry `json:"entry,omitempty"`
	Comment  *feedComment      `json:"comment,omitempty"`
	Help     *helpWanted       `json:"help,omitempty"`
	Helped   *helpAnswer       `json:"helped,omitempty"` // solved: the comment that helped
	Post     *feedPost         `json:"post,omitempty"`
}

type feedPost struct {
	ID       int64      `json:"id"`
	Caption  string     `json:"caption"`
	Photos   []logPhoto `json:"photos"`
	Likes    int32      `json:"likes"`
	Liked    bool       `json:"liked"`
	Comments int32      `json:"comments"`
}

type feedResponse struct {
	Items   []feedItem `json:"items"`
	HasMore bool       `json:"has_more"`
	// The next page: ?before= this (the last activity read).
	Before string `json:"before,omitempty"`
}

// GET /v1/workshops/:slug/feed?show=entry|comment&before=<time>
func (s *Server) listWorkshopFeed(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	s.feed(c, wc.w.ID, wc.role.Valid())
}

// GET /v1/feed?show=&before=&following=1: what happens across a09f, or only
// with what one follows (follows.go).
func (s *Server) listGlobalFeed(c *gin.Context) {
	s.feed(c, 0, false)
}

func (s *Server) feed(c *gin.Context, workshopID int64, member bool) {
	show := c.Query("show")
	if show != "" && show != "entry" && show != "comment" && show != "post" {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown filter.")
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
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	viewer, _ := authn.FromContext(c)
	following := workshopID == 0 && c.Query("following") == "1"
	ctx := c.Request.Context()
	rows, err := s.q.ListFeed(ctx, store.ListFeedParams{
		WorkshopID: workshopID, Viewer: viewer.UserID, Kind: show, Field: field, Following: following, Before: before, MaxRows: feedPageSize + 1,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	out := feedResponse{Items: []feedItem{}}
	if len(rows) > feedPageSize {
		rows, out.HasMore = rows[:feedPageSize], true
	}
	if out.HasMore {
		out.Before = strconv.FormatInt(rows[len(rows)-1].ActivityID, 10)
	}

	// Logbook entries in full (photos, parts, likes, comments), as on the Logbook.
	var entries []logEntryResponse
	var entryIDs, commentIDs, postContents []int64
	for _, r := range rows {
		switch r.Type {
		case "entry":
			e := logEntryResponse{ID: r.EntryID, Body: r.Body, CreatedAt: r.CreatedAt, UpdatedAt: r.CreatedAt, By: byLabel(r.ActorName, r.ActorHandle)}
			if r.Status != "" {
				st := r.Status
				e.Status = &st
			}
			entries = append(entries, e)
			entryIDs = append(entryIDs, r.EntryID)
		case "comment":
			commentIDs = append(commentIDs, r.CommentID)
		case "post":
			postContents = append(postContents, r.PostContentID)
		}
	}
	posts := map[int64]*feedPost{}
	if len(postContents) > 0 {
		ps, err := s.q.ListPostsByContent(ctx, store.ListPostsByContentParams{Ids: postContents, Viewer: viewer.UserID})
		if err != nil {
			internalError(c, err)
			return
		}
		pics, err := s.postPhotos(c, postContents)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, p := range ps {
			posts[p.ContentID] = &feedPost{ID: p.ID, Caption: p.Caption, Photos: pics[p.ContentID], Likes: p.Likes, Liked: p.Liked, Comments: p.Comments}
		}
	}
	if err := s.decorateLog(c, entries, entryIDs, member); err != nil {
		internalError(c, err)
		return
	}
	entryAt := make(map[int64]int, len(entries))
	for i, e := range entries {
		entryAt[e.ID] = i
	}
	photos := map[int64][]logPhoto{}
	if len(commentIDs) > 0 {
		ps, err := s.q.ListCommentPhotosByIDs(ctx, commentIDs)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, p := range ps {
			photos[p.CommentID] = append(photos[p.CommentID], logPhoto{ID: p.ID, URL: s.store.URL(p.Key), ThumbURL: s.store.URL(p.ThumbKey), Width: p.Width, Height: p.Height})
		}
	}

	for _, r := range rows {
		var actor *commentAuthor
		if r.ActorHandle != "" {
			actor = &commentAuthor{Handle: r.ActorHandle, Name: r.ActorName}
		}
		// The next comment on the conversation just shown: one more in that group.
		if r.Type == "comment" && len(out.Items) > 0 {
			prev := &out.Items[len(out.Items)-1]
			if prev.Type == "comment" && prev.Asset.ID == r.AssetID && prev.Comment.EntryID == r.EntryID {
				prev.Comment.Count++
				name := byLabel(r.ActorName, r.ActorHandle)
				if name == "" {
					name = "Someone"
				}
				if name != byLabel(prev.Actor.Name, prev.Actor.Handle) && !contains(prev.Comment.Others, name) {
					if len(prev.Comment.Others) < 3 {
						prev.Comment.Others = append(prev.Comment.Others, name)
					} else {
						prev.Comment.MoreThan++
					}
				}
				continue
			}
		}
		it := feedItem{
			Type: r.Type, At: r.CreatedAt, Actor: actor, First: r.First,
			Asset:    feedAsset{ID: r.AssetID, Kind: r.AssetKind, Field: r.AssetField, VehicleType: r.VehicleType, Name: r.AssetName, Status: r.AssetStatus, Outcome: r.AssetOutcome},
			Workshop: feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName},
		}
		if it.Actor == nil {
			it.Actor = &commentAuthor{}
		}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			it.Asset.CoverThumbURL = &u
		}
		if r.WorkshopLogoKey != "" {
			u := s.store.URL(r.WorkshopLogoKey)
			it.Workshop.LogoURL = &u
		}
		switch r.Type {
		case "entry":
			it.Key = "entry-" + strconv.FormatInt(r.EntryID, 10)
			we := workshopLogEntry{logEntryResponse: entries[entryAt[r.EntryID]], AssetID: r.AssetID, AssetKind: r.AssetKind, AssetField: r.AssetField, VehicleType: r.VehicleType, AssetName: r.AssetName, AssetStatus: r.AssetStatus, CoverThumbURL: it.Asset.CoverThumbURL}
			it.Entry = &we
		case "comment":
			it.Key = "comment-" + strconv.FormatInt(r.CommentID, 10)
			it.Comment = &feedComment{ID: r.CommentID, EntryID: r.EntryID, IsReply: r.ParentID != 0, Body: r.Body, Photos: photos[r.CommentID], Count: 1}
		case "help", "solved":
			it.Key = r.Type + "-" + strconv.FormatInt(r.ActivityID, 10)
			it.Help = &helpWanted{Note: r.Body, CommentID: r.HelpCommentID}
			if r.Type == "solved" {
				it.Helped = helpAnswerOf(r.WorkshopSlug, r.AssetKind, r.AssetID, r.HelpedCommentID, r.HelpedEntryID, r.HelpedBody, r.HelperHandle, r.HelperName)
			}
		case "post":
			it.Key = "post-" + strconv.FormatInt(r.PostID, 10)
			it.Post = posts[r.PostContentID]
			if it.Post == nil {
				continue
			}
		default:
			it.Key = "item-" + strconv.FormatInt(r.AssetID, 10)
		}
		out.Items = append(out.Items, it)
	}
	s.peopleJSON(c, http.StatusOK, out)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
