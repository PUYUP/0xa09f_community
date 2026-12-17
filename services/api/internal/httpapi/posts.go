package httpapi

// Posts: photos (1 to 10) with a caption, shared on one's profile (seen by
// everyone) or in a workshop one adds content to (seen as the workshop is).
// A post is content: likes, #tags, reports, the Feed and comments work as
// they do for repairs and entries. Its comments reuse the comment handlers:
// loadPost gives them an assetCtx whose post is set (no item).

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"a09f/api/internal/authn"
	"a09f/api/internal/imaging"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	maxPostPhotos  = 100
	maxPostCaption = 2200
	maxPostsPerDay = 30
	postPageSize   = 24
)

type postResponse struct {
	ID        int64           `json:"id"`
	Caption   string          `json:"caption"`
	CreatedAt time.Time       `json:"created_at"`
	EditedAt  *time.Time      `json:"edited_at,omitempty"`
	Author    commentAuthor   `json:"author"`
	Workshop  *feedWorkshop   `json:"workshop,omitempty"` // nil: on the author's profile
	Photos    []logPhoto      `json:"photos"`
	Tags      []tagRef        `json:"tags,omitempty"`
	Likes     int32           `json:"likes"`
	Liked     bool            `json:"liked"`
	Comments  int32           `json:"comments"`
	CanEdit   bool            `json:"can_edit"`   // the author
	CanDelete bool            `json:"can_delete"` // the author, or the workshop's admins
	Thread    *threadResponse `json:"thread,omitempty"`
}

func tmpPostPhotoPrefix(userID int64) string { return fmt.Sprintf("tmp/post-photo/%d/", userID) }

// postParam reads :pid.
func postParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("pid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Post not found.")
		return 0, false
	}
	return id, true
}

// loadPost resolves :pid for the viewer (404 when they may not see it).
func (s *Server) loadPost(c *gin.Context) (assetCtx, store.GetPostRow, bool) {
	id, ok := postParam(c)
	if !ok {
		return assetCtx{}, store.GetPostRow{}, false
	}
	return s.loadPostID(c, id)
}

