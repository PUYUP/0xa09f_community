package httpapi

import (
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	mailer "a09f/api/internal/mail"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

type invitationIDParam struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

// GET /v1/workshops/:slug/invitations (admin+): pending invitations.
func (s *Server) listWorkshopInvitations(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.ManageMembers) {
		return
	}
	rows, err := s.q.ListWorkshopInvitations(c.Request.Context(), wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"invitations": rows})
}

// POST /v1/workshops/:slug/invitations {"email": "...", "role": "member"}
func (s *Server) inviteMember(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	var in struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if err := workshop.CanInvite(wc.role, workshop.Role(in.Role)); err != nil {
		policyError(c, err)
		return
	}
	addr, err := mail.ParseAddress(strings.TrimSpace(in.Email))
	if err != nil || !strings.Contains(addr.Address, ".") {
		apiError(c, http.StatusBadRequest, "invalid_email", "Please enter a valid email address.")
		return
	}
	email := strings.ToLower(addr.Address)
	if email == strings.ToLower(wc.user.Email) {
		apiError(c, http.StatusBadRequest, "invite_self", "You are already in this workshop.")
		return
	}

	ctx := c.Request.Context()
	member, err := s.q.IsMemberByEmail(ctx, store.IsMemberByEmailParams{WorkshopID: wc.w.ID, Email: email})
	if err != nil {
		internalError(c, err)
		return
	}
	if member {
		apiError(c, http.StatusConflict, "already_member", "That person is already a member of this workshop.")
		return
	}
	if err := s.q.ExpireStaleInvitations(ctx, store.ExpireStaleInvitationsParams{WorkshopID: wc.w.ID, Email: email}); err != nil {
		internalError(c, err)
		return
	}
	inv, err := s.q.CreateInvitation(ctx, store.CreateInvitationParams{
		WorkshopID: wc.w.ID, Email: email, Role: in.Role, InvitedBy: wc.user.UserID,
	})
	if isUniqueViolation(err) {
		apiError(c, http.StatusConflict, "already_invited", "That email already has a pending invitation. Cancel it first to send a new one.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}

	inviter, err := s.q.GetProfile(ctx, wc.user.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	s.mail.SendAsync(invitationEmail(s.frontendURL, inviter, wc.w, inv))
	c.JSON(http.StatusCreated, gin.H{
		"id": inv.ID, "email": inv.Email, "role": inv.Role, "created_at": inv.CreatedAt, "expires_at": inv.ExpiresAt,
	})
}

func invitationEmail(frontendURL string, inviter store.Profile, w store.Workshop, inv store.WorkshopInvitation) mailer.Message {
	who := inviter.Email
	if inviter.DisplayName != "" {
		who = fmt.Sprintf("%s (%s)", inviter.DisplayName, inviter.Email)
	}
	article := "a"
	if inv.Role == string(workshop.Admin) {
		article = "an"
	}
	body := fmt.Sprintf(`Hello,

%s invited you to join the workshop "%s" on a09f as %s %s.

To accept, sign in (or create an account) with this email address, %s, and open:

%s/workshops

The invitation is valid until %s.

If you were not expecting this, you can ignore this email.

a09f
`, who, w.Name, article, inv.Role, inv.Email, frontendURL, inv.ExpiresAt.UTC().Format("2 January 2006"))
	return mailer.Message{
		To:      inv.Email,
		Subject: fmt.Sprintf("[a09f] You're invited to join %s", w.Name),
		Body:    body,
	}
}

// DELETE /v1/workshops/:slug/invitations/:id (admin+): cancel an invitation.
func (s *Server) revokeInvitation(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	var uri invitationIDParam
	if c.ShouldBindUri(&uri) != nil {
		apiError(c, http.StatusBadRequest, "invalid", "Invalid invitation id.")
		return
	}
	ctx := c.Request.Context()
	inv, err := s.q.GetPendingInvitation(ctx, store.GetPendingInvitationParams{ID: uri.ID, WorkshopID: wc.w.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "That invitation is no longer pending.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	// Cancelling follows the inviting rules: admins cannot cancel admin invites.
	if err := workshop.CanInvite(wc.role, workshop.Role(inv.Role)); err != nil {
		policyError(c, err)
		return
	}
	if _, err := s.q.RevokeInvitation(ctx, store.RevokeInvitationParams{ID: inv.ID, WorkshopID: wc.w.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type myInvitationResponse struct {
	ID             int64     `json:"id"`
	Role           string    `json:"role"`
	CreatedAt      time.Time `json:"created_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	WorkshopSlug   string    `json:"workshop_slug"`
	WorkshopName   string    `json:"workshop_name"`
	InvitedByEmail string    `json:"invited_by_email"`
	InvitedByName  string    `json:"invited_by_name"`
}

// GET /v1/invitations: invitations addressed to the caller's email.
func (s *Server) listMyInvitations(c *gin.Context) {
	p, _ := authn.FromContext(c)
	rows, err := s.q.ListMyInvitations(c.Request.Context(), strings.ToLower(p.Email))
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]myInvitationResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, myInvitationResponse(r))
	}
	c.JSON(http.StatusOK, gin.H{"invitations": out})
}

// POST /v1/invitations/:id/accept and /decline. Only the invited email can
// respond, which is why no secret token is needed in the email link.
func (s *Server) respondToInvitation(accept bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		p, _ := authn.FromContext(c)
		var uri invitationIDParam
		if c.ShouldBindUri(&uri) != nil {
			apiError(c, http.StatusBadRequest, "invalid", "Invalid invitation id.")
			return
		}
		ctx := c.Request.Context()
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			internalError(c, err)
			return
		}
		defer tx.Rollback(ctx)
		q := s.q.WithTx(tx)

		inv, err := q.GetMyInvitationForUpdate(ctx, store.GetMyInvitationForUpdateParams{ID: uri.ID, Email: strings.ToLower(p.Email)})
		if isNotFound(err) {
			apiError(c, http.StatusNotFound, "not_found", "This invitation was cancelled, has expired, or is for a different email.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}

		status := "declined"
		if accept {
			status = "accepted"
			err := q.AddMember(ctx, store.AddMemberParams{
				WorkshopID: inv.WorkshopID, UserID: p.UserID, Role: inv.Role,
				InvitedBy: pgtype.Int8{Int64: inv.InvitedBy, Valid: true},
			})
			// Already a member (e.g. invited twice): accepting is a no-op.
			if err != nil && !isUniqueViolation(err) {
				internalError(c, err)
				return
			}
		}
		if err := q.RespondToInvitation(ctx, store.RespondToInvitationParams{ID: inv.ID, Status: status}); err != nil {
			internalError(c, err)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			internalError(c, err)
			return
		}
		if !accept {
			c.Status(http.StatusNoContent)
			return
		}
		// Tell the client where to go next.
		ws, err := s.q.ListMyWorkshops(ctx, p.UserID)
		if err != nil {
			internalError(c, err)
			return
		}
		for _, w := range ws {
			if w.ID == inv.WorkshopID {
				c.JSON(http.StatusOK, gin.H{"workshop_slug": w.Slug})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{})
	}
}
