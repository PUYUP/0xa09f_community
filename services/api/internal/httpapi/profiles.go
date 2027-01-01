package httpapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"a09f/api/internal/authn"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// profileCache remembers recently ensured profiles so the upsert runs at most
// every few minutes per member instead of on every request.
type profileCache struct {
	mu   sync.Mutex
	seen map[int64]profileSeen
}

type profileSeen struct {
	email string
	at    time.Time
}

const profileRefresh = 10 * time.Minute

func (pc *profileCache) fresh(p authn.Principal) bool {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	s, ok := pc.seen[p.UserID]
	return ok && s.email == p.Email && time.Since(s.at) < profileRefresh
}

func (pc *profileCache) mark(p authn.Principal) {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	if pc.seen == nil {
		pc.seen = map[int64]profileSeen{}
	}
	pc.seen[p.UserID] = profileSeen{email: p.Email, at: time.Now()}
}

// ensureProfile makes sure the caller has a profile with a current email.
// A brand-new member also gets a personal workshop, in the same transaction.
func (s *Server) ensureProfile() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, ok := authn.FromContext(c)
		if !ok || s.profiles.fresh(p) {
			c.Next()
			return
		}
		if err := s.upsertProfile(c.Request.Context(), p); err != nil {
			internalError(c, err)
			return
		}
		s.profiles.mark(p)
		c.Next()
	}
}

// upsertProfile retries when the random handle of a new member is taken
// (about one in a trillion per existing member, but cheap to handle).
// upsertProfile retries when the random handle of a new member is taken
// (about one in a trillion per existing member, but cheap to handle).
func (s *Server) upsertProfile(ctx context.Context, p authn.Principal) error {
	var err error
	for range 3 {
		if err = s.upsertProfileOnce(ctx, p, randomHandle()); !isUniqueViolation(err) {
			return err
		}
	}
	return err
}

func (s *Server) upsertProfileOnce(ctx context.Context, p authn.Principal, handle string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)

	inserted, err := q.EnsureProfile(ctx, store.EnsureProfileParams{UserID: p.UserID, Email: strings.ToLower(p.Email), Handle: handle})
	if err != nil {
		return err
	}
	if inserted {
		// Their first workshop, with a random name ("Jupiter 293 Workshops").
		if _, err := createWorkshop(ctx, q, p.UserID, randomWorkshopName(), "", workshop.Private, "", []string{fieldElectronics}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

type meResponse struct {
	UserID      int64     `json:"user_id"`
	Email       string    `json:"email"`
	Handle      string    `json:"handle"`
	DisplayName string    `json:"display_name"`
	Bio         string    `json:"bio"`
	Staff       bool      `json:"staff"`
	CreatedAt   time.Time `json:"created_at"`
	// Their profile photo, large and small (absent: none).
	AvatarURL      *string `json:"avatar_url,omitempty"`
	AvatarSmallURL *string `json:"avatar_small_url,omitempty"`
	// When the handle may change again (absent: now).
	HandleChangeAvailableAt *time.Time `json:"handle_change_available_at,omitempty"`
}

func (s *Server) toMeResponse(prof store.Profile, staff bool) meResponse {
	r := meResponse{
		UserID:      prof.UserID,
		Email:       prof.Email,
		Handle:      prof.Handle,
		DisplayName: prof.DisplayName,
		Bio:         prof.Bio,
		Staff:       staff,
		CreatedAt:   prof.CreatedAt,
	}
	if prof.AvatarKey.Valid {
		big, small := s.avatarURLs(prof.AvatarKey.String)
		r.AvatarURL, r.AvatarSmallURL = &big, &small
	}
	if at := changeAllowedAt(prof.HandleChangedAt); !isAutomaticHandle(prof.Handle) && time.Now().Before(at) {
		r.HandleChangeAvailableAt = &at
	}
	return r
}

// isAutomaticHandle: the user_xxxx handle given at sign-up (see randomHandle).
func isAutomaticHandle(h string) bool { return automaticHandle.MatchString(h) }

var automaticHandle = regexp.MustCompile(`^user_[a-z0-9]{6,12}$`)

// GET /v1/me: the caller's own profile.
func (s *Server) getMe(c *gin.Context) {
	p, _ := authn.FromContext(c)
	prof, err := s.q.GetProfile(c.Request.Context(), p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.toMeResponse(prof, p.Staff))
}

// ---- editing -------------------------------------------------------------------

type profileInput struct {
	DisplayName string `json:"display_name"`
	Handle      string `json:"handle"` // required: everyone has one
	Bio         string `json:"bio"`
}

var handlePattern = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)

// reservedHandles cannot be chosen: they could pass for the platform itself
// or clash with page names.
var reservedHandles = map[string]bool{
	"a09f": true, "admin": true, "administrator": true, "root": true, "system": true,
	"staff": true, "team": true, "official": true, "support": true, "help": true,
	"moderator": true, "mod": true, "security": true, "abuse": true, "noreply": true,
	"api": true, "www": true, "mail": true, "email": true, "settings": true,
	"login": true, "logout": true, "signup": true, "workshops": true,
	"notifications": true, "terms": true, "privacy": true, "me": true, "you": true,
	"null": true, "undefined": true,
}

// clean normalises the input and returns a message for the first problem.
func (in *profileInput) clean() (field, msg string) {
	in.DisplayName = strings.Join(strings.Fields(in.DisplayName), " ")
	in.Handle = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(in.Handle), "@"))
	in.Bio = strings.TrimSpace(in.Bio)
	switch {
	case len([]rune(in.DisplayName)) > 50:
		return "display_name", "Your name can be at most 50 characters."
	case strings.ContainsFunc(in.DisplayName, unicode.IsControl):
		return "display_name", "Your name contains characters that cannot be shown."
	case in.Handle == "":
		return "handle", "Please choose a handle. It is how people find and mention you."
	case !handlePattern.MatchString(in.Handle):
		return "handle", "A handle is 3 to 30 characters: lowercase letters, numbers and underscores."
	case reservedHandles[in.Handle]:
		return "handle", "That handle is reserved. Please choose another."
	case strings.ContainsRune(in.Bio, 0):
		return "bio", "Your bio contains characters that cannot be stored."
	case len([]rune(in.Bio)) > 300:
		return "bio", "Your bio can be at most 300 characters."
	}
	return "", ""
}

