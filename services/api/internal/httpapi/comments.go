package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/imaging"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// Comments, shown the way Threads shows them: on a logbook entry, or in the
// discussion of a repair or project. Two levels: a comment and the replies
// under it (a reply to a reply goes under the same comment, naming the
// person with @). Whoever can see the item and is signed in may comment;
// in a private workshop that is its people. Authors edit and delete their
// own; workshop admins hide any and pin one per thread; the entry's (or the
// item's) author marks the ones that helped; anyone may report one to staff.

const (
	maxCommentsPerHour    = 30
	maxCommentsNewAccount = 5 // in its first day
)

type commentAuthor struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
	// "author" (wrote the entry, or added the item), else their workshop role.
	Badge string `json:"badge,omitempty"`
	// How many of their answers helped others (where the viewer may look).
	Helped int32 `json:"helped,omitempty"`
	// Their profile photo (small); absent: show their initial.
	AvatarURL *string `json:"avatar_url,omitempty"`
}

type commentResponse struct {
	ID        int64              `json:"id"`
	ParentID  *int64             `json:"parent_id,omitempty"`
	Author    *commentAuthor     `json:"author,omitempty"` // absent: deleted account or removed comment
	Body      string             `json:"body"`
	CreatedAt time.Time          `json:"created_at"`
	Edited    bool               `json:"edited,omitempty"`
	Likes     int32              `json:"likes"`
	Liked     bool               `json:"liked,omitempty"`
	Helped    bool               `json:"helped,omitempty"`
	Pinned    bool               `json:"pinned,omitempty"`
	Hidden    bool               `json:"hidden,omitempty"`  // by a workshop admin (only they see the text)
	Removed   bool               `json:"removed,omitempty"` // deleted by its author or hidden: no text
	CanEdit   bool               `json:"can_edit,omitempty"`
	CanHelp   bool               `json:"can_help,omitempty"`
	CanPin    bool               `json:"can_pin,omitempty"`
	CanHide   bool               `json:"can_hide,omitempty"`
	Photos    []logPhoto         `json:"photos,omitempty"`
	Help      *commentHelp       `json:"help,omitempty"` // the first comment of a help thread
	Replies   []*commentResponse `json:"replies,omitempty"`
}

// commentHelp marks a help thread: open, solved or withdrawn.
type commentHelp struct {
	RequestID int64  `json:"request_id"`
	State     string `json:"state"`               // open, solved, withdrawn
	CanClose  bool   `json:"can_close,omitempty"` // the item's people, while open
}

type threadResponse struct {
	Comments   []*commentResponse `json:"comments"`
	Total      int                `json:"total"` // visible comments and replies
	CanComment bool               `json:"can_comment"`
	Muted      bool               `json:"muted,omitempty"` // the viewer muted this conversation
	// Why not, for visitors: "sign_in" (a public workshop) or "" (not allowed).
	CommentHint string `json:"comment_hint,omitempty"`
}

// mayComment: signed in and able to see the item (loadAsset checked the
// latter), in a workshop that still exists.
func (ac assetCtx) mayComment() bool {
	return ac.user.UserID != 0 && (ac.w != nil || ac.post != nil)
}

// mayModerate: hide and pin comments. A workshop's admins; a post's author on it.
func (ac assetCtx) mayModerate() bool {
	return ac.role.Can(workshop.EditSettings) || (ac.post != nil && ac.user.UserID != 0 && ac.post.AuthorID == ac.user.UserID)
}

