package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"unsafe"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/imaging"
	"a09f/api/internal/store"
)

// Profile photo upload, the same three steps as a workshop's logo:
//
//  1. POST   /v1/me/avatar/upload  {content_type, size} -> a presigned PUT
//  2. the browser PUTs the file straight to the object store
//  3. PUT    /v1/me/avatar         {key}
//     -> the API reads it back, checks and crops it, stores 256 and 128 px PNGs
//
// DELETE /v1/me/avatar goes back to the initial.

func tmpAvatarPrefix(userID int64) string { return fmt.Sprintf("tmp/avatar/%d/", userID) }

// POST /v1/me/avatar/upload
func (s *Server) presignAvatar(c *gin.Context) {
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
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a PNG, JPEG or WebP image.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxLogoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "The image can be at most 5 MB.")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpAvatarPrefix(p.UserID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, up)
}

// PUT /v1/me/avatar {"key": "tmp/avatar/<user id>/<random>"}
func (s *Server) setAvatar(c *gin.Context) {
	p, _ := authn.FromContext(c)
	var in struct {
		Key string `json:"key"`
	}
	// Only a temporary upload made by this member is accepted.
	if c.ShouldBindJSON(&in) != nil || !strings.HasPrefix(in.Key, tmpAvatarPrefix(p.UserID)) ||
		strings.Contains(in.Key, "..") || len(in.Key) > 200 {
		apiError(c, http.StatusBadRequest, "invalid_key", "Upload the image first.")
		return
	}
	ctx := c.Request.Context()
	raw, err := s.store.Get(ctx, in.Key, imaging.MaxLogoBytes)
	if err != nil {
		apiError(c, http.StatusBadRequest, "upload_missing", "The upload did not arrive. Please try again.")
		return
	}
	defer s.deleteQuietly(in.Key)

	// Cropped to a square and re-encoded: no EXIF or GPS location survives.
	big, err := imaging.Logo(raw)
	if err != nil {
		if errors.Is(err, imaging.ErrNotAnImage) || errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrTooSmall) {
			apiError(c, http.StatusBadRequest, "invalid_image", capitalize(err.Error())+".")
			return
		}
		internalError(c, err)
		return
	}
	small, err := imaging.LogoSmall(big)
	if err != nil {
		internalError(c, err)
		return
	}
	key := fmt.Sprintf("profiles/%d/avatar-%s.png", p.UserID, randomHex(8))
	if err := s.store.Put(ctx, key, "image/png", big); err != nil {
		internalError(c, err)
		return
	}
	if err := s.store.Put(ctx, imaging.LogoSmallKey(key), "image/png", small); err != nil {
		s.deleteQuietly(key)
		internalError(c, err)
		return
	}
	old, err := s.q.SetProfileAvatar(ctx, store.SetProfileAvatarParams{UserID: p.UserID, AvatarKey: pgtype.Text{String: key, Valid: true}})
	if err != nil {
		s.deleteQuietly(key)
		internalError(c, err)
		return
	}
	if old.Valid {
		s.deleteQuietly(old.String)
	}
	prof, err := s.q.GetProfile(ctx, p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.toMeResponse(prof, p.Staff))
}

