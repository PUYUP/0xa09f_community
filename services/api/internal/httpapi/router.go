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
	"a09f/api/internal/store"
)

type Server struct {
	pool     *pgxpool.Pool
	q        *store.Queries
	verifier *authn.Verifier
}

func New(pool *pgxpool.Pool, verifier *authn.Verifier) *Server {
	return &Server{pool: pool, q: store.New(pool), verifier: verifier}
}

func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.HandleMethodNotAllowed = true

	r.GET("/healthz", s.healthz)

	v1 := r.Group("/v1", s.verifier.Optional())
	{
		authed := v1.Group("", authn.Required())
		authed.GET("/me", s.getMe)
	}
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
