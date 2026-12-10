package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
)

type meResponse struct {
	UserID      int64     `json:"user_id"`
	Email       string    `json:"email"`
	Handle      *string   `json:"handle"`
	DisplayName string    `json:"display_name"`
	Bio         string    `json:"bio"`
	Staff       bool      `json:"staff"`
	CreatedAt   time.Time `json:"created_at"`
}

// GET /v1/me: the caller's own profile, created on first call.
func (s *Server) getMe(c *gin.Context) {
	p, _ := authn.FromContext(c)
	prof, err := s.q.TouchProfile(c.Request.Context(), p.UserID)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}
	var handle *string
	if prof.Handle.Valid {
		handle = &prof.Handle.String
	}
	c.JSON(http.StatusOK, meResponse{
		UserID:      prof.UserID,
		Email:       p.Email,
		Handle:      handle,
		DisplayName: prof.DisplayName,
		Bio:         prof.Bio,
		Staff:       p.Staff,
		CreatedAt:   prof.CreatedAt,
	})
}
