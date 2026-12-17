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
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/imaging"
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