// threadEntry reads ?entry= (or a body's entry_id): 0 is the item's discussion.
func (s *Server) threadEntry(c *gin.Context, ac assetCtx, raw string) (store.AssetLogEntry, int64, bool) {
	if ac.post != nil { // a post has one thread: its own
		if raw != "" && raw != "0" {
			apiError(c, http.StatusNotFound, "not_found", "Logbook entry not found.")
			return store.AssetLogEntry{}, 0, false
		}
		return store.AssetLogEntry{}, 0, true
	}
	if raw == "" || raw == "0" {
		if !hasBOM(ac.a.Kind) {
			apiError(c, http.StatusBadRequest, "no_discussion", "Only repairs and projects have a discussion.")
			return store.AssetLogEntry{}, 0, false
		}
		return store.AssetLogEntry{}, 0, true
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Logbook entry not found.")
		return store.AssetLogEntry{}, 0, false
	}
	e, err := s.q.GetAssetLogEntry(c.Request.Context(), store.GetAssetLogEntryParams{ID: id, AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Logbook entry not found.")
		return e, 0, false
	}
	if err != nil {
		internalError(c, err)
		return e, 0, false
	}
	return e, id, true
}

// threadOf: the content a thread is on (its comments' on_content_id): the
// entry, or the item for its discussion (entryID 0).
func threadOf(ac assetCtx, e store.AssetLogEntry, entryID int64) int64 {
	if entryID != 0 {
		return e.ContentID
	}
	return ac.a.ContentID
}

// threadAuthor: who wrote the entry, or added the item (its "Author").
func threadAuthor(ac assetCtx, e store.AssetLogEntry, entryID int64) int64 {
	if entryID != 0 && e.CreatedBy.Valid {
		return e.CreatedBy.Int64
	}
	if entryID == 0 && ac.a.CreatedBy.Valid {
		return ac.a.CreatedBy.Int64
	}
	return 0
}

// GET /v1/assets/:id/comments?entry=<id>&sort=top|new (entry 0 or absent:
// the item's discussion).
func (s *Server) listComments(c *gin.Context) {
	ac, ok := s.loadThread(c)
	if !ok {
		return
	}
	e, entryID, ok := s.threadEntry(c, ac, c.Query("entry"))
	if !ok {
		return
	}
	out, err := s.thread(c.Request.Context(), ac, e, entryID, c.Query("sort") == "new")
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, out)
}