// loadPostID: a post, and the context the comment handlers work in.
func (s *Server) loadPostID(c *gin.Context, id int64) (assetCtx, store.GetPostRow, bool) {
	ctx := c.Request.Context()
	p, signedIn := authn.FromContext(c)
	row, err := s.q.GetPost(ctx, store.GetPostParams{ID: id, Viewer: p.UserID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Post not found.")
		return assetCtx{}, row, false
	}
	if err != nil {
		internalError(c, err)
		return assetCtx{}, row, false
	}
	post := store.Post{ID: row.ID, ContentID: row.ContentID, AuthorID: row.AuthorID, WorkshopID: row.WorkshopID, Caption: row.Caption, CreatedAt: row.CreatedAt, EditedAt: row.EditedAt}
	ac := assetCtx{
		a:    store.Asset{Kind: "post", Name: "a post", ContentID: row.ContentID, CreatedBy: pgtype.Int8{Int64: row.AuthorID, Valid: true}},
		user: p,
		post: &post,
	}
	mine := signedIn && row.AuthorID == p.UserID
	if row.WorkshopID.Valid {
		w, err := s.q.GetWorkshopByID(ctx, row.WorkshopID.Int64)
		if err != nil {
			internalError(c, err)
			return assetCtx{}, row, false
		}
		ac.w = &w
		if signedIn {
			r, err := s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
			if err != nil && !isNotFound(err) {
				internalError(c, err)
				return assetCtx{}, row, false
			}
			ac.role = workshop.Role(r)
		}
	}
	ac.canEdit = mine
	ac.canDelete = mine || ac.role.Can(workshop.EditSettings)
	return ac, row, true
}

// loadThread: the item (:id) or the post (:pid) a comment route is on.
func (s *Server) loadThread(c *gin.Context) (assetCtx, bool) {
	if c.Param("pid") != "" {
		ac, _, ok := s.loadPost(c)
		return ac, ok
	}
	return s.loadAsset(c)
}

// postPhotos: the photos of these posts (by content id), ready to show.
func (s *Server) postPhotos(c *gin.Context, contentIDs []int64) (map[int64][]logPhoto, error) {
	out := map[int64][]logPhoto{}
	if len(contentIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.ListContentPhotos(c.Request.Context(), contentIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ContentID] = append(out[r.ContentID], logPhoto{ID: r.ID, URL: s.store.URL(r.Key), ThumbURL: s.store.URL(r.ThumbKey), Width: r.Width, Height: r.Height, Caption: r.Caption})
	}
	return out, nil
}

func (s *Server) toPostResponse(c *gin.Context, ac assetCtx, row store.GetPostRow) (postResponse, error) {
	out := postResponse{
		ID: row.ID, Caption: row.Caption, CreatedAt: row.CreatedAt,
		Author: commentAuthor{Handle: row.AuthorHandle, Name: row.AuthorName},
		Likes:  row.Likes, Liked: row.Liked, Comments: row.Comments,
		CanEdit: ac.canEdit, CanDelete: ac.canDelete, Photos: []logPhoto{},
	}
	if row.EditedAt.Valid {
		t := row.EditedAt.Time
		out.EditedAt = &t
	}
	if row.WorkshopSlug != "" {
		out.Workshop = &feedWorkshop{Slug: row.WorkshopSlug, Name: row.WorkshopName, Visibility: row.WorkshopVisibility}
	}
	photos, err := s.postPhotos(c, []int64{row.ContentID})
	if err != nil {
		return out, err
	}
	if p := photos[row.ContentID]; p != nil {
		out.Photos = p
	}
	tags, err := s.q.ListContentTags(c.Request.Context(), row.ContentID)
	if err != nil {
		return out, err
	}
	for _, t := range tags {
		out.Tags = append(out.Tags, tagRef{Name: t.Name, Label: t.Label})
	}
	return out, nil
}

// GET /v1/posts/:pid: a post with its photos and its comments.
func (s *Server) getPost(c *gin.Context) {
	ac, row, ok := s.loadPost(c)
	if !ok {
		return
	}
	out, err := s.toPostResponse(c, ac, row)
	if err != nil {
		internalError(c, err)
		return
	}
	th, err := s.thread(c.Request.Context(), ac, store.AssetLogEntry{}, 0, c.Query("sort") == "new")
	if err != nil {
		internalError(c, err)
		return
	}
	out.Thread = &th
	s.peopleJSON(c, http.StatusOK, out)
}

// POST /v1/posts/photos/upload {content_type, size} -> a presigned PUT.
func (s *Server) presignPostPhoto(c *gin.Context) {
	p, _ := authn.FromContext(c)
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if !logoTypes[in.ContentType] {
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a PNG, JPEG or WebP photo.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxPhotoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A photo can be at most 15 MB.")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpPostPhotoPrefix(p.UserID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// errPhotoGone: a photo to put on a post is not one's own unused upload.
var errPhotoGone = errors.New("photo not available")

// POST /v1/posts/photos {key}: process one uploaded photo now (resized,
// metadata removed), kept until a post takes it (or cleaned up after a
// day). Many photos then make a post at once, however many there are.
func (s *Server) processPostPhoto(c *gin.Context) {
	me, _ := authn.FromContext(c)
	var in struct {
		Key string `json:"key"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Key == "" {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	stored, ok := s.storePhotos(c, tmpPostPhotoPrefix(me.UserID), fmt.Sprintf("posts/%d/", me.UserID), []string{in.Key})
	if !ok {
		return
	}
	p := stored[0]
	id, err := s.q.AddLoosePhoto(c.Request.Context(), store.AddLoosePhotoParams{
		Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height, CreatedBy: pgtype.Int8{Int64: me.UserID, Valid: true},
	})
	if err != nil {
		s.deleteQuietly(p.key)
		s.deleteQuietly(p.thumb)
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusCreated, logPhoto{ID: id, URL: s.store.URL(p.key), ThumbURL: s.store.URL(p.thumb), Width: p.width, Height: p.height})
}

func cleanPostCaption(raw string) (string, string) {
	caption := strings.TrimSpace(plainSpaces(strings.ReplaceAll(raw, "\r\n", "\n")))
	if len([]rune(caption)) > maxPostCaption {
		return "", fmt.Sprintf("A caption can be at most %d characters.", maxPostCaption)
	}
	return caption, ""
}

// POST /v1/posts {caption, workshop, photo_keys, photo_captions}: share
// photos on one's profile (workshop "") or in a workshop one adds to.
func (s *Server) createPost(c *gin.Context) {
	me, _ := authn.FromContext(c)
	var in struct {
		Caption  string `json:"caption"`
		Workshop string `json:"workshop"`
		// Photos processed as they were uploaded (POST /v1/posts/photos),
		// in order; or uploads to process now (photo_keys).
		PhotoIDs      []int64  `json:"photo_ids"`
		PhotoKeys     []string `json:"photo_keys"`
		PhotoCaptions []string `json:"photo_captions"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	caption, msg := cleanPostCaption(in.Caption)
	switch {
	case msg != "":
	case len(in.PhotoKeys) == 0 && len(in.PhotoIDs) == 0:
		msg = "Add at least one photo."
	case len(in.PhotoKeys) > 0 && len(in.PhotoIDs) > 0:
		msg = "Send the photos one way: ids or keys."
	case len(in.PhotoKeys) > maxPostPhotos || len(in.PhotoIDs) > maxPostPhotos:
		msg = fmt.Sprintf("A post can have at most %d photos.", maxPostPhotos)
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	captions, msg := photoCaptions(in.PhotoCaptions, len(in.PhotoKeys)+len(in.PhotoIDs))
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	var workshopID pgtype.Int8
	if slug := strings.TrimSpace(in.Workshop); slug != "" {
		w, err := s.q.GetWorkshopBySlug(ctx, slug)
		if isNotFound(err) {
			apiError(c, http.StatusNotFound, "not_found", "Workshop not found.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		r, err := s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: me.UserID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return
		}
		if !workshop.Role(r).Can(workshop.EditContent) {
			apiError(c, http.StatusForbidden, "forbidden", "You can post in workshops where you add content (member and up).")
			return
		}
		workshopID = pgtype.Int8{Int64: w.ID, Valid: true}
	}
	if n, err := s.q.CountRecentPosts(ctx, me.UserID); err != nil {
		internalError(c, err)
		return
	} else if n >= maxPostsPerDay {
		apiError(c, http.StatusTooManyRequests, "too_many", "That is a lot of posts for one day. Please come back tomorrow.")
		return
	}
	var stored []storedPhoto
	if len(in.PhotoKeys) > 0 {
		var ok bool
		if stored, ok = s.storePhotos(c, tmpPostPhotoPrefix(me.UserID), fmt.Sprintf("posts/%d/", me.UserID), in.PhotoKeys); !ok {
			return
		}
	}
	var post store.Post
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		var err error
		if post, err = q.CreatePost(ctx, store.CreatePostParams{AuthorID: me.UserID, WorkshopID: workshopID, Caption: caption}); err != nil {
			return err
		}
		for i, p := range stored {
			if err := q.AddPostPhoto(ctx, store.AddPostPhotoParams{
				ContentID: post.ContentID, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height,
				Caption: captions[i], Position: int32(i), CreatedBy: pgtype.Int8{Int64: me.UserID, Valid: true},
			}); err != nil {
				return err
			}
		}
		for i, id := range in.PhotoIDs {
			n, err := q.AttachPostPhoto(ctx, store.AttachPostPhotoParams{
				ID: id, ContentID: post.ContentID, Caption: captions[i], Position: int32(i), UserID: pgtype.Int8{Int64: me.UserID, Valid: true},
			})
			if err != nil {
				return err
			}
			if n != 1 {
				return errPhotoGone
			}
		}
		return syncTags(ctx, q, post.ContentID, "text", extractTags(caption))
	})
	if err != nil {
		for _, p := range stored {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		if errors.Is(err, errPhotoGone) {
			apiError(c, http.StatusBadRequest, "photo_gone", "A photo is no longer there. Add it again.")
			return
		}
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusCreated, gin.H{"id": post.ID})
}

// postPhotoEdit is one photo of a post as it should be after an edit: one
// it has (id), or a new upload (key); in the order they come.
type postPhotoEdit struct {
	ID      int64  `json:"id"`
	Key     string `json:"key"`
	Caption string `json:"caption"`
}

// PATCH /v1/posts/:pid {caption, photos?}: its author. With photos, the
// post's photos become exactly these, in this order (the first is the
// cover): kept ones by id (their caption may change), new uploads by key;
// the ones left out are removed (with their files).
func (s *Server) editPost(c *gin.Context) {
	ac, row, ok := s.loadPost(c)
	if !ok {
		return
	}
	if !ac.canEdit {
		apiError(c, http.StatusForbidden, "forbidden", "Only its author can change a post.")
		return
	}
	var in struct {
		Caption string           `json:"caption"`
		Photos  *[]postPhotoEdit `json:"photos"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	caption, msg := cleanPostCaption(in.Caption)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	var photos []postPhotoEdit
	var removed []store.ListPostPhotoRowsRow
	var stored []storedPhoto
	has := map[int64]bool{} // the post's photos now
	if in.Photos != nil {
		photos = *in.Photos
		switch {
		case len(photos) == 0:
			msg = "A post needs at least one photo."
		case len(photos) > maxPostPhotos:
			msg = fmt.Sprintf("A post can have at most %d photos.", maxPostPhotos)
		}
		if msg != "" {
			apiError(c, http.StatusBadRequest, "invalid", msg)
			return
		}
		current, err := s.q.ListPostPhotoRows(ctx, row.ContentID)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, p := range current {
			has[p.ID] = true
		}
		kept := map[int64]bool{}
		var keys []string
		for i := range photos {
			p := &photos[i]
			if (p.ID == 0) == (p.Key == "") || kept[p.ID] {
				apiError(c, http.StatusBadRequest, "invalid", "Those are not this post's photos. Reload the page and try again.")
				return
			}
			clean, msg := cleanCaption(p.Caption)
			if msg != "" {
				apiError(c, http.StatusBadRequest, "invalid", msg)
				return
			}
			p.Caption = clean
			switch {
			case p.ID != 0 && has[p.ID]:
				kept[p.ID] = true
			case p.ID != 0: // a photo uploaded for this edit (attached on save)
				kept[p.ID] = true
			default:
				keys = append(keys, p.Key)
			}
		}
		for _, p := range current {
			if !kept[p.ID] {
				removed = append(removed, p)
			}
		}
		if len(keys) > 0 {
			if stored, ok = s.storePhotos(c, tmpPostPhotoPrefix(ac.user.UserID), fmt.Sprintf("posts/%d/", row.AuthorID), keys); !ok {
				return
			}
		}
	}
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.UpdatePostCaption(ctx, store.UpdatePostCaptionParams{ID: row.ID, Caption: caption}); err != nil {
			return err
		}
		if in.Photos != nil {
			for _, p := range removed {
				if err := q.DeletePostPhoto(ctx, store.DeletePostPhotoParams{ID: p.ID, ContentID: row.ContentID}); err != nil {
					return err
				}
			}
			next := 0
			for i, p := range photos {
				if p.ID != 0 && has[p.ID] {
					if err := q.UpdatePostPhoto(ctx, store.UpdatePostPhotoParams{ID: p.ID, ContentID: row.ContentID, Caption: p.Caption, Position: int32(i)}); err != nil {
						return err
					}
					continue
				}
				if p.ID != 0 {
					n, err := q.AttachPostPhoto(ctx, store.AttachPostPhotoParams{
						ID: p.ID, ContentID: row.ContentID, Caption: p.Caption, Position: int32(i), UserID: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
					})
					if err != nil {
						return err
					}
					if n != 1 {
						return errPhotoGone
					}
					continue
				}
				sp := stored[next]
				next++
				if err := q.AddPostPhoto(ctx, store.AddPostPhotoParams{
					ContentID: row.ContentID, Key: sp.key, ThumbKey: sp.thumb, Width: sp.width, Height: sp.height,
					Caption: p.Caption, Position: int32(i), CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
				}); err != nil {
					return err
				}
			}
		}
		return syncTags(ctx, q, row.ContentID, "text", extractTags(caption))
	})
	if err != nil {
		for _, p := range stored {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		if errors.Is(err, errPhotoGone) {
			apiError(c, http.StatusBadRequest, "invalid", "Those are not this post's photos. Reload the page and try again.")
			return
		}
		internalError(c, err)
		return
	}
	for _, p := range removed {
		s.deleteQuietly(p.Key)
		if p.ThumbKey != "" {
			s.deleteQuietly(p.ThumbKey)
		}
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/posts/:pid: its author, or the workshop's admins.
func (s *Server) deletePost(c *gin.Context) {
	ac, row, ok := s.loadPost(c)
	if !ok {
		return
	}
	if !ac.canDelete {
		apiError(c, http.StatusForbidden, "forbidden", "You cannot delete this post.")
		return
	}
	ctx := c.Request.Context()
	keys, err := s.q.ListPostFileKeys(ctx, row.ContentID)
	if err != nil {
		internalError(c, err)
		return
	}
	if err := s.q.DeletePost(ctx, row.ID); err != nil {
		internalError(c, err)
		return
	}
	for _, k := range keys {
		s.deleteQuietly(k.Key)
		if k.ThumbKey != "" {
			s.deleteQuietly(k.ThumbKey)
		}
	}
	c.Status(http.StatusNoContent)
}

// POST|DELETE /v1/posts/:pid/like
func (s *Server) likePost(c *gin.Context) {
	ac, row, ok := s.loadPost(c)
	if !ok {
		return
	}
	if ac.user.UserID == 0 {
		apiError(c, http.StatusUnauthorized, "unauthorized", "Sign in to like posts.")
		return
	}
	ctx, me := c.Request.Context(), ac.user.UserID
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if c.Request.Method == http.MethodDelete {
			if err := q.UnlikeContent(ctx, store.UnlikeContentParams{ContentID: row.ContentID, UserID: me}); err != nil {
				return err
			}
			return s.notify.Unlike(ctx, tx, notify.LikeOnPost, row.ID, me)
		}
		if err := q.LikeContent(ctx, store.LikeContentParams{ContentID: row.ContentID, UserID: me}); err != nil {
			return err
		}
		data := map[string]string{"post_id": strconv.FormatInt(row.ID, 10)}
		return s.notify.Like(ctx, tx, notify.Input{Recipient: row.AuthorID, Kind: notify.LikeOnPost, Actor: me, ItemID: row.ID, Data: data})
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /v1/posts/:pid/report {reason}: to the a09f team.
func (s *Server) reportPost(c *gin.Context) {
	ac, row, ok := s.loadPost(c)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&in)
	reason := strings.TrimSpace(in.Reason)
	if len([]rune(reason)) > 500 {
		reason = string([]rune(reason)[:500])
	}
	if err := s.q.AddContentReport(c.Request.Context(), store.AddContentReportParams{
		ContentID: row.ContentID, ReporterID: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Reason: reason,
	}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type postTile struct {
	ID            int64         `json:"id"`
	Caption       string        `json:"caption"`
	CreatedAt     time.Time     `json:"created_at"`
	CoverThumbURL string        `json:"cover_thumb_url"`
	Photos        int32         `json:"photos"`
	Likes         int32         `json:"likes"`
	Comments      int32         `json:"comments"`
	Workshop      *feedWorkshop `json:"workshop,omitempty"`
}

// GET /v1/profiles/:handle/posts?before=<post id>: their posts, newest first.
func (s *Server) listProfilePosts(c *gin.Context) {
	ctx := c.Request.Context()
	handle := strings.ToLower(strings.TrimPrefix(c.Param("handle"), "@"))
	prof, err := s.q.GetProfileByHandle(ctx, handle)
	if errors.Is(err, pgx.ErrNoRows) {
		apiError(c, http.StatusNotFound, "not_found", "There is no one with that handle.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	viewer, _ := authn.FromContext(c)
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListProfilePosts(ctx, store.ListProfilePostsParams{AuthorID: prof.UserID, Viewer: viewer.UserID, Before: before, MaxRows: postPageSize + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > postPageSize
	if more {
		rows = rows[:postPageSize]
	}
	out := make([]postTile, 0, len(rows))
	for _, r := range rows {
		t := postTile{ID: r.ID, Caption: excerpt(r.Caption, 200), CreatedAt: r.CreatedAt, Photos: r.Photos, Likes: r.Likes, Comments: r.Comments}
		if r.CoverThumbKey != "" {
			t.CoverThumbURL = s.store.URL(r.CoverThumbKey)
		}
		if r.WorkshopSlug != "" {
			t.Workshop = &feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName}
		}
		out = append(out, t)
	}
	res := gin.H{"posts": out, "has_more": more}
	if more {
		res["before"] = rows[len(rows)-1].ID
	}
	if before == 0 { // the first page says how many there are
		total, err := s.q.CountProfilePosts(ctx, store.CountProfilePostsParams{AuthorID: prof.UserID, Viewer: viewer.UserID})
		if err != nil {
			internalError(c, err)
			return
		}
		res["total"] = total
	}
	s.peopleJSON(c, http.StatusOK, res)
}

// GET /v1/me/post-targets: where one may post (besides one's profile).
func (s *Server) listPostTargets(c *gin.Context) {
	me, _ := authn.FromContext(c)
	rows, err := s.q.ListPostWorkshops(c.Request.Context(), me.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	type target struct {
		Slug       string `json:"slug"`
		Name       string `json:"name"`
		Visibility string `json:"visibility"`
	}
	out := make([]target, 0, len(rows))
	for _, r := range rows {
		out = append(out, target{Slug: r.Slug, Name: r.Name, Visibility: r.Visibility})
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"workshops": out})
}
