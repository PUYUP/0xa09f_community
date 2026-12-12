package httpapi

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// Handles: a workshop's (a09f.com/w/<handle>, letters, digits and hyphens)
// and a person's (a09f.com/u/<handle>, letters, digits and underscores).
// Either may change at most once in handleCooldown. A handle given up goes to
// a history table: it keeps pointing at its workshop or person (the old
// address redirects) and nobody else can take it.

const handleCooldown = 30 * 24 * time.Hour

var workshopHandlePattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,28}[a-z0-9])$`)

// cleanWorkshopHandle normalises a wanted workshop handle and says what is
// wrong with it, if anything.
func cleanWorkshopHandle(h string) (string, string) {
	h = strings.ToLower(strings.TrimSpace(h))
	switch {
	case !workshopHandlePattern.MatchString(h) || strings.Contains(h, "--"):
		return h, "A handle is 3 to 30 characters: lowercase letters, numbers and single hyphens, not at the start or end."
	case reservedHandles[h] || reservedWorkshopHandles[h]:
		return h, "That handle is reserved. Please choose another."
	}
	return h, ""
}

// reservedWorkshopHandles: on top of reservedHandles, words that would read
// as pages of the site.
var reservedWorkshopHandles = map[string]bool{
	"new": true, "discover": true, "edit": true, "w": true, "u": true, "shopping": true,
}

// changeAllowedAt is when a handle last changed at `changed` may change
// again (zero time: now).
func changeAllowedAt(changed pgtype.Timestamptz) time.Time {
	if !changed.Valid {
		return time.Time{}
	}
	return changed.Time.Add(handleCooldown)
}

// cooldownMessage tells when the handle may change again, or "" if it may now.
func cooldownMessage(changed pgtype.Timestamptz, what string) string {
	at := changeAllowedAt(changed)
	if at.IsZero() || !time.Now().Before(at) {
		return ""
	}
	return fmt.Sprintf("A %s can change once in 30 days. You can change it again on %s.", what, at.UTC().Format("2 January 2006"))
}

// workshopHandleFree: nobody has the handle, now or before, except `self`.
func workshopHandleFree(ctx context.Context, q *store.Queries, wanted string, self int64) (bool, error) {
	holder, err := q.WorkshopSlugHolder(ctx, wanted)
	if isNotFound(err) {
		return true, nil
	}
	return err == nil && holder == self, err
}

// profileHandleFree: nobody has the handle, now or before, except `self`.
func profileHandleFree(ctx context.Context, q *store.Queries, wanted string, self int64) (bool, error) {
	holder, err := q.ProfileHandleHolder(ctx, wanted)
	if isNotFound(err) {
		return true, nil
	}
	return err == nil && holder == self, err
}

// handleBase turns "Budi's Tube Lab" into "budis-tube-lab" (at most 30).
func handleBase(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r < 128 && (r >= 'a' && r <= 'z' || r >= '0' && r <= '9'):
			b.WriteRune(r)
			dash = false
		case r == ' ' || r == '-' || r == '_' || r == '.':
			if b.Len() > 0 && !dash {
				b.WriteByte('-')
				dash = true
			}
		}
		if b.Len() >= 30 {
			break
		}
	}
	base := strings.Trim(b.String(), "-")
	if len(base) > 30 {
		base = strings.Trim(base[:30], "-")
	}
	if len(base) < 3 || reservedHandles[base] || reservedWorkshopHandles[base] {
		base = "workshop"
	}
	return base
}

// suggestWorkshopHandle: the name's handle if free, else with -2 … -9, else
// with a short random suffix.
func suggestWorkshopHandle(ctx context.Context, q *store.Queries, name string) (string, error) {
	base := handleBase(name)
	try := func(h string) (bool, error) { return workshopHandleFree(ctx, q, h, 0) }
	if ok, err := try(base); ok || err != nil {
		return base, err
	}
	for i := 2; i <= 9; i++ {
		h := fmt.Sprintf("%s-%d", strings.Trim(trimTo(base, 28), "-"), i)
		if ok, err := try(h); ok || err != nil {
			return h, err
		}
	}
	for range 5 {
		h := strings.Trim(trimTo(base, 25), "-") + "-" + randomSuffix(4)
		if ok, err := try(h); ok || err != nil {
			return h, err
		}
	}
	return "", fmt.Errorf("no free handle for %q", name)
}

func trimTo(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func randomSuffix(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = slugAlphabet[int(b[i])%len(slugAlphabet)]
	}
	return string(b)
}

// GET /v1/workshop-handles/:handle?workshop=<slug>: may this handle be used
// (for a new workshop, or for the given one)? For the live check in forms.
func (s *Server) checkWorkshopHandle(c *gin.Context) {
	h, msg := cleanWorkshopHandle(c.Param("handle"))
	if msg != "" {
		c.JSON(http.StatusOK, gin.H{"handle": h, "available": false, "message": msg})
		return
	}
	ctx := c.Request.Context()
	var self int64
	if slug := c.Query("workshop"); slug != "" {
		if w, err := s.q.GetWorkshopBySlug(ctx, slug); err == nil {
			self = w.ID
		}
	}
	free, err := workshopHandleFree(ctx, s.q, h, self)
	if err != nil {
		internalError(c, err)
		return
	}
	if !free {
		c.JSON(http.StatusOK, gin.H{"handle": h, "available": false, "message": "That handle is taken. Please choose another."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"handle": h, "available": true})
}

// GET /v1/workshop-handles?name=Budi's Tube Lab: a free handle for a new
// workshop's name (the create form fills it in as the name is typed).
func (s *Server) suggestWorkshopHandleFor(c *gin.Context) {
	h, err := suggestWorkshopHandle(c.Request.Context(), s.q, c.Query("name"))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"handle": h})
}

// movedJSON answers an old handle: 404 (it is not here any more) with where
// it went, so pages can redirect.
func movedJSON(c *gin.Context, key, current string) {
	c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "moved", key: current, "message": "This has a new address."})
}
