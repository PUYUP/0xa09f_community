package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

type workshopResponse struct {
	Slug        string            `json:"slug"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Visibility  string            `json:"visibility"`
	CreatedAt   time.Time         `json:"created_at"`
	MyRole      *string           `json:"my_role"`     // null when the caller is not a member
	Permissions []workshop.Action `json:"permissions"` // what the caller may do here
	MemberCount *int32            `json:"member_count,omitempty"`
	ToBuyCount  *int32            `json:"to_buy_count,omitempty"` // parts on the shopping list (members)
	// Quick logs not assigned yet (anyone's) and one's own drafts on its items (members).
	UnfinishedCount *int32 `json:"unfinished_count,omitempty"`
	HandedOverCount *int32 `json:"handed_over_count,omitempty"` // items that went to another workshop, or are on offer
	// Invoices, and those not paid yet (members): for its menu.
	InvoiceCount *int32  `json:"invoice_count,omitempty"`
	UnpaidCount  *int32  `json:"unpaid_count,omitempty"`
	LogoURL      *string `json:"logo_url"` // null: show the initials badge
	// ...estimates, and those not answered yet.
	EstimateCount     *int32 `json:"estimate_count,omitempty"`
	OpenEstimateCount *int32 `json:"open_estimate_count,omitempty"`
	// Only for people who manage members (admins and the owner).
	PendingInvitations *int32 `json:"pending_invitations,omitempty"`
	// Who owns it, shown as "by ..." so workshops with the same name can be
	// told apart: their name, else @handle. Never their email.
	OwnerName string `json:"owner_name,omitempty"`
	// Links "by ..." to /u/{handle}.
	OwnerHandle string `json:"owner_handle,omitempty"`
	// The kinds of service it offers (calibration, repair, ...), each once;
	// only on a single workshop.
	ServiceCategories []string `json:"service_categories,omitempty"`
	// When its handle may change again (absent: now); for its settings.
	HandleChangeAvailableAt *time.Time `json:"handle_change_available_at,omitempty"`
	// Members: the currency of its parts' prices ("" absent: none chosen yet).
	Currency string `json:"currency,omitempty"`
	// What it works on: electronics, vehicle or both (see fields.go).
	Fields []string `json:"fields"`
	// Visitors see the parts fitted in its logbooks (never stock or prices),
	// and how long the work took.
	ShowParts bool `json:"show_parts"`
	ShowHours bool `json:"show_hours"`
	// Its story is made up (set by who runs a09f): it says so, and is in no
	// model page and not for search engines.
	Demo bool `json:"demo,omitempty"`
	// How many follow it, and whether the viewer does (a single workshop).
	Follow *followState `json:"follow,omitempty"`
}

func (s *Server) toWorkshopResponse(w store.Workshop, role workshop.Role) workshopResponse {
	r := workshopResponse{
		Slug:        w.Slug,
		Name:        w.Name,
		Description: w.Description,
		Visibility:  w.Visibility,
		CreatedAt:   w.CreatedAt,
		Permissions: role.Permissions(),
		Fields:      w.Fields,
		ShowParts:   w.ShowParts,
		Demo:        w.Demo,
		ShowHours:   w.ShowHours,
	}
	if role.Valid() {
		name := string(role)
		r.MyRole = &name
		r.Currency = w.Currency.String
	}
	if w.LogoKey.Valid {
		url := s.store.URL(w.LogoKey.String)
		r.LogoURL = &url
	}
	if at := changeAllowedAt(w.SlugChangedAt); time.Now().Before(at) {
		r.HandleChangeAvailableAt = &at
	}
	return r
}

// workshopCtx is a loaded workshop plus the caller's role in it ("" if none).
type workshopCtx struct {
	w    store.Workshop
	role workshop.Role
	user authn.Principal
}

// loadWorkshop resolves :slug and the caller's role. Workshops the caller may
// not see answer 404, so their existence is not revealed.
func (s *Server) loadWorkshop(c *gin.Context) (workshopCtx, bool) {
	ctx := c.Request.Context()
	w, err := s.q.GetWorkshopBySlug(ctx, c.Param("slug"))
	if isNotFound(err) {
		// An old handle: say where it went (to those who may see the workshop).
		if current, err := s.q.MovedWorkshopSlug(ctx, c.Param("slug")); err == nil {
			if now, err := s.q.GetWorkshopBySlug(ctx, current); err == nil && s.mayView(c, now) {
				movedJSON(c, "slug", current)
				return workshopCtx{}, false
			}
		}
		apiError(c, http.StatusNotFound, "not_found", "Workshop not found.")
		return workshopCtx{}, false
	}
	if err != nil {
		internalError(c, err)
		return workshopCtx{}, false
	}
	p, signedIn := authn.FromContext(c)
	var role workshop.Role
	if signedIn {
		r, err := s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return workshopCtx{}, false
		}
		role = workshop.Role(r)
	}
	if !workshop.CanView(workshop.Visibility(w.Visibility), role, signedIn) {
		apiError(c, http.StatusNotFound, "not_found", "Workshop not found.")
		return workshopCtx{}, false
	}
	return workshopCtx{w: w, role: role, user: p}, true
}

// mayView: the caller may see the workshop (as loadWorkshop decides).
func (s *Server) mayView(c *gin.Context, w store.Workshop) bool {
	p, signedIn := authn.FromContext(c)
	var role workshop.Role
	if signedIn {
		r, err := s.q.GetMemberRole(c.Request.Context(), store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
		if err != nil && !isNotFound(err) {
			return false
		}
		role = workshop.Role(r)
	}
	return workshop.CanView(workshop.Visibility(w.Visibility), role, signedIn)
}

// require stops the request unless the caller's role allows the action.
func require(c *gin.Context, wc workshopCtx, a workshop.Action) bool {
	if wc.role.Can(a) {
		return true
	}
	apiError(c, http.StatusForbidden, "forbidden", "You do not have permission to do that.")
	return false
}

// ---- input -------------------------------------------------------------------

type workshopInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Visibility  string `json:"visibility"`
	// Its handle (a09f.com/w/<slug>): optional when creating (one is made
	// from the name), changed in its settings at most once in 30 days.
	Slug string `json:"slug"`
	// The currency new prices of its parts are in (prices already recorded
	// keep theirs); in its settings.
	Currency string `json:"currency"`
	// electronics, vehicle or both; absent when creating: electronics.
	Fields []string `json:"fields"`
	// Whether visitors see the parts fitted, and the hours; in its settings
	// (new ones: yes).
	ShowParts bool `json:"show_parts"`
	ShowHours bool `json:"show_hours"`
}

func (in *workshopInput) clean() (msg string) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	if in.Visibility == "" {
		in.Visibility = string(workshop.Private)
	}
	switch {
	case strings.ContainsRune(in.Name, 0) || strings.ContainsRune(in.Description, 0):
		return "The name or description contains characters that cannot be stored."
	case in.Name == "":
		return "Please give the workshop a name."
	case len([]rune(in.Name)) > 80:
		return "The name can be at most 80 characters."
	case len([]rune(in.Description)) > 2000:
		return "The description can be at most 2000 characters."
	case !workshop.Visibility(in.Visibility).Valid():
		return "Visibility must be private, members or public."
	}
	if in.Currency != "" {
		cur, ok := cleanCurrency(in.Currency)
		if !ok {
			return "Choose a currency."
		}
		in.Currency = cur
	}
	if in.Fields == nil {
		in.Fields = []string{fieldElectronics}
	}
	if in.Fields, msg = cleanFields(in.Fields); msg != "" {
		return msg
	}
	return ""
}

// ---- slugs -------------------------------------------------------------------

const slugAlphabet = "abcdefghijkmnpqrstuvwxyz23456789" // no look-alikes (l, 1, o, 0)

// createWorkshop inserts the workshop and makes `owner` its owner. Run it in
// a transaction (the caller commits).
// handle "" makes one from the name.
func createWorkshop(ctx context.Context, q *store.Queries, owner int64, name, description string, v workshop.Visibility, handle string, fields []string) (store.Workshop, error) {
	var w store.Workshop
	var err error
	if handle == "" {
		if handle, err = suggestWorkshopHandle(ctx, q, name); err != nil {
			return w, err
		}
	}
	w, err = q.CreateWorkshop(ctx, store.CreateWorkshopParams{
		Slug: handle, Name: name, Description: description, Visibility: string(v), CreatedBy: owner, Fields: fields,
	})
	if err != nil {
		return w, err
	}
	err = q.AddMember(ctx, store.AddMemberParams{
		WorkshopID: w.ID, UserID: owner, Role: string(workshop.Owner), InvitedBy: pgtype.Int8{},
	})
	return w, err
}

// ---- handlers ----------------------------------------------------------------

// GET /v1/workshops: the caller's workshops.
func (s *Server) listMyWorkshops(c *gin.Context) {
	p, _ := authn.FromContext(c)
	// ?q= searches names and descriptions (see searchQuery).
	rows, err := s.q.ListMyWorkshops(c.Request.Context(), store.ListMyWorkshopsParams{UserID: p.UserID, Query: searchQuery(c.Query("q"))})
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]workshopResponse, 0, len(rows))
	for _, r := range rows {
		resp := s.toWorkshopResponse(store.Workshop{
			Slug: r.Slug, Name: r.Name, Description: r.Description, Visibility: r.Visibility, CreatedAt: r.CreatedAt,
			LogoKey: r.LogoKey, Fields: r.Fields,
		}, workshop.Role(r.Role))
		count := r.MemberCount
		resp.MemberCount = &count
		resp.OwnerName = notify.DisplayName(r.OwnerDisplayName, r.OwnerHandle)
		resp.OwnerHandle = r.OwnerHandle
		out = append(out, resp)
	}
	c.JSON(http.StatusOK, gin.H{"workshops": out})
}

// POST /v1/workshops
func (s *Server) createWorkshop(c *gin.Context) {
	p, _ := authn.FromContext(c)
	var in workshopInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	if in.Slug != "" {
		h, msg := cleanWorkshopHandle(in.Slug)
		if msg != "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_slug", "field": "slug", "message": msg})
			return
		}
		in.Slug = h
		if free, err := workshopHandleFree(ctx, s.q, h, 0); err != nil || !free {
			if err != nil {
				internalError(c, err)
				return
			}
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "slug_taken", "field": "slug", "message": "That handle is taken. Please choose another."})
			return
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	w, err := createWorkshop(ctx, s.q.WithTx(tx), p.UserID, in.Name, in.Description, workshop.Visibility(in.Visibility), in.Slug, in.Fields)
	if err == nil {
		err = tx.Commit(ctx)
	}
	if isUniqueViolation(err) {
		c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "slug_taken", "field": "slug", "message": "That handle is taken. Please choose another."})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, s.toWorkshopResponse(w, workshop.Owner))
}

// GET /v1/workshops/:slug
func (s *Server) getWorkshop(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	resp := s.toWorkshopResponse(wc.w, wc.role)
	switch owner, err := s.q.GetWorkshopOwnerName(c.Request.Context(), wc.w.ID); {
	case err == nil:
		resp.OwnerName = notify.DisplayName(owner.DisplayName, owner.Handle)
		resp.OwnerHandle = owner.Handle
	case !errors.Is(err, pgx.ErrNoRows):
		internalError(c, err)
		return
	}
	cats, err := s.q.WorkshopServiceCategories(c.Request.Context(), wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	resp.ServiceCategories = cats
	if resp.Follow, err = s.followed(c.Request.Context(), wc.user.UserID, followOf{workshop: wc.w.ID}); err != nil {
		internalError(c, err)
		return
	}
	if wc.role.Valid() { // shown on the People tab
		n, err := s.q.CountMembers(c.Request.Context(), wc.w.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.MemberCount = &n
		// The shopping list's length, for its place in the workshop's menu.
		items, err := s.q.ShoppingList(c.Request.Context(), pgtype.Int8{Int64: wc.w.ID, Valid: true})
		if err != nil {
			internalError(c, err)
			return
		}
		toBuy := int32(len(items))
		resp.ToBuyCount = &toBuy
		unfinished, err := s.q.CountUnfinished(c.Request.Context(), store.CountUnfinishedParams{WorkshopID: pgInt8(wc.w.ID), AuthorID: wc.user.UserID})
		if err != nil {
			internalError(c, err)
			return
		}
		resp.UnfinishedCount = &unfinished
		handed, err := s.q.CountWorkshopHandovers(c.Request.Context(), wc.w.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.HandedOverCount = &handed
		invoices, err := s.q.CountInvoices(c.Request.Context(), wc.w.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		estimates, err := s.q.CountEstimates(c.Request.Context(), wc.w.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.InvoiceCount, resp.UnpaidCount, resp.EstimateCount, resp.OpenEstimateCount = &invoices.Invoices, &invoices.Unpaid, &estimates.Estimates, &estimates.Open
	}
	if wc.role.Can(workshop.ManageMembers) {
		n, err := s.q.CountPendingInvitations(c.Request.Context(), wc.w.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		resp.PendingInvitations = &n
	}
	// Opening a workshop clears the member's notifications about it
	// (bp_notifications_mark_notifications_by_item_id).
	if wc.role.Valid() {
		if _, err := s.q.MarkNotificationsReadByItem(c.Request.Context(), store.MarkNotificationsReadByItemParams{
			RecipientID: wc.user.UserID, ItemID: wc.w.ID, Kinds: workshopVisitClears,
		}); err != nil {
			internalError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, resp)
}

// Notification kinds that opening the workshop counts as having seen.
var workshopVisitClears = []string{
	notify.WorkshopInvitationAccepted, notify.WorkshopInvitationDeclined,
	notify.WorkshopRoleChanged, notify.WorkshopOwnershipTransferred, notify.WorkshopMemberLeft,
}

// PATCH /v1/workshops/:slug (admin+)
func (s *Server) updateWorkshop(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.EditSettings) {
		return
	}
	in := workshopInput{Name: wc.w.Name, Description: wc.w.Description, Visibility: wc.w.Visibility, Currency: wc.w.Currency.String, Fields: slices.Clone(wc.w.Fields), ShowParts: wc.w.ShowParts, ShowHours: wc.w.ShowHours}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	// It stops working in a field only once nothing of that field is left in it.
	if left, err := droppedField(ctx, s.q, wc.w.ID, wc.w.Fields, in.Fields); err != nil {
		internalError(c, err)
		return
	} else if left != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "field_in_use", "field": "fields",
			"message": "This workshop still has " + left + ". Mark them differently or remove them first."})
		return
	}
	// A new handle: at most once in 30 days, never one someone else has had.
	newHandle := ""
	if in.Slug != "" && in.Slug != wc.w.Slug {
		h, msg := cleanWorkshopHandle(in.Slug)
		if msg == "" {
			msg = cooldownMessage(wc.w.SlugChangedAt, "workshop's handle")
		}
		if msg != "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_slug", "field": "slug", "message": msg})
			return
		}
		free, err := workshopHandleFree(ctx, s.q, h, wc.w.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		if !free {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "slug_taken", "field": "slug", "message": "That handle is taken. Please choose another."})
			return
		}
		newHandle = h
	}
	var w store.Workshop
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		var err error
		if w, err = q.UpdateWorkshop(ctx, store.UpdateWorkshopParams{
			ID: wc.w.ID, Name: in.Name, Description: in.Description, Visibility: in.Visibility,
			Currency: pgtype.Text{String: in.Currency, Valid: in.Currency != ""}, Fields: in.Fields, ShowParts: in.ShowParts, ShowHours: in.ShowHours,
		}); err != nil {
			return err
		}
		if newHandle == "" {
			return nil
		}
		// The old handle keeps pointing here; one of its own old ones comes back.
		if err := q.AddWorkshopSlugHistory(ctx, store.AddWorkshopSlugHistoryParams{Slug: wc.w.Slug, WorkshopID: wc.w.ID}); err != nil {
			return err
		}
		if err := q.DeleteWorkshopSlugHistory(ctx, store.DeleteWorkshopSlugHistoryParams{Slug: newHandle, WorkshopID: wc.w.ID}); err != nil {
			return err
		}
		w, err = q.SetWorkshopSlug(ctx, store.SetWorkshopSlugParams{ID: wc.w.ID, Slug: newHandle})
		return err
	})
	if isUniqueViolation(err) {
		c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "slug_taken", "field": "slug", "message": "That handle is taken. Please choose another."})
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, s.toWorkshopResponse(w, wc.role))
}

// DELETE /v1/workshops/:slug (owner). Body must repeat the name to confirm.
//
// Community content rule: this removes the workshop, its memberships and
// invitations only. Content made in the workshop references it with
// ON DELETE SET NULL and stays on a09f (enforced by
// db/migrations/rules_test.go; explained to members in /terms).
func (s *Server) deleteWorkshop(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.DeleteWorkshop) {
		return
	}
	var in struct {
		ConfirmName string `json:"confirm_name"`
	}
	_ = c.ShouldBindJSON(&in)
	if strings.TrimSpace(in.ConfirmName) != wc.w.Name {
		apiError(c, http.StatusBadRequest, "confirm_name", "Type the workshop name exactly to confirm.")
		return
	}
	ctx := c.Request.Context()
	var receiptFiles []store.ListReceiptFileKeysOfWorkshopRow
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		var err error
		if receiptFiles, err = q.ListReceiptFileKeysOfWorkshop(ctx, wc.w.ID); err != nil {
			return err
		}
		// Tell everyone else first, while the member list still exists.
		members, err := q.ListMembers(ctx, wc.w.ID)
		if err != nil {
			return err
		}
		for _, m := range members {
			if err := s.notify.Add(ctx, tx, notify.Input{
				Recipient: m.UserID, Kind: notify.WorkshopDeleted, Actor: wc.user.UserID,
				ItemID: wc.w.ID, Data: workshopData(wc.w),
			}); err != nil {
				return err
			}
		}
		return q.DeleteWorkshop(ctx, wc.w.ID)
	})
	if err != nil {
		internalError(c, err)
		return
	}
	// The logo and the receipts belong to the workshop itself (not community content).
	for _, f := range receiptFiles {
		s.deleteReceiptFile(f.Key, f.ThumbKey)
	}
	if wc.w.LogoKey.Valid {
		s.deleteQuietly(wc.w.LogoKey.String)
	}
	c.Status(http.StatusNoContent)
}

// ---- members -------------------------------------------------------------------

type memberResponse struct {
	UserID      int64     `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Handle      string    `json:"handle"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
	IsMe        bool      `json:"is_me"`
	AvatarURL   *string   `json:"avatar_url,omitempty"` // their profile photo (small)
}

// GET /v1/workshops/:slug/members (members only; names and handles, never emails)
func (s *Server) listMembers(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	if !wc.role.Valid() {
		apiError(c, http.StatusForbidden, "forbidden", "Only members can see who else is in this workshop.")
		return
	}
	rows, err := s.q.ListMembers(c.Request.Context(), wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]memberResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, memberResponse{
			UserID: r.UserID, DisplayName: r.DisplayName, Handle: r.Handle,
			Role: r.Role, JoinedAt: r.JoinedAt, IsMe: r.UserID == wc.user.UserID,
		})
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"members": out})
}

type userIDParam struct {
	UserID int64 `uri:"user_id" binding:"required,min=1"`
}

// lockRoles locks the membership rows of the given people (in user_id order)
// and returns their roles as they are now. Role changes, removals and
// transfers decide on these, inside their transaction, so two of them racing
// cannot act on a role that has just changed (e.g. leave a workshop without
// an owner). People who are not members are absent from the map.
func lockRoles(ctx context.Context, q *store.Queries, workshopID int64, userIDs ...int64) (map[int64]workshop.Role, error) {
	rows, err := q.LockMemberRoles(ctx, store.LockMemberRolesParams{WorkshopID: workshopID, UserIds: userIDs})
	if err != nil {
		return nil, err
	}
	roles := make(map[int64]workshop.Role, len(rows))
	for _, r := range rows {
		roles[r.UserID] = workshop.Role(r.Role)
	}
	return roles, nil
}

// PATCH /v1/workshops/:slug/members/:user_id {"role": "..."}
func (s *Server) changeMemberRole(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	var uri userIDParam
	var in struct {
		Role string `json:"role"`
	}
	if c.ShouldBindUri(&uri) != nil || c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid", "Send the new role as JSON.")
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

	roles, err := lockRoles(ctx, q, wc.w.ID, wc.user.UserID, uri.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	target, isMember := roles[uri.UserID]
	if !isMember {
		apiError(c, http.StatusNotFound, "not_member", "That person is not a member of this workshop.")
		return
	}
	if err := workshop.CanChangeRole(roles[wc.user.UserID], target, workshop.Role(in.Role)); err != nil {
		policyError(c, err)
		return
	}
	if err := q.SetMemberRole(ctx, store.SetMemberRoleParams{WorkshopID: wc.w.ID, UserID: uri.UserID, Role: in.Role}); err != nil {
		internalError(c, err)
		return
	}
	if err := s.notify.Add(ctx, tx, notify.Input{
		Recipient: uri.UserID, Kind: notify.WorkshopRoleChanged, Actor: wc.user.UserID,
		ItemID: wc.w.ID, Data: workshopData(wc.w, "role", in.Role),
	}); err != nil {
		internalError(c, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/workshops/:slug/members/:user_id: remove someone, or leave
// when :user_id is the caller.
func (s *Server) removeMember(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	var uri userIDParam
	if c.ShouldBindUri(&uri) != nil {
		apiError(c, http.StatusBadRequest, "invalid", "Invalid member id.")
		return
	}
	ctx := c.Request.Context()
	self := uri.UserID == wc.user.UserID
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		roles, err := lockRoles(ctx, q, wc.w.ID, wc.user.UserID, uri.UserID)
		if err != nil {
			return err
		}
		target, isMember := roles[uri.UserID]
		if !isMember {
			apiError(c, http.StatusNotFound, "not_member", "That person is not a member of this workshop.")
			return errHandled{}
		}
		if err := workshop.CanRemove(roles[wc.user.UserID], target, self); err != nil {
			policyError(c, err)
			return errHandled{}
		}
		if _, err := q.RemoveMember(ctx, store.RemoveMemberParams{WorkshopID: wc.w.ID, UserID: uri.UserID}); err != nil {
			return err
		}
		if self {
			// Leaving: tell the owner. Content the member made stays.
			owner, err := q.GetWorkshopOwner(ctx, wc.w.ID)
			if err != nil {
				return err
			}
			return s.notify.Add(ctx, tx, notify.Input{
				Recipient: owner, Kind: notify.WorkshopMemberLeft, Actor: wc.user.UserID,
				ItemID: wc.w.ID, SecondaryID: wc.user.UserID, Data: workshopData(wc.w),
			})
		}
		return s.notify.Add(ctx, tx, notify.Input{
			Recipient: uri.UserID, Kind: notify.WorkshopRemoved, Actor: wc.user.UserID,
			ItemID: wc.w.ID, Data: workshopData(wc.w),
		})
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /v1/workshops/:slug/transfer {"user_id": n} (owner). The old owner
// becomes an admin.
func (s *Server) transferOwnership(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok || !require(c, wc, workshop.TransferOwner) {
		return
	}
	var in struct {
		UserID int64 `json:"user_id"`
	}
	if c.ShouldBindJSON(&in) != nil || in.UserID <= 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Choose the member who will become the owner.")
		return
	}
	if in.UserID == wc.user.UserID {
		apiError(c, http.StatusBadRequest, "invalid", "You already own this workshop.")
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
	roles, err := lockRoles(ctx, q, wc.w.ID, wc.user.UserID, in.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	if roles[wc.user.UserID] != workshop.Owner { // ownership moved meanwhile
		apiError(c, http.StatusForbidden, "forbidden", "You do not have permission to do that.")
		return
	}
	if _, isMember := roles[in.UserID]; !isMember {
		apiError(c, http.StatusNotFound, "not_member", "Ownership can only go to a current member.")
		return
	}
	// Demote first: the one-owner index forbids two owners even briefly.
	err = q.SetMemberRole(ctx, store.SetMemberRoleParams{WorkshopID: wc.w.ID, UserID: wc.user.UserID, Role: string(workshop.Admin)})
	if err == nil {
		err = q.SetMemberRole(ctx, store.SetMemberRoleParams{WorkshopID: wc.w.ID, UserID: in.UserID, Role: string(workshop.Owner)})
	}
	if err == nil {
		err = s.notify.Add(ctx, tx, notify.Input{
			Recipient: in.UserID, Kind: notify.WorkshopOwnershipTransferred, Actor: wc.user.UserID,
			ItemID: wc.w.ID, Data: workshopData(wc.w),
		})
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