// PATCH /v1/me: change your name, handle and bio. Every field is sent.
func (s *Server) updateMe(c *gin.Context) {
	p, _ := authn.FromContext(c)
	var in profileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if field, msg := in.clean(); msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_" + field, "field": field, "message": msg})
		return
	}
	ctx := c.Request.Context()
	cur, err := s.q.GetProfile(ctx, p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	changing := in.Handle != cur.Handle
	// The automatic user_xxxx handle can be swapped for a chosen one any time;
	// a chosen handle changes at most once in 30 days.
	automatic := isAutomaticHandle(cur.Handle)
	if changing {
		msg := ""
		if !automatic {
			msg = cooldownMessage(cur.HandleChangedAt, "handle")
		}
		if msg != "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_handle", "field": "handle", "message": msg})
			return
		}
		free, err := profileHandleFree(ctx, s.q, in.Handle, p.UserID)
		if err != nil {
			internalError(c, err)
			return
		}
		if !free {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "handle_taken", "field": "handle", "message": "@" + in.Handle + " is already taken. Please choose another."})
			return
		}
	}
	var prof store.Profile
	err = s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if changing {
			// The old handle keeps pointing here; one of your own old ones comes back.
			if err := q.AddProfileHandleHistory(ctx, store.AddProfileHandleHistoryParams{Handle: cur.Handle, UserID: p.UserID}); err != nil {
				return err
			}
			if err := q.DeleteProfileHandleHistory(ctx, store.DeleteProfileHandleHistoryParams{Handle: in.Handle, UserID: p.UserID}); err != nil {
				return err
			}
		}
		var err error
		prof, err = q.UpdateProfile(ctx, store.UpdateProfileParams{
			UserID:      p.UserID,
			DisplayName: in.DisplayName,
			NewHandle:   in.Handle,
			Bio:         in.Bio,
			CountChange: !automatic,
		})
		return err
	})
	if isUniqueViolation(err) {
		c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "handle_taken", "field": "handle", "message": "@" + in.Handle + " is already taken. Please choose another."})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.toMeResponse(prof, p.Staff))
}

// ---- public profile --------------------------------------------------------------

type publicProfileResponse struct {
	Handle      string             `json:"handle"`
	DisplayName string             `json:"display_name"`
	Bio         string             `json:"bio"`
	JoinedAt    time.Time          `json:"joined_at"`
	IsMe        bool               `json:"is_me"`
	AvatarURL   *string            `json:"avatar_url,omitempty"` // their profile photo (large)
	Workshops   []workshopResponse `json:"workshops"`
	// Reputation: counted where the viewer may look; badges from it; and
	// on one's own profile, the next badge on each track.
	Stats  profileStats `json:"stats"`
	Badges []badge      `json:"badges"`
	Next   []nextBadge  `json:"next,omitempty"`
	Follow *followState `json:"follow"`
}

// GET /v1/profiles/:handle: what anyone may see about a person. Never the
// email; only the workshops they own that the viewer may open.
func (s *Server) getPublicProfile(c *gin.Context) {
	ctx := c.Request.Context()
	handle := strings.ToLower(strings.TrimPrefix(c.Param("handle"), "@"))
	prof, err := s.q.GetProfileByHandle(ctx, handle)
	if errors.Is(err, pgx.ErrNoRows) {
		if current, err := s.q.MovedProfileHandle(ctx, handle); err == nil {
			movedJSON(c, "handle", current)
			return
		}
		apiError(c, http.StatusNotFound, "not_found", "There is no one with that handle.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	viewer, signedIn := authn.FromContext(c)
	rows, err := s.q.ListProfileWorkshops(ctx, store.ListProfileWorkshopsParams{UserID: prof.UserID, Viewer: viewer.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	out := publicProfileResponse{
		Handle:      handle,
		DisplayName: prof.DisplayName,
		Bio:         prof.Bio,
		JoinedAt:    prof.CreatedAt,
		IsMe:        signedIn && viewer.UserID == prof.UserID,
		Workshops:   make([]workshopResponse, 0, len(rows)),
	}
	if prof.AvatarKey.Valid {
		big, _ := s.avatarURLs(prof.AvatarKey.String)
		out.AvatarURL = &big
	}
	for _, w := range rows {
		resp := s.toWorkshopResponse(w, "")
		resp.Permissions = nil
		out.Workshops = append(out.Workshops, resp)
	}
	if out.Stats, err = s.profileStats(ctx, prof.UserID, viewer.UserID); err != nil {
		internalError(c, err)
		return
	}
	if out.Follow, err = s.followed(ctx, viewer.UserID, followOf{person: prof.UserID}); err != nil {
		internalError(c, err)
		return
	}
	var next []nextBadge
	out.Badges, next = badgesFor(out.Stats)
	if out.IsMe {
		out.Next = next
	}
	c.JSON(http.StatusOK, out)
}
