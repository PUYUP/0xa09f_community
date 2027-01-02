package httpapi

// Hiding parts of a photo: a number plate, a VIN, a face, an address on a
// parcel. The parts are painted over in the file itself (imaging.Redact), the
// files get new names and the old ones are deleted, so nothing on a09f has
// what was there. It cannot be undone.
//
// Whoever may change a photo may do this: on an item, those who can edit it;
// in an entry, its author or an admin (also in the history that came with an
// item: hiding a plate does not rewrite it); in a note not posted yet and on
// a post, who wrote it.

import (
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/imaging"
	"a09f/api/internal/store"
)

// mayRedact answers and returns false when the caller may not change the photo.
func (s *Server) mayRedact(c *gin.Context, p store.PhotoToRedactRow) bool {
	me, _ := principal(c)
	gone := func() bool {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return false
	}
	switch {
	case p.Item != 0:
		ac, ok := s.loadAssetID(c, p.Item)
		return ok && requireAssetEdit(c, ac)
	case p.Entry != 0:
		ac, ok := s.loadAssetID(c, p.EntryItem)
		if !ok {
			return false
		}
		if e, err := s.q.GetAssetLogEntry(c.Request.Context(), store.GetAssetLogEntryParams{ID: p.Entry, AssetID: ac.a.ID}); err != nil || !ac.canManageEntry(e.CreatedBy) {
			apiError(c, http.StatusForbidden, "forbidden", "Only its author or a workshop admin can change this entry.")
			return false
		}
		return true
	case p.Note != 0:
		n, err := s.q.GetDraftNote(c.Request.Context(), p.Note)
		if err != nil || n.AuthorID != me {
			return gone()
		}
		return s.mayReachDraft(c, n.AssetID, n.WorkshopID)
	case p.PostAuthor != 0:
		return p.PostAuthor == me || gone()
	case p.Loose:
		return p.MadeBy == me || gone()
	}
	return gone() // a comment's photo, which goes with its comment
}

// POST /v1/photos/:photo_id/redact {"areas": [{"x": 0.1, "y": 0.5, "w": 0.2, "h": 0.05}]}
func (s *Server) redactPhoto(c *gin.Context) {
	id, ok := photoIDParam(c)
	if !ok {
		return
	}
	var in struct {
		Areas []imaging.Area `json:"areas"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	ctx := c.Request.Context()
	p, err := s.q.PhotoToRedact(ctx, id)
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if !s.mayRedact(c, p) {
		return
	}
	switch {
	case len(in.Areas) == 0:
		apiError(c, http.StatusBadRequest, "invalid", "Mark the parts to hide first.")
		return
	case len(in.Areas) > imaging.MaxAreas:
		apiError(c, http.StatusBadRequest, "invalid", fmt.Sprintf("You can hide %d parts at once. Hide these, then the others.", imaging.MaxAreas))
		return
	}
	raw, err := s.store.Get(ctx, p.Key, imaging.MaxPhotoBytes)
	if err != nil {
		internalError(c, err)
		return
	}
	photo, err := imaging.Redact(raw, in.Areas)
	if errors.Is(err, imaging.ErrArea) {
		apiError(c, http.StatusBadRequest, "invalid", "Mark the parts to hide on the photo itself.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	base := path.Dir(p.Key) + "/" + randomHex(8)
	key, thumb := base+".jpg", base+"-thumb.jpg"
	if strings.HasPrefix(p.Key, "tmp/") || path.Dir(p.Key) == "." {
		internalError(c, fmt.Errorf("photo %d has an unexpected key", p.ID))
		return
	}
	if err := s.putPhoto(ctx, key, thumb, photo); err != nil {
		internalError(c, err)
		return
	}
	n, err := s.q.ReplacePhotoFiles(ctx, store.ReplacePhotoFilesParams{ID: p.ID, OldKey: p.Key, Key: key, ThumbKey: thumb, Width: int32(photo.Width), Height: int32(photo.Height)})
	if err != nil || n == 0 {
		s.deleteQuietly(key)
		s.deleteQuietly(thumb)
		if err != nil {
			internalError(c, err)
			return
		}
		apiError(c, http.StatusConflict, "changed", "The photo changed meanwhile. Reload the page and try again.")
		return
	}
	s.deleteQuietly(p.Key) // a drawing's scene with it
	s.deleteQuietly(p.ThumbKey)
	s.peopleJSON(c, http.StatusOK, logPhoto{ID: p.ID, URL: s.store.URL(key), ThumbURL: s.store.URL(thumb), Width: int32(photo.Width), Height: int32(photo.Height), Caption: p.Caption})
}
