package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/jobs"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

type invitationIDParam struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

// workshopData is the snapshot stored with workshop notifications.
func workshopData(w store.Workshop, extra ...string) map[string]string {
	d := map[string]string{"workshop_name": w.Name, "workshop_slug": w.Slug}
	for i := 0; i+1 < len(extra); i += 2 {
		d[extra[i]] = extra[i+1]
	}
	return d
}

// inTx runs fn in a transaction and commits if it returns nil.
func (s *Server) inTx(ctx context.Context, fn func(tx pgx.Tx, q *store.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx, s.q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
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

// errHandled marks an error whose response was already written.
type errHandled struct{}

func (errHandled) Error() string { return "handled" }

// POST /v1/workshops/:slug/invitations {"email": "...", "role": "member"}
// At most this many invitations per person per hour, across all workshops.
const (
	maxInvitesPerWindow = 20
	inviteWindow        = time.Hour
)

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
	// Every invitation sends an email to an address the inviter chooses, so
	// one person may only send so many: a09f must not become a spam relay.
	sent, err := s.q.CountInvitationsSentSince(c.Request.Context(), store.CountInvitationsSentSinceParams{
		InvitedBy: wc.user.UserID, CreatedAt: time.Now().Add(-inviteWindow),
	})
	if err != nil {
		internalError(c, err)
		return
	}
	if sent >= maxInvitesPerWindow {
		c.Header("Retry-After", "3600")
		apiError(c, http.StatusTooManyRequests, "too_many_invitations",
			fmt.Sprintf("You can send up to %d invitations an hour. Please try again later.", maxInvitesPerWindow))
		return
	}

	var inv store.WorkshopInvitation
	err = s.inTx(c.Request.Context(), func(tx pgx.Tx, q *store.Queries) error {
		ctx := c.Request.Context()
		member, err := q.IsMemberByEmail(ctx, store.IsMemberByEmailParams{WorkshopID: wc.w.ID, Email: email})
		if err != nil {
			return err
		}
		if member {
			apiError(c, http.StatusConflict, "already_member", "That person is already a member of this workshop.")
			return errHandled{}
		}
		if err := q.ExpireStaleInvitations(ctx, store.ExpireStaleInvitationsParams{WorkshopID: wc.w.ID, Email: email}); err != nil {
			return err
		}
		inv, err = q.CreateInvitation(ctx, store.CreateInvitationParams{
			WorkshopID: wc.w.ID, Email: email, Role: in.Role, InvitedBy: wc.user.UserID,
		})
		if isUniqueViolation(err) {
			apiError(c, http.StatusConflict, "already_invited", "That email already has a pending invitation. Cancel it first to send a new one.")
			return errHandled{}
		}
		if err != nil {
			return err
		}
		inviter, err := q.GetProfile(ctx, wc.user.UserID)
		if err != nil {
			return err
		}
		// The invitation email goes to members and non-members alike, through
		// the durable queue: it is sent if and only if the invitation is saved.
		if _, err := s.jobs.InsertTx(ctx, tx, invitationEmail(s.frontendURL, inviter, wc.w, inv), nil); err != nil {
			return err
		}
		// Existing members also see it in their notifications.
		invitee, err := q.GetProfileByEmail(ctx, email)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return s.notify.Add(ctx, tx, notify.Input{
			Recipient: invitee.UserID, Kind: notify.WorkshopInvited, Actor: wc.user.UserID,
			ItemID: wc.w.ID, SecondaryID: inv.ID, Data: workshopData(wc.w, "role", inv.Role),
		})
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"id": inv.ID, "email": inv.Email, "role": inv.Role, "created_at": inv.CreatedAt, "expires_at": inv.ExpiresAt,
	})
}

func invitationEmail(frontendURL string, inviter store.Profile, w store.Workshop, inv store.WorkshopInvitation) jobs.SendEmailArgs {
	who := "@" + inviter.Handle
	if inviter.DisplayName != "" {
		who = fmt.Sprintf("%s (@%s)", inviter.DisplayName, inviter.Handle)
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
	return jobs.SendEmailArgs{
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
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.RevokeInvitation(ctx, store.RevokeInvitationParams{ID: inv.ID, WorkshopID: wc.w.ID}); err != nil {
			return err
		}
		// The invitee's notification about it goes too.
		_, err := q.DeleteNotificationsBySecondary(ctx, store.DeleteNotificationsBySecondaryParams{
			Kind: notify.WorkshopInvited, SecondaryItemID: inv.ID,
		})
		return err
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type myInvitationResponse struct {
	ID              int64     `json:"id"`
	Role            string    `json:"role"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	WorkshopSlug    string    `json:"workshop_slug"`
	WorkshopName    string    `json:"workshop_name"`
	InvitedByHandle string    `json:"invited_by_handle"`
	InvitedByName   string    `json:"invited_by_name"`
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
		var w store.Workshop
		err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
			inv, err := q.GetMyInvitationForUpdate(ctx, store.GetMyInvitationForUpdateParams{ID: uri.ID, Email: strings.ToLower(p.Email)})
			if isNotFound(err) {
				apiError(c, http.StatusNotFound, "not_found", "This invitation was cancelled, has expired, or is for a different email.")
				return errHandled{}
			}
			if err != nil {
				return err
			}
			if w, err = q.GetWorkshopByID(ctx, inv.WorkshopID); err != nil {
				return err
			}

			status, kind := "declined", notify.WorkshopInvitationDeclined
			if accept {
				status, kind = "accepted", notify.WorkshopInvitationAccepted
				err := q.AddMember(ctx, store.AddMemberParams{
					WorkshopID: inv.WorkshopID, UserID: p.UserID, Role: inv.Role,
					InvitedBy: pgtype.Int8{Int64: inv.InvitedBy, Valid: true},
				})
				// Already a member (e.g. invited twice): accepting is a no-op.
				if err != nil && !isUniqueViolation(err) {
					return err
				}
			}
			if err := q.RespondToInvitation(ctx, store.RespondToInvitationParams{ID: inv.ID, Status: status}); err != nil {
				return err
			}
			// Answering clears the invitee's notification about it...
			if _, err := q.MarkNotificationsReadBySecondary(ctx, store.MarkNotificationsReadBySecondaryParams{
				RecipientID: p.UserID, Kind: notify.WorkshopInvited, SecondaryItemID: inv.ID,
			}); err != nil {
				return err
			}
			// ...and tells the person who sent it.
			return s.notify.Add(ctx, tx, notify.Input{
				Recipient: inv.InvitedBy, Kind: kind, Actor: p.UserID,
				ItemID: inv.WorkshopID, SecondaryID: p.UserID, Data: workshopData(w),
			})
		})
		if _, handled := err.(errHandled); handled {
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		if !accept {
			c.Status(http.StatusNoContent)
			return
		}
		c.JSON(http.StatusOK, gin.H{"workshop_slug": w.Slug})
	}
}
