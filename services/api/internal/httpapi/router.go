// Package httpapi is the versioned JSON API (/v1). The SvelteKit server is
// just one client of it; the Flutter app will be another. Business rules live
// here, never in the frontends.
package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"a09f/api/internal/authn"
	"a09f/api/internal/mail"
	"a09f/api/internal/store"
)

type Server struct {
	pool        *pgxpool.Pool
	q           *store.Queries
	verifier    *authn.Verifier
	mail        *mail.Sender
	frontendURL string
	profiles    profileCache
}

func New(pool *pgxpool.Pool, verifier *authn.Verifier, sender *mail.Sender, frontendURL string) *Server {
	return &Server{pool: pool, q: store.New(pool), verifier: verifier, mail: sender, frontendURL: frontendURL}
}

func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.HandleMethodNotAllowed = true

	r.GET("/healthz", s.healthz)

	v1 := r.Group("/v1", s.verifier.Optional(), s.ensureProfile())

	// Readable without signing in when a workshop is public.
	v1.GET("/workshops/:slug", s.getWorkshop)

	authed := v1.Group("", authn.Required())
	authed.GET("/me", s.getMe)

	authed.GET("/workshops", s.listMyWorkshops)
	authed.POST("/workshops", s.createWorkshop)
	authed.PATCH("/workshops/:slug", s.updateWorkshop)
	authed.DELETE("/workshops/:slug", s.deleteWorkshop)
	authed.POST("/workshops/:slug/transfer", s.transferOwnership)

	authed.GET("/workshops/:slug/members", s.listMembers)
	authed.PATCH("/workshops/:slug/members/:user_id", s.changeMemberRole)
	authed.DELETE("/workshops/:slug/members/:user_id", s.removeMember)

	authed.GET("/workshops/:slug/invitations", s.listWorkshopInvitations)
	authed.POST("/workshops/:slug/invitations", s.inviteMember)
	authed.DELETE("/workshops/:slug/invitations/:id", s.revokeInvitation)

	authed.GET("/invitations", s.listMyInvitations)
	authed.POST("/invitations/:id/accept", s.respondToInvitation(true))
	authed.POST("/invitations/:id/decline", s.respondToInvitation(false))

	return r
}

func (s *Server) healthz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