// DELETE /v1/me/avatar
func (s *Server) deleteAvatar(c *gin.Context) {
	p, _ := authn.FromContext(c)
	old, err := s.q.SetProfileAvatar(c.Request.Context(), store.SetProfileAvatarParams{UserID: p.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	if old.Valid {
		s.deleteQuietly(old.String)
	}
	c.Status(http.StatusNoContent)
}

// avatarURLs gives the URL of a stored profile photo: the 256 px one for the
// profile page, the 128 px one for the small circles everywhere else.
func (s *Server) avatarURLs(key string) (big, small string) {
	return s.store.URL(key), s.store.URL(imaging.LogoSmallKey(key))
}

// ---- people in responses -----------------------------------------------------

// avatarHolder is a person in a response: someone with a handle and a place
// for the URL of their profile photo.
type avatarHolder interface {
	avatarSlot() (handle string, url **string)
}

func (a *commentAuthor) avatarSlot() (string, **string) { return a.Handle, &a.AvatarURL }
func (a *personRef) avatarSlot() (string, **string)     { return a.Handle, &a.AvatarURL }
func (a *memberResponse) avatarSlot() (string, **string) {
	return a.Handle, &a.AvatarURL
}

var avatarHolderType = reflect.TypeFor[avatarHolder]()

// peopleJSON answers like c.JSON, after giving every person in v (see
// avatarHolder) the URL of their profile photo, looked up in one query.
// Responses are built from many queries; this keeps each of them free of
// the photo, and no place that shows a person can forget it.
func (s *Server) peopleJSON(c *gin.Context, code int, v any) {
	s.fillAvatars(c.Request.Context(), &v)
	c.JSON(code, v)
}

func (s *Server) fillAvatars(ctx context.Context, v any) {
	var slots []avatarHolder
	collectAvatarHolders(reflect.ValueOf(v), &slots, 0)
	if len(slots) == 0 {
		return
	}
	handles := make([]string, 0, len(slots))
	seen := map[string]bool{}
	for _, h := range slots {
		if handle, _ := h.avatarSlot(); handle != "" && !seen[handle] {
			seen[handle] = true
			handles = append(handles, handle)
		}
	}
	if len(handles) == 0 {
		return
	}
	rows, err := s.q.ProfileAvatars(ctx, handles)
	if err != nil {
		// A missing photo shows the initial instead: not worth failing for.
		slog.Warn("profile avatars", "err", err)
		return
	}
	keys := make(map[string]string, len(rows))
	for _, r := range rows {
		keys[r.Handle] = r.AvatarKey
	}
	for _, h := range slots {
		handle, url := h.avatarSlot()
		if key, ok := keys[handle]; ok {
			_, small := s.avatarURLs(key)
			*url = &small
		}
	}
}

// collectAvatarHolders walks a response value and gathers every person in it.
// A struct held by value in an interface (gin.H{"x": resp}) cannot be
// changed in place: it is swapped for a pointer to a copy, which encodes to
// the same JSON.
func collectAvatarHolders(v reflect.Value, out *[]avatarHolder, depth int) {
	if depth > 12 || !v.IsValid() {
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			collectAvatarHolders(v.Elem(), out, depth+1)
		}
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		e := v.Elem()
		if e.Kind() == reflect.Struct && v.CanSet() {
			if ptr, found := walkCopy(e, out, depth); found {
				v.Set(ptr)
			}
			return
		}
		collectAvatarHolders(e, out, depth+1)
	case reflect.Struct:
		if !v.CanAddr() {
			return
		}
		// Embedded structs of unexported types are reached through
		// unexported fields; their memory is ours to write.
		if !v.CanInterface() {
			v = reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
		}
		if v.Addr().Type().Implements(avatarHolderType) {
			*out = append(*out, v.Addr().Interface().(avatarHolder))
			return
		}
		if v.Type().PkgPath() != reflect.TypeFor[Server]().PkgPath() {
			return // time.Time, pgtype and the like hold no people
		}
		for i := range v.NumField() {
			collectAvatarHolders(v.Field(i), out, depth+1)
		}
	case reflect.Slice:
		for i := range v.Len() {
			collectAvatarHolders(v.Index(i), out, depth+1) // slice elements are addressable
		}
	case reflect.Array:
		if v.CanAddr() {
			for i := range v.Len() {
				collectAvatarHolders(v.Index(i), out, depth+1)
			}
		}
	case reflect.Map:
		if v.IsNil() {
			return
		}
		if !v.CanInterface() {
			if !v.CanAddr() {
				return
			}
			v = reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
		}
		iter := v.MapRange()
		for iter.Next() {
			val := iter.Value()
			if val.Kind() == reflect.Interface && !val.IsNil() && val.Elem().Kind() == reflect.Struct {
				if ptr, found := walkCopy(val.Elem(), out, depth); found {
					v.SetMapIndex(iter.Key(), ptr)
				}
				continue
			}
			if val.Kind() == reflect.Struct {
				continue // a struct stored by value in a typed map: none in our responses
			}
			collectAvatarHolders(val, out, depth+1) // slices, pointers, maps: shared
		}
	}
}

// walkCopy walks a copy of struct value e and returns a pointer to it, and
// whether a person was found in it.
func walkCopy(e reflect.Value, out *[]avatarHolder, depth int) (reflect.Value, bool) {
	ptr := reflect.New(e.Type())
	ptr.Elem().Set(e)
	before := len(*out)
	collectAvatarHolders(ptr.Elem(), out, depth+1)
	return ptr, len(*out) > before
}
