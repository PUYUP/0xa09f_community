package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"a09f/api/internal/workshop"
)

// apiError is the one error shape every endpoint returns:
//
//	{"error": "machine_code", "message": "Human readable sentence."}
func apiError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": code, "message": message})
}

func internalError(c *gin.Context, err error) {
	if msg := fieldRefused(err); msg != "" { // not a fault: electronics and vehicles kept apart
		apiError(c, http.StatusBadRequest, "field_mismatch", msg)
		return
	}
	slog.Error("request failed", "path", c.FullPath(), "err", err)
	apiError(c, http.StatusInternalServerError, "internal", "Something went wrong on our side. Please try again.")
}

// policyError maps workshop.Can* errors to HTTP responses.
func policyError(c *gin.Context, err error) {
	code := "forbidden"
	switch {
	case errors.Is(err, workshop.ErrInvalidRole):
		apiError(c, http.StatusBadRequest, "invalid_role", err.Error())
		return
	case errors.Is(err, workshop.ErrOwnerRole):
		code = "owner_role"
	case errors.Is(err, workshop.ErrOutranked):
		code = "outranked"
	case errors.Is(err, workshop.ErrOwnerLeaving):
		code = "owner_leaving"
	}
	apiError(c, http.StatusForbidden, code, capitalize(err.Error())+".")
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func isNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
