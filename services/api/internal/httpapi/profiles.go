package httpapi

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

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

func (s *Server) upsertProfile(ctx context.Context, p authn.Principal) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)

	inserted, err := q.EnsureProfile(ctx, store.EnsureProfileParams{UserID: p.UserID, Email: strings.ToLower(p.Email)})
	if err != nil {
		return err
	}
	if inserted {
		if _, err := createWorkshop(ctx, q, p.UserID, "My workshop", "", workshop.Private); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

type meResponse struct {
	UserID      int64     `json:"user_id"`
	Email       string    `json:"email"`
	Handle      *string   `json:"handle"`
	DisplayName string    `json:"display_name"`
	Bio         string    `json:"bio"`
	Staff       bool      `json:"staff"`
	CreatedAt   time.Time `json:"created_at"`
}

// GET /v1/me: the caller's own profile.
func (s *Server) getMe(c *gin.Context) {
	p, _ := authn.FromContext(c)
	prof, err := s.q.GetProfile(c.Request.Context(), p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	var handle *string
	if prof.Handle.Valid {
		handle = &prof.Handle.String
	}
	c.JSON(http.StatusOK, meResponse{
		UserID:      prof.UserID,
		Email:       prof.Email,
		Handle:      handle,
		DisplayName: prof.DisplayName,
		Bio:         prof.Bio,
		Staff:       p.Staff,
		CreatedAt:   prof.CreatedAt,
	})
}
