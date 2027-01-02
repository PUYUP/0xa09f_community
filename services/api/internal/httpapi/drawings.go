package httpapi

// Drawings: a sketch, or a photo drawn on, made with Excalidraw in the
// browser. It is kept as a photo (the PNG it exports, stored like any photo:
// shown in the draft, the entry and everywhere photos are) and, beside it,
// its scene (the Excalidraw JSON) at imaging.SceneKey(photo key), to edit it
// again. The scene goes wherever the photo goes and is removed with it.
//
// A draft's photo gets a scene with its note: POST .../notes {photo_key,
// scene_key}, both uploaded first (scene: .../scenes/upload, JSON).

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/imaging"
	"a09f/api/internal/store"
)

const sceneUploadMark = "scene-"

// presignScene: where to upload a drawing's scene (JSON) under tmpPrefix.
func (s *Server) presignScene(c *gin.Context, tmpPrefix string) {
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if in.ContentType != "application/json" {
		apiError(c, http.StatusBadRequest, "invalid_type", "A drawing is sent as JSON.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxSceneBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A drawing can be at most 25 MB (photos drawn on included).")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpPrefix+sceneUploadMark+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// storeScene moves an uploaded scene beside its (stored) photo. The upload
// must be under tmpPrefix and an Excalidraw scene. The message is for the
// person when the scene is refused (status 400); err: something failed.
func (s *Server) storeScene(ctx context.Context, tmpPrefix, sceneKey, photoKey string) (msg string, err error) {
	if !strings.HasPrefix(sceneKey, tmpPrefix+sceneUploadMark) || strings.Contains(sceneKey, "..") || len(sceneKey) > 200 {
		return "Upload the drawing first.", nil
	}
	dst := imaging.SceneKey(photoKey)
	if dst == "" {
		return "", errSceneKey
	}
	raw, err := s.store.Get(ctx, sceneKey, imaging.MaxSceneBytes)
	s.deleteQuietly(sceneKey)
	if err != nil {
		return "The drawing did not arrive. Please save it again.", nil
	}
	var head struct {
		Type     string            `json:"type"`
		Elements []json.RawMessage `json:"elements"`
	}
	if json.Unmarshal(raw, &head) != nil || head.Type != "excalidraw" {
		return "That is not a drawing.", nil
	}
	return "", s.store.Put(ctx, dst, "application/json", raw)
}

type sceneKeyError struct{}

func (sceneKeyError) Error() string { return "photo key has no scene key" }

var errSceneKey = sceneKeyError{}

// withScene stores the scene sent with a note's photo (sceneKey empty: none).
// On a refusal or failure it answers and removes the photo; false: stop.
func (s *Server) withScene(c *gin.Context, tmpPrefix, sceneKey string, photo storedPhoto) bool {
	if sceneKey == "" {
		return true
	}
	fail := func() {
		s.deleteQuietly(photo.key)
		s.deleteQuietly(photo.thumb)
	}
	if photo.key == "" {
		apiError(c, http.StatusBadRequest, "invalid", "A drawing comes with its picture.")
		return false
	}
	msg, err := s.storeScene(c.Request.Context(), tmpPrefix, sceneKey, photo.key)
	if err != nil {
		fail()
		internalError(c, err)
		return false
	}
	if msg != "" {
		fail()
		apiError(c, http.StatusBadRequest, "invalid_drawing", msg)
		return false
	}
	return true
}

// POST /v1/assets/:id/log/scenes/upload {content_type, size}: where to upload
// a drawing's scene for one's draft on the item.
func (s *Server) presignAssetScene(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	s.presignScene(c, tmpLogPhotoPrefix(ac.a.ID))
}

// POST /v1/drafts/:did/scenes/upload {content_type, size}: the same for a quick log (its author).
func (s *Server) presignQuickLogScene(c *gin.Context) {
	d, wc, ok := s.loadQuickLog(c)
	if !ok {
		return
	}
	if d.AuthorID != wc.user.UserID {
		apiError(c, http.StatusForbidden, "forbidden", "Only who wrote it can add to it.")
		return
	}
	s.presignScene(c, tmpDraftPhotoPrefix(d.ID))
}

// GET /v1/notes/:nid/scene: a drawing's scene, to edit it (who drew it).
func (s *Server) noteScene(c *gin.Context) {
	n, ok := s.loadOwnNote(c)
	if !ok {
		return
	}
	if !n.PhotoKey.Valid || !n.PhotoScene {
		apiError(c, http.StatusNotFound, "not_found", "This photo is not a drawing.")
		return
	}
	raw, err := s.store.Get(c.Request.Context(), imaging.SceneKey(n.PhotoKey.String), imaging.MaxSceneBytes)
	if err != nil {
		apiError(c, http.StatusNotFound, "not_found", "The drawing could not be found.")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "application/json", raw)
}

// GET /v1/notes/:nid/image: a note's photo itself, to draw on it (who added it).
func (s *Server) noteImage(c *gin.Context) {
	n, ok := s.loadOwnNote(c)
	if !ok {
		return
	}
	if !n.PhotoKey.Valid {
		apiError(c, http.StatusNotFound, "not_found", "This note has no photo.")
		return
	}
	raw, err := s.store.Get(c.Request.Context(), n.PhotoKey.String, imaging.MaxPhotoBytes)
	if err != nil {
		apiError(c, http.StatusNotFound, "not_found", "The photo could not be found.")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "image/jpeg", raw)
}

// ---- drawings on a posted entry (its author or an admin, as editing it) ----------

// POST /v1/assets/:id/log/:entry_id/drawings {photo_key, scene_key, replace_id, caption}:
// a drawing on the entry: a new one (a sketch, or a photo drawn on: the
// photo stays), or, with replace_id, a drawing of the entry changed (it keeps
// its place, and its caption unless another is sent; the old picture and
// scene go).
func (s *Server) addEntryDrawing(c *gin.Context) {
	ac, e, ok := s.loadLogEntry(c)
	if !ok {
		return
	}
	var in struct {
		PhotoKey  string  `json:"photo_key"`
		SceneKey  string  `json:"scene_key"`
		ReplaceID int64   `json:"replace_id"`
		Caption   *string `json:"caption"`
	}
	if c.ShouldBindJSON(&in) != nil || in.PhotoKey == "" || in.SceneKey == "" {
		apiError(c, http.StatusBadRequest, "invalid", "Send the drawing's picture and scene.")
		return
	}
	caption := ""
	if in.Caption != nil {
		var msg string
		if caption, msg = cleanCaption(*in.Caption); msg != "" {
			apiError(c, http.StatusBadRequest, "invalid", msg)
			return
		}
	}
	ctx := c.Request.Context()
	if in.ReplaceID != 0 {
		old, err := s.q.GetLogEntryPhoto(ctx, store.GetLogEntryPhotoParams{ID: in.ReplaceID, EntryID: e.ID})
		if isNotFound(err) || (err == nil && !old.Scene) {
			apiError(c, http.StatusNotFound, "not_found", "That drawing is not in this entry.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
	} else {
		n, err := s.q.CountLogEntryPhotos(ctx, e.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		if n >= maxPhotosPerEntry {
			apiError(c, http.StatusBadRequest, "too_many_photos", fmt.Sprintf("An entry can have %d photos.", maxPhotosPerEntry))
			return
		}
	}
	stored, ok := s.storeLogPhotos(c, ac.a.ID, []string{in.PhotoKey})
	if !ok {
		return
	}
	photo := stored[0]
	if !s.withScene(c, tmpLogPhotoPrefix(ac.a.ID), in.SceneKey, photo) {
		return
	}
	undo := func() {
		s.deleteQuietly(photo.key)
		s.deleteQuietly(photo.thumb)
	}
	if in.ReplaceID != 0 {
		old, err := s.q.ReplaceLogEntryPhoto(ctx, store.ReplaceLogEntryPhotoParams{
			ID: in.ReplaceID, EntryID: e.ID, Key: photo.key, ThumbKey: photo.thumb, Width: photo.width, Height: photo.height,
			Caption: pgtype.Text{String: caption, Valid: in.Caption != nil},
		})
		if err != nil {
			undo()
			if isNotFound(err) {
				apiError(c, http.StatusNotFound, "not_found", "That drawing is not in this entry.")
				return
			}
			internalError(c, err)
			return
		}
		s.deleteQuietly(old.OldKey) // its scene with it
		s.deleteQuietly(old.OldThumbKey)
		c.JSON(http.StatusOK, logPhoto{ID: in.ReplaceID, Caption: old.Caption, URL: s.store.URL(photo.key), ThumbURL: s.store.URL(photo.thumb), Width: photo.width, Height: photo.height, Scene: true})
		return
	}
	me, _ := principal(c)
	added, err := s.q.AddLogEntryPhoto(ctx, store.AddLogEntryPhotoParams{
		EntryID: e.ID, AssetID: ac.a.ID, Key: photo.key, ThumbKey: photo.thumb, Width: photo.width, Height: photo.height,
		Caption: caption, CreatedBy: pgInt8(me),
	})
	if err == nil {
		err = s.q.SetMediaScene(ctx, added.ID)
	}
	if err != nil {
		undo()
		internalError(c, err)
		return
	}
	added.Scene = true
	c.JSON(http.StatusCreated, s.toLogPhoto(logPhotoRow(added)))
}

// entryPhoto: :photo_id of the entry, for who may edit the entry.
func (s *Server) entryPhoto(c *gin.Context) (store.GetLogEntryPhotoRow, bool) {
	_, e, ok := s.loadLogEntry(c)
	if !ok {
		return store.GetLogEntryPhotoRow{}, false
	}
	pid, ok := photoIDParam(c)
	if !ok {
		return store.GetLogEntryPhotoRow{}, false
	}
	p, err := s.q.GetLogEntryPhoto(c.Request.Context(), store.GetLogEntryPhotoParams{ID: pid, EntryID: e.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return p, false
	}
	if err != nil {
		internalError(c, err)
		return p, false
	}
	return p, true
}

// GET /v1/assets/:id/log/:entry_id/photos/:photo_id/scene: a drawing's scene, to change it.
func (s *Server) entryPhotoScene(c *gin.Context) {
	p, ok := s.entryPhoto(c)
	if !ok {
		return
	}
	if !p.Scene {
		apiError(c, http.StatusNotFound, "not_found", "This photo is not a drawing.")
		return
	}
	raw, err := s.store.Get(c.Request.Context(), imaging.SceneKey(p.Key), imaging.MaxSceneBytes)
	if err != nil {
		apiError(c, http.StatusNotFound, "not_found", "The drawing could not be found.")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "application/json", raw)
}

// GET /v1/assets/:id/log/:entry_id/photos/:photo_id/image: the photo itself, to draw on it.
func (s *Server) entryPhotoImage(c *gin.Context) {
	p, ok := s.entryPhoto(c)
	if !ok {
		return
	}
	raw, err := s.store.Get(c.Request.Context(), p.Key, imaging.MaxPhotoBytes)
	if err != nil {
		apiError(c, http.StatusNotFound, "not_found", "The photo could not be found.")
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "image/jpeg", raw)
}