func (s *Server) thread(ctx context.Context, ac assetCtx, e store.AssetLogEntry, entryID int64, newest bool) (threadResponse, error) {
	rows, err := s.q.ListThreadComments(ctx, store.ListThreadCommentsParams{
		Viewer: ac.user.UserID, Thread: threadOf(ac, e, entryID),
	})
	if err != nil {
		return threadResponse{}, err
	}
	roles := map[int64]string{}
	if ac.w != nil {
		members, err := s.q.ListMembers(ctx, ac.w.ID)
		if err != nil {
			return threadResponse{}, err
		}
		for _, m := range members {
			roles[m.UserID] = m.Role
		}
	}
	photoRows, err := s.q.ListThreadPhotos(ctx, threadOf(ac, e, entryID))
	if err != nil {
		return threadResponse{}, err
	}
	photos := map[int64][]logPhoto{}
	for _, p := range photoRows {
		photos[p.CommentID] = append(photos[p.CommentID], logPhoto{ID: p.ID, URL: s.store.URL(p.Key), ThumbURL: s.store.URL(p.ThumbKey), Width: p.Width, Height: p.Height})
	}
	helpOf := map[int64]*commentHelp{}
	if entryID == 0 {
		hs, err := s.q.ListHelpByAsset(ctx, ac.a.ID)
		if err != nil {
			return threadResponse{}, err
		}
		for _, h := range hs {
			st := h.Outcome
			if h.Open {
				st = "open"
			}
			helpOf[h.CommentID] = &commentHelp{RequestID: h.ID, State: st, CanClose: h.Open && ac.canEdit}
		}
	}
	var authorIDs []int64
	for _, r := range rows {
		if r.AuthorID.Valid {
			authorIDs = append(authorIDs, r.AuthorID.Int64)
		}
	}
	helpedBy, err := s.helpedCounts(ctx, authorIDs, ac.user.UserID)
	if err != nil {
		return threadResponse{}, err
	}
	author := threadAuthor(ac, e, entryID)
	moderator := ac.mayModerate()
	me := ac.user.UserID
	byID := map[int64]*commentResponse{}
	var top []*commentResponse
	total := 0
	for _, r := range rows {
		cr := &commentResponse{
			ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, Edited: r.EditedAt.Valid,
			Likes: r.Likes, Liked: r.Liked, Helped: r.HelpedAt.Valid, Pinned: r.PinnedAt.Valid,
		}
		if r.AuthorID.Valid {
			badge := roles[r.AuthorID.Int64]
			if r.AuthorID.Int64 == author {
				badge = "author"
			}
			cr.Author = &commentAuthor{Handle: r.AuthorHandle, Name: r.AuthorName, Badge: badge, Helped: helpedBy[r.AuthorID.Int64]}
		}
		mine := me != 0 && r.AuthorID.Valid && r.AuthorID.Int64 == me
		switch {
		case r.DeletedAt.Valid:
			cr.Removed, cr.Body, cr.Author = true, "", nil
		case r.HiddenAt.Valid:
			cr.Hidden = true
			if !moderator {
				cr.Removed, cr.Body, cr.Author = true, "", nil
			}
		default:
			total++
		}
		if !cr.Removed {
			cr.Photos = photos[r.ID]
		}
		cr.Help = helpOf[r.ID]
		if !cr.Removed && ac.mayComment() {
			cr.CanEdit = mine
			cr.CanHelp = moderator || (author != 0 && me == author)
			cr.CanPin = moderator && !r.ParentID.Valid
			cr.CanHide = moderator
		}
		byID[r.ID] = cr
		if r.ParentID.Valid {
			pid := r.ParentID.Int64
			cr.ParentID = &pid
			if parent := byID[pid]; parent != nil {
				parent.Replies = append(parent.Replies, cr)
			}
			continue
		}
		top = append(top, cr)
	}
	// Removed comments only stay while replies hang under them.
	kept := top[:0]
	for _, t := range top {
		var replies []*commentResponse
		for _, r := range t.Replies {
			if !r.Removed {
				replies = append(replies, r)
			}
		}
		t.Replies = replies
		if !t.Removed || len(t.Replies) > 0 {
			kept = append(kept, t)
		}
	}
	top = kept
	// Pinned first, then open help threads, then (Top) what helped.
	rank := func(x *commentResponse) int {
		switch {
		case x.Pinned:
			return 0
		case x.Help != nil && x.Help.State == "open":
			return 1
		case x.Helped && !newest:
			return 2
		}
		return 3
	}
	sort.SliceStable(top, func(i, j int) bool {
		a, b := top[i], top[j]
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		if newest {
			return a.CreatedAt.After(b.CreatedAt)
		}
		if a.Likes != b.Likes {
			return a.Likes > b.Likes
		}
		return a.CreatedAt.Before(b.CreatedAt)
	})
	out := threadResponse{Comments: top, Total: total, CanComment: ac.mayComment()}
	if ac.user.UserID != 0 {
		if out.Muted, err = s.q.IsThreadMuted(ctx, store.IsThreadMutedParams{UserID: ac.user.UserID, Thread: threadOf(ac, e, entryID)}); err != nil {
			return threadResponse{}, err
		}
	}
	if out.Comments == nil {
		out.Comments = []*commentResponse{}
	}
	if !out.CanComment && ac.user.UserID == 0 && ac.w != nil && workshop.Visibility(ac.w.Visibility) == workshop.Public {
		out.CommentHint = "sign_in"
	}
	return out, nil
}

var mentionPattern = regexp.MustCompile(`(?:^|[^a-z0-9_@])@([a-z0-9_]{3,30})`)

// POST /v1/assets/:id/comments {entry_id, parent_id, body}
func (s *Server) addComment(c *gin.Context) {
	ac, ok := s.loadThread(c)
	if !ok {
		return
	}
	if !ac.mayComment() {
		apiError(c, http.StatusForbidden, "forbidden", "You cannot comment here.")
		return
	}
	var in struct {
		EntryID   int64    `json:"entry_id"`
		ParentID  int64    `json:"parent_id"`
		Body      string   `json:"body"`
		PhotoKeys []string `json:"photo_keys"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	if msg == "" && body == "" && len(in.PhotoKeys) == 0 {
		msg = "Write something first."
	}
	if len(in.PhotoKeys) > maxCommentPhotos {
		msg = fmt.Sprintf("A comment can have at most %d photos.", maxCommentPhotos)
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	e, entryID, ok := s.threadEntry(c, ac, strconv.FormatInt(in.EntryID, 10))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	// A reply goes under the top-level comment of the same thread.
	var parent pgtype.Int8
	var parentAuthor int64
	if in.ParentID != 0 {
		p, err := s.q.GetComment(ctx, in.ParentID)
		sameThread := err == nil && p.OnContentID == threadOf(ac, e, entryID)
		if !sameThread {
			apiError(c, http.StatusBadRequest, "invalid", "That comment is not in this thread.")
			return
		}
		if p.AuthorID.Valid {
			parentAuthor = p.AuthorID.Int64
		}
		root := p.ID
		if p.ParentID.Valid {
			root = p.ParentID.Int64
		}
		parent = pgtype.Int8{Int64: root, Valid: true}
	}
	if msg := s.commentRateLimit(ctx, ac.user.UserID); msg != "" {
		apiError(c, http.StatusTooManyRequests, "too_many", msg)
		return
	}
	tmp, final := commentPhotoPrefixes(ac)
	stored, ok := s.storePhotos(c, tmp, final, in.PhotoKeys)
	if !ok {
		return
	}
	var created store.Comment
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		var err error
		created, err = q.AddComment(ctx, store.AddCommentParams{
			Thread: threadOf(ac, e, entryID), ParentID: parent,
			AuthorID: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Body: body,
		})
		if err != nil {
			return err
		}
		if err := syncTags(ctx, q, created.ContentID, "text", extractTags(body)); err != nil {
			return err
		}
		for _, p := range stored {
			if err := q.AddCommentPhoto(ctx, store.AddCommentPhotoParams{
				CommentID: created.ID, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height,
			}); err != nil {
				return err
			}
		}
		return s.notifyComment(ctx, tx, q, ac, e, entryID, created, parentAuthor)
	})
	if err != nil {
		for _, p := range stored {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusCreated, gin.H{"id": created.ID})
}

// commentRateLimit: a message when someone has commented too much this hour.
func (s *Server) commentRateLimit(ctx context.Context, user int64) string {
	n, err := s.q.CountRecentComments(ctx, pgtype.Int8{Int64: user, Valid: true})
	if err != nil {
		return ""
	}
	limit := int32(maxCommentsPerHour)
	if p, err := s.q.GetProfile(ctx, user); err == nil && time.Since(p.CreatedAt) < 24*time.Hour {
		limit = maxCommentsNewAccount
	}
	if n >= limit {
		return "That is a lot of comments for one hour. Please wait a while before the next one."
	}
	return ""
}

// commentData is what notifications about a comment need to name and link it.
func commentData(ac assetCtx, entryID, commentID int64) map[string]string {
	if ac.post != nil {
		d := map[string]string{"post_id": strconv.FormatInt(ac.post.ID, 10), "comment_id": strconv.FormatInt(commentID, 10), "item_name": "a post"}
		if ac.w != nil {
			d["workshop_name"], d["workshop_slug"] = ac.w.Name, ac.w.Slug
		}
		return d
	}
	d := workshopData(*ac.w, "item_name", ac.a.Name, "item_section", itemSection(ac.a.Kind),
		"item_id", strconv.FormatInt(ac.a.ID, 10), "comment_id", strconv.FormatInt(commentID, 10))
	if entryID != 0 {
		d["entry_id"] = strconv.FormatInt(entryID, 10)
	}
	return d
}

// notifyComment tells the author of the comment replied to, the thread's
// first comment's author, the people @mentioned, the entry's (or item's)
// author and everyone else who wrote in the thread (each once, never the
// commenter; nobody who muted the conversation, except when @mentioned).
func (s *Server) notifyComment(ctx context.Context, tx pgx.Tx, q *store.Queries, ac assetCtx, e store.AssetLogEntry, entryID int64, cm store.Comment, parentAuthor int64) error {
	me := ac.user.UserID
	told := map[int64]bool{me: true}
	data := commentData(ac, entryID, cm.ID)
	send := func(to int64, kind string) error {
		if to == 0 || told[to] {
			return nil
		}
		// A muted conversation: only @mentions still come through.
		if kind != notify.CommentMention {
			muted, err := q.IsThreadMuted(ctx, store.IsThreadMutedParams{UserID: to, Thread: threadOf(ac, e, entryID)})
			if err != nil {
				return err
			}
			if muted {
				told[to] = true
				return nil
			}
		}
		told[to] = true
		return s.notify.Add(ctx, tx, notify.Input{Recipient: to, Kind: kind, Actor: me, ItemID: cm.ID, Data: data})
	}
	if parentAuthor != 0 {
		if err := send(parentAuthor, notify.CommentReply); err != nil {
			return err
		}
	}
	// A reply: the thread's first comment's author too, then whoever wrote in it.
	var joined []int64
	if cm.ParentID.Valid {
		if root, err := q.GetComment(ctx, cm.ParentID.Int64); err == nil && root.AuthorID.Valid && !root.DeletedAt.Valid {
			if err := send(root.AuthorID.Int64, notify.CommentReply); err != nil {
				return err
			}
		}
		var err error
		if joined, err = q.ThreadParticipants(ctx, cm.ParentID.Int64); err != nil {
			return err
		}
	}
	// Mentioned people who can see the item (a private workshop: its people).
	var handles []string
	for _, m := range mentionPattern.FindAllStringSubmatch(strings.ToLower(cm.Body), 10) {
		handles = append(handles, m[1])
	}
	if len(handles) > 0 {
		people, err := q.ProfilesByHandles(ctx, handles)
		if err != nil {
			return err
		}
		for _, p := range people {
			if ac.w != nil && workshop.Visibility(ac.w.Visibility) == workshop.Private {
				if _, err := q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: ac.w.ID, UserID: p.UserID}); err != nil {
					continue
				}
			}
			if err := send(p.UserID, notify.CommentMention); err != nil {
				return err
			}
		}
	}
	kind := notify.CommentOnEntry
	if ac.post != nil {
		kind = notify.CommentOnPost
	} else if entryID == 0 {
		kind = notify.CommentOnItem
	}
	if err := send(threadAuthor(ac, e, entryID), kind); err != nil {
		return err
	}
	for _, u := range joined {
		if err := send(u, notify.CommentThread); err != nil {
			return err
		}
	}
	return nil
}

// loadComment resolves :cid and its item (as loadAsset decides who may see it).
func (s *Server) loadComment(c *gin.Context) (assetCtx, store.GetCommentRow, bool) {
	id, err := strconv.ParseInt(c.Param("cid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Comment not found.")
		return assetCtx{}, store.GetCommentRow{}, false
	}
	cm, err := s.q.GetComment(c.Request.Context(), id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Comment not found.")
		return assetCtx{}, cm, false
	}
	if err != nil {
		internalError(c, err)
		return assetCtx{}, cm, false
	}
	var ac assetCtx
	var ok bool
	if cm.PostID != 0 {
		ac, _, ok = s.loadPostID(c, cm.PostID)
	} else {
		ac, ok = s.loadAssetID(c, cm.AssetID)
	}
	if !ok {
		return ac, cm, false
	}
	if !ac.mayComment() || cm.DeletedAt.Valid {
		apiError(c, http.StatusForbidden, "forbidden", "You cannot change this comment.")
		return ac, cm, false
	}
	return ac, cm, true
}

func commentBy(cm store.GetCommentRow, user int64) bool {
	return cm.AuthorID.Valid && cm.AuthorID.Int64 == user
}

// PATCH /v1/comments/:cid {body}: its author.
func (s *Server) editComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	if !commentBy(cm, ac.user.UserID) {
		apiError(c, http.StatusForbidden, "forbidden", "Only its author can edit a comment.")
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	_ = c.ShouldBindJSON(&in)
	body, msg := cleanLogBody(in.Body)
	if msg == "" && body == "" {
		msg = "Write something, or delete the comment instead."
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	if h, err := s.q.GetOpenHelpByComment(c.Request.Context(), pgtype.Int8{Int64: cm.ID, Valid: true}); err == nil && body != "" {
		if err := s.q.SetHelpRequestNote(c.Request.Context(), store.SetHelpRequestNoteParams{ID: h.ID, Note: body}); err != nil {
			internalError(c, err)
			return
		}
	}
	if _, err := s.q.EditComment(c.Request.Context(), store.EditCommentParams{ID: cm.ID, Body: body}); err != nil {
		internalError(c, err)
		return
	}
	if err := syncTags(c.Request.Context(), s.q, cm.ContentID, "text", extractTags(body)); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/comments/:cid: its author. With replies it stays as "comment
// removed" (the replies keep their place); without, it goes.
func (s *Server) deleteComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	if !commentBy(cm, ac.user.UserID) {
		apiError(c, http.StatusForbidden, "forbidden", "Only its author can delete a comment. Workshop admins can hide it.")
		return
	}
	ctx := c.Request.Context()
	// Deleting the first comment of an open help thread takes the request back.
	if h, err := s.q.GetOpenHelpByComment(ctx, pgtype.Int8{Int64: cm.ID, Valid: true}); err == nil {
		if _, err := s.q.CloseHelpRequest(ctx, store.CloseHelpRequestParams{
			ID: h.ID, ClosedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Outcome: pgtype.Text{String: "withdrawn", Valid: true},
		}); err != nil {
			internalError(c, err)
			return
		}
	} else if !isNotFound(err) {
		internalError(c, err)
		return
	}
	keys, err := s.q.DeleteCommentPhotos(ctx, cm.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	for _, k := range keys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
	}
	n, err := s.q.CountReplies(ctx, pgtype.Int8{Int64: cm.ID, Valid: true})
	if err == nil {
		if n > 0 {
			if err = s.q.BlankComment(ctx, cm.ID); err == nil {
				err = syncTags(ctx, s.q, cm.ContentID, "text", nil)
			}
		} else {
			err = s.q.DeleteCommentRow(ctx, cm.ID)
		}
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST|DELETE /v1/comments/:cid/like
func (s *Server) likeComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	ctx, me := c.Request.Context(), ac.user.UserID
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if c.Request.Method == http.MethodDelete {
			if err := q.UnlikeComment(ctx, store.UnlikeCommentParams{CommentID: cm.ID, UserID: me}); err != nil {
				return err
			}
			return s.notify.Unlike(ctx, tx, notify.LikeOnComment, cm.ID, me)
		}
		if err := q.LikeComment(ctx, store.LikeCommentParams{CommentID: cm.ID, UserID: me}); err != nil {
			return err
		}
		if cm.DeletedAt.Valid || cm.HiddenAt.Valid || (ac.post == nil && ac.w == nil) {
			return nil
		}
		return s.notify.Like(ctx, tx, notify.Input{Recipient: cm.AuthorID.Int64, Kind: notify.LikeOnComment, Actor: me, ItemID: cm.ID,
			Data: commentData(ac, cm.EntryID, cm.ID)})
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST|DELETE /v1/comments/:cid/helped: the thread's author or a workshop admin.
func (s *Server) helpedComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var e store.AssetLogEntry
	if cm.EntryID != 0 {
		var err error
		if e, err = s.q.GetAssetLogEntry(ctx, store.GetAssetLogEntryParams{ID: cm.EntryID, AssetID: ac.a.ID}); err != nil {
			internalError(c, err)
			return
		}
	}
	author := threadAuthor(ac, e, cm.EntryID)
	if !ac.mayModerate() && (author == 0 || ac.user.UserID != author) {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote the entry (or added the item) can mark what helped.")
		return
	}
	helped := c.Request.Method != http.MethodDelete
	// A reply that helped solves the help request it answers (when marked by
	// someone who may change the item).
	solves := false
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if err := q.SetCommentHelped(ctx, store.SetCommentHelpedParams{ID: cm.ID, Helped: helped, By: ac.user.UserID}); err != nil {
			return err
		}
		// A reply in a help thread: that request is solved, with this answer.
		if helped && ac.canEdit && cm.ParentID.Valid {
			h, err := q.GetOpenHelpByComment(ctx, pgtype.Int8{Int64: cm.ParentID.Int64, Valid: true})
			if err == nil {
				n, err := q.CloseHelpRequest(ctx, store.CloseHelpRequestParams{
					ID: h.ID, ClosedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
					Outcome: pgtype.Text{String: "solved", Valid: true}, HelpedCommentID: cm.ID,
				})
				if err != nil {
					return err
				}
				solves = n > 0
			} else if !isNotFound(err) {
				return err
			}
		}
		if !helped || !cm.AuthorID.Valid || cm.AuthorID.Int64 == ac.user.UserID || cm.HelpedAt.Valid {
			return nil
		}
		return s.notify.Add(ctx, tx, notify.Input{Recipient: cm.AuthorID.Int64, Kind: notify.CommentHelped, Actor: ac.user.UserID,
			ItemID: cm.ID, Data: commentData(ac, cm.EntryID, cm.ID)})
	})
	if err != nil {
		internalError(c, err)
		return
	}
	if solves {
		s.peopleJSON(c, http.StatusOK, gin.H{"help_solved": true})
		return
	}
	c.Status(http.StatusNoContent)
}

// POST|DELETE /v1/comments/:cid/pin: workshop admins; one per thread, top-level only.
func (s *Server) pinComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	if !ac.mayModerate() || cm.ParentID.Valid {
		apiError(c, http.StatusForbidden, "forbidden", "Only workshop admins can pin, and only a comment (not a reply).")
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if err := q.UnpinThread(ctx, cm.OnContentID); err != nil {
			return err
		}
		if c.Request.Method == http.MethodDelete {
			return nil
		}
		return q.PinComment(ctx, cm.ID)
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST|DELETE /v1/comments/:cid/hide: workshop admins.
func (s *Server) hideComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	if !ac.mayModerate() {
		apiError(c, http.StatusForbidden, "forbidden", "Only workshop admins can hide comments.")
		return
	}
	if err := s.q.SetCommentHidden(c.Request.Context(), store.SetCommentHiddenParams{ID: cm.ID, Hide: c.Request.Method != http.MethodDelete, By: ac.user.UserID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /v1/comments/:cid/report {reason}: to the a09f staff.
func (s *Server) reportComment(c *gin.Context) {
	ac, cm, ok := s.loadComment(c)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&in)
	reason := strings.TrimSpace(in.Reason)
	if len([]rune(reason)) > 500 || strings.ContainsRune(reason, 0) {
		apiError(c, http.StatusBadRequest, "invalid", "The reason can be at most 500 characters.")
		return
	}
	if err := s.q.AddCommentReport(c.Request.Context(), store.AddCommentReportParams{
		CommentID: cm.ID, ReporterID: pgtype.Int8{Int64: ac.user.UserID, Valid: true}, Reason: reason,
	}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST|DELETE /v1/assets/:id/log/:entry_id/like
func (s *Server) likeEntry(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	if !ac.mayComment() {
		apiError(c, http.StatusForbidden, "forbidden", "Sign in to like entries.")
		return
	}
	e, entryID, ok := s.threadEntry(c, ac, c.Param("entry_id"))
	if !ok || entryID == 0 {
		return
	}
	ctx, me := c.Request.Context(), ac.user.UserID
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if c.Request.Method == http.MethodDelete {
			if err := q.UnlikeEntry(ctx, store.UnlikeEntryParams{EntryID: entryID, UserID: me}); err != nil {
				return err
			}
			return s.notify.Unlike(ctx, tx, notify.LikeOnEntry, entryID, me)
		}
		if err := q.LikeEntry(ctx, store.LikeEntryParams{EntryID: entryID, UserID: me}); err != nil {
			return err
		}
		if ac.w == nil {
			return nil // links to the entry need its workshop
		}
		data := workshopData(*ac.w, "item_name", ac.a.Name, "item_section", itemSection(ac.a.Kind),
			"item_id", strconv.FormatInt(ac.a.ID, 10), "entry_id", strconv.FormatInt(entryID, 10))
		return s.notify.Like(ctx, tx, notify.Input{Recipient: e.CreatedBy.Int64, Kind: notify.LikeOnEntry, Actor: me, ItemID: entryID, Data: data})
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// maxCommentPhotos: photos one comment may carry.
const maxCommentPhotos = 4

// Each person's uploads have their own folder: a comment takes only its author's.
func tmpCommentPhotoPrefix(assetID, userID int64) string {
	return fmt.Sprintf("tmp/comment-photo/%d/%d/", assetID, userID)
}

// commentPhotoPrefixes: where a thread's comment photos are uploaded, and
// where they are kept (an item's, or a post's).
func commentPhotoPrefixes(ac assetCtx) (tmp, final string) {
	if ac.post != nil {
		return fmt.Sprintf("tmp/comment-photo/p%d/%d/", ac.post.ID, ac.user.UserID), fmt.Sprintf("posts/%d/comments/", ac.post.AuthorID)
	}
	return tmpCommentPhotoPrefix(ac.a.ID, ac.user.UserID), fmt.Sprintf("comments/%d/", ac.a.ID)
}

// POST /v1/assets/:id/comments/photos/upload {content_type, size} -> a
// presigned PUT. Whoever may comment; accounts from their second day on.
func (s *Server) presignCommentPhoto(c *gin.Context) {
	ac, ok := s.loadThread(c)
	if !ok {
		return
	}
	if !ac.mayComment() {
		apiError(c, http.StatusForbidden, "forbidden", "You cannot comment here.")
		return
	}
	ctx := c.Request.Context()
	if p, err := s.q.GetProfile(ctx, ac.user.UserID); err == nil && time.Since(p.CreatedAt) < 24*time.Hour {
		apiError(c, http.StatusForbidden, "too_new", "New accounts can add photos to comments from their second day. Text works now.")
		return
	}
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
	tmp, _ := commentPhotoPrefixes(ac)
	up, err := s.store.PresignPut(ctx, tmp+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// PUT / DELETE /v1/assets/:id/mute?entry=: mute (or unmute) a conversation's
// notifications for oneself (entry 0: the item's discussion).
func (s *Server) muteThread(c *gin.Context) {
	ac, ok := s.loadThread(c)
	if !ok {
		return
	}
	if !ac.mayComment() {
		apiError(c, http.StatusForbidden, "forbidden", "Sign in to mute conversations.")
		return
	}
	e, entryID, ok := s.threadEntry(c, ac, c.Query("entry"))
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var err error
	if c.Request.Method == http.MethodDelete {
		err = s.q.UnmuteThread(ctx, store.UnmuteThreadParams{UserID: ac.user.UserID, Thread: threadOf(ac, e, entryID)})
	} else {
		err = s.q.MuteThread(ctx, store.MuteThreadParams{UserID: ac.user.UserID, Thread: threadOf(ac, e, entryID)})
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /v1/assets/:id/log/:entry_id?sort=: one logbook entry (its own page)
// with its comments.
func (s *Server) getLogEntryThread(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	e, entryID, ok := s.threadEntry(c, ac, c.Param("entry_id"))
	if !ok || entryID == 0 {
		return
	}
	entries, _, err := s.logPage(c, ac, 0, entryID, 0, 1)
	if err != nil {
		internalError(c, err)
		return
	}
	if len(entries) == 0 || entries[0].ID != entryID {
		apiError(c, http.StatusNotFound, "not_found", "Logbook entry not found.")
		return
	}
	th, err := s.thread(c.Request.Context(), ac, e, entryID, c.Query("sort") == "new")
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"entry": entries[0], "thread": th})
}
