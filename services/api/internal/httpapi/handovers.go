package httpapi

// An item goes to another workshop, with its history: photos, logbook,
// readings, checklists, jobs, tags and discussion. Two ways:
//
//   - move: to another workshop of one's own, at once;
//   - hand over: to someone else, by @handle or email. They see what it is
//     and accept it into a workshop of theirs, or decline. Their workshop
//     must work in the item's field: a vehicle does not go to one that does
//     electronics only.
//
// What is the old workshop's own stays there: the customer's details, its
// stock (what was used stays used), receipts, estimates and invoices. Parts
// and tools are in the logbook by name afterwards. Manuals and what it cost
// go along when the one who hands it over says so.
//
// What was written before a handover is the history given: entries of then
// are not rewritten (assetCtx.handedOver), only an admin can delete them.

import (
	"context"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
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

const (
	maxHandoverNote = 1000
	handoversShown  = 30
	// Like invitations: each can send an email to an address the sender chose.
	maxOffersPerWindow = 20
	offerWindow        = time.Hour
)

// ---- the move -------------------------------------------------------------------------------

type moveOptions struct {
	documents bool // manuals and datasheets go along (else they are deleted)
	costs     bool // what it cost and its budget go along (else deleted)
	owner     bool // the customer's details go along (only between one's own workshops)
	identity  bool // a vehicle's plate, VIN and other numbers go along (else deleted)
	// Only the new workshop's people see it.
	peopleOnly bool
	by         int64 // who accepts or moves it
	// Handed over by someone else's hand: the history is kept as it is.
	from *store.Profile
}

// moveItem puts a locked item in another workshop, all of it in q's
// transaction. Returns the files to remove once that is done.
func moveItem(ctx context.Context, q *store.Queries, a store.Asset, from, to store.Workshop, field string, o moveOptions) ([]string, error) {
	writer := o.by
	if o.from != nil {
		writer = o.from.UserID
	}
	if err := writeDownParts(ctx, q, a.ID, writer); err != nil {
		return nil, err
	}
	if o.from != nil {
		taker, err := q.GetProfile(ctx, o.by)
		if err != nil {
			return nil, err
		}
		if _, err := q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{
			AssetID: a.ID, CreatedBy: pgInt8(writer), Title: "Handed over", Milestone: true,
			Body: fmt.Sprintf("From %s (@%s) to %s (@%s). The logbook up to here came with it.", from.Name, o.from.Handle, to.Name, taker.Handle),
		}); err != nil {
			return nil, err
		}
	}

	// What it cost: the stock and receipts it is worked out from stay behind.
	if o.costs {
		if err := q.StockCostsToItem(ctx, a.ID); err != nil {
			return nil, err
		}
		if err := q.ReceiptCostsToItem(ctx, a.ID); err != nil {
			return nil, err
		}
	} else {
		if err := q.DropItemCosts(ctx, a.ID); err != nil {
			return nil, err
		}
		if err := q.DropJobBudgets(ctx, a.ID); err != nil {
			return nil, err
		}
	}

	// The parts still missing are missing there too.
	if err := q.KeepMissingLines(ctx, a.ID); err != nil {
		return nil, err
	}
	missing, err := q.ListMissingParts(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	taken := []int64{}
	for _, p := range missing {
		id, err := q.SamePartIn(ctx, store.SamePartInParams{WorkshopID: to.ID, Name: p.Name, PartNumber: p.PartNumber, Unit: p.Unit, Field: field, Taken: taken})
		if isNotFound(err) {
			id, err = q.CopyPart(ctx, store.CopyPartParams{WorkshopID: to.ID, Field: field, CreatedBy: o.by, PartID: p.ID})
		}
		if err != nil {
			return nil, err
		}
		taken = append(taken, id)
		if err := q.PointBOMAt(ctx, store.PointBOMAtParams{Item: a.ID, FromPart: p.ID, ToPart: id}); err != nil {
			return nil, err
		}
		if err := q.PointNeededAt(ctx, store.PointNeededAtParams{Item: a.ID, FromPart: p.ID, ToPart: id}); err != nil {
			return nil, err
		}
	}
	if err := q.DropNeededFrom(ctx, store.DropNeededFromParams{Item: a.ID, WorkshopID: to.ID}); err != nil {
		return nil, err
	}

	// Nothing of the old workshop's hangs on it any more.
	if err := q.UnlinkStockFromItem(ctx, store.UnlinkStockFromItemParams{Item: a.ID, Name: a.Name}); err != nil {
		return nil, err
	}
	for _, unlink := range []func(context.Context, int64) error{
		q.UnlinkUsedTools, q.UnlinkReadingTools, q.UnlinkFittedParts, q.UnlinkReceipts, q.UnlinkInvoices, q.UnlinkEstimates,
	} {
		if err := unlink(ctx, a.ID); err != nil {
			return nil, err
		}
	}
	if err := q.ReturnDrafts(ctx, store.ReturnDraftsParams{Item: a.ID, FromWorkshopID: from.ID, ToWorkshopID: to.ID}); err != nil {
		return nil, err
	}
	if !o.identity {
		if err := q.DropVehicleIdentity(ctx, a.ID); err != nil {
			return nil, err
		}
	}
	var files []string
	if !o.documents {
		keys, err := q.DropItemDocuments(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			if k.Valid {
				files = append(files, k.String)
			}
		}
	}
	_, err = q.MoveAsset(ctx, store.MoveAssetParams{
		ID: a.ID, WorkshopID: to.ID, Field: field, PeopleOnly: o.peopleOnly, KeepOwner: o.owner, KeepBudget: o.costs, HandedOver: o.from != nil, ByUser: o.by,
	})
	return files, err
}

// writeDownParts: parts used without a logbook entry are only in the stock's
// history, which stays; entries of their own keep them on record, one for
// each job.
func writeDownParts(ctx context.Context, q *store.Queries, item, writer int64) error {
	rows, err := q.ListUnwrittenParts(ctx, item)
	if err != nil {
		return err
	}
	var entry, job int64
	lines := 0
	for _, r := range rows {
		for left := r.Quantity; left > 0; {
			if entry == 0 || job != r.JobID || lines == maxPartLines {
				e, err := q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{
					AssetID: item, CreatedBy: pgInt8(writer), Title: "Parts used", Body: "Used earlier without a logbook entry.",
					JobID: pgtype.Int8{Int64: r.JobID, Valid: r.JobID != 0}, WorkedAt: pgtype.Timestamptz{Time: r.UsedAt, Valid: true},
				})
				if err != nil {
					return err
				}
				if err := q.DeleteEntryActivity(ctx, e.ID); err != nil {
					return err
				}
				entry, job, lines = e.ID, r.JobID, 0
			}
			n := min(left, maxPerUse)
			if _, err := q.AddLogEntryPart(ctx, store.AddLogEntryPartParams{
				EntryID: entry, AssetID: item, Name: r.Name, PartNumber: r.PartNumber, Quantity: n, Unit: r.Unit, Origin: pgtype.Text{String: r.Origin, Valid: r.Origin != ""},
			}); err != nil {
				return err
			}
			left -= n
			lines++
		}
	}
	return nil
}

// withdrawHandovers: an item moved or deleted is not on offer any more.
func withdrawHandovers(ctx context.Context, q *store.Queries, ac assetCtx) error {
	ids, err := q.WithdrawHandovers(ctx, store.WithdrawHandoversParams{AssetID: ac.a.ID, AnsweredBy: pgInt8(ac.user.UserID)})
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := q.DeleteNotificationsBySecondary(ctx, store.DeleteNotificationsBySecondaryParams{Kind: notify.HandoverOffered, SecondaryItemID: id}); err != nil {
			return err
		}
	}
	return nil
}

// ---- who may ----------------------------------------------------------------------------------

// loadToHandOver is loadAsset for someone who may give the item away.
func (s *Server) loadToHandOver(c *gin.Context) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	switch {
	case !ok:
		return ac, false
	case !ac.canDelete || ac.w == nil:
		apiError(c, http.StatusForbidden, "forbidden", "Only an admin, or the person who added it, can hand it over.")
		return ac, false
	case !hasLogbook(ac.a.Kind):
		apiError(c, http.StatusBadRequest, "invalid", "Parts stay in their workshop.")
		return ac, false
	}
	return ac, true
}

// lockToMove locks an item that is still where it was (else it answers).
func lockToMove(ctx context.Context, c *gin.Context, q *store.Queries, item, workshopID int64) (store.Asset, error) {
	a, err := q.LockAsset(ctx, item)
	if isNotFound(err) || (err == nil && a.WorkshopID.Int64 != workshopID) {
		apiError(c, http.StatusConflict, "moved", "It is not in that workshop any more.")
		return a, errHandled{}
	}
	return a, err
}

// takingWorkshop is the workshop an item is to go to: one where the caller
// may add items, that works in the item's field. Also the item's mark there.
func (s *Server) takingWorkshop(c *gin.Context, slug string, a store.Asset) (store.Workshop, string, bool) {
	p, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	w, err := s.q.GetWorkshopBySlug(ctx, slug)
	var role string
	if err == nil {
		role, err = s.q.GetMemberRole(ctx, store.GetMemberRoleParams{WorkshopID: w.ID, UserID: p.UserID})
	}
	if err != nil && !isNotFound(err) {
		internalError(c, err)
		return w, "", false
	}
	if err != nil || !workshop.Role(role).Can(workshop.EditContent) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "workshop", "message": "Choose one of your workshops."})
		return w, "", false
	}
	field, msg := fieldOf(a.Field, a.Kind, w.Fields)
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "other_field", "field": "workshop", "message": msg})
		return w, "", false
	}
	return w, field, true
}

type takingChoice struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Visibility string `json:"visibility"`
	// Why the item cannot go there ("": it can).
	Refused string `json:"refused,omitempty"`
}

// takingChoices: the caller's workshops, other than the one it is in.
func (s *Server) takingChoices(ctx context.Context, user, not int64, kind, field string) ([]takingChoice, error) {
	rows, err := s.q.ListWorkshopsToMoveTo(ctx, store.ListWorkshopsToMoveToParams{UserID: user, NotID: not})
	if err != nil {
		return nil, err
	}
	out := make([]takingChoice, 0, len(rows))
	for _, w := range rows {
		_, msg := fieldOf(field, kind, w.Fields)
		out = append(out, takingChoice{Slug: w.Slug, Name: w.Name, Visibility: w.Visibility, Refused: msg})
	}
	return out, nil
}

// ---- from the item's side ------------------------------------------------------------------------

type pendingOffer struct {
	ID        int64     `json:"id"`
	To        string    `json:"to"` // "@handle", a name or the email
	By        string    `json:"by"`
	Note      string    `json:"note,omitempty"`
	Documents bool      `json:"documents"`
	Costs     bool      `json:"costs"`
	Identity  bool      `json:"identity"` // vehicles: plate, VIN and the like
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`

	byEmail bool // To is an address: for those who may hand it over
}

// offeredTo names who an offer is for.
func offeredTo(handle, name, email string) string {
	switch {
	case handle != "" && name != "":
		return name + " (@" + handle + ")"
	case handle != "":
		return "@" + handle
	case email != "":
		return email
	}
	return "someone who left a09f"
}

func (s *Server) pendingOffer(ctx context.Context, item int64) (*pendingOffer, error) {
	h, err := s.q.PendingHandover(ctx, item)
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &pendingOffer{ID: h.ID, To: offeredTo(h.ToHandle, h.ToName, h.ToEmail), By: byLabel(h.ByName, h.ByHandle), Note: h.Note,
		Documents: h.WithDocuments, Costs: h.WithCosts, Identity: h.WithIdentity, CreatedAt: h.CreatedAt, ExpiresAt: h.ExpiresAt, byEmail: h.ToHandle == "" && h.ToEmail != ""}, nil
}

// GET /v1/assets/:id/handover: what the page to move or hand over an item
// needs: the offer it is out on, one's other workshops, and how much there is.
func (s *Server) getHandover(c *gin.Context) {
	ac, ok := s.loadToHandOver(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	offer, err := s.pendingOffer(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	workshops, err := s.takingChoices(ctx, ac.user.UserID, ac.w.ID, ac.a.Kind, ac.a.Field)
	if err != nil {
		internalError(c, err)
		return
	}
	docs, err := s.q.CountAssetDocuments(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	totals, err := s.q.ItemCostTotals(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	identity, err := identityOf(ctx, s.q, ac.a)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"identity": !identity.empty(),
		"offer":    offer, "workshops": workshops, "documents": docs, "costs": len(totals) > 0 || ac.a.Budget.Valid,
		"owner": ac.a.OwnerName != "" || ac.a.OwnerAddress != "" || ac.a.OwnerContact != "",
	})
}

func isSet(b *bool, otherwise bool) bool {
	if b == nil {
		return otherwise
	}
	return *b
}

// POST /v1/assets/:id/move {"workshop": "my-other-one", "documents": true, "costs": true, "owner": true, "people_only": false}
func (s *Server) moveAsset(c *gin.Context) {
	ac, ok := s.loadToHandOver(c)
	if !ok {
		return
	}
	var in struct {
		Workshop   string `json:"workshop"`
		Documents  *bool  `json:"documents"`
		Costs      *bool  `json:"costs"`
		Owner      *bool  `json:"owner"`
		Identity   *bool  `json:"identity"`
		PeopleOnly *bool  `json:"people_only"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	to, field, ok := s.takingWorkshop(c, in.Workshop, ac.a)
	if !ok {
		return
	}
	if to.ID == ac.w.ID {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "workshop", "message": "It is in that workshop already."})
		return
	}
	ctx := c.Request.Context()
	o := moveOptions{documents: isSet(in.Documents, true), costs: isSet(in.Costs, true), owner: isSet(in.Owner, true), identity: isSet(in.Identity, true), by: ac.user.UserID}
	var files []string
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		a, err := lockToMove(ctx, c, q, ac.a.ID, ac.w.ID)
		if err != nil {
			return err
		}
		if err := withdrawHandovers(ctx, q, ac); err != nil {
			return err
		}
		o.peopleOnly = isSet(in.PeopleOnly, a.PeopleOnly)
		if files, err = moveItem(ctx, q, a, *ac.w, to, field, o); err != nil {
			return err
		}
		_, err = q.AddMovedHandover(ctx, store.AddMovedHandoverParams{AssetID: pgInt8(a.ID), Item: a.Name, Kind: a.Kind, FromWorkshopID: pgInt8(ac.w.ID),
			MovedBy: pgInt8(ac.user.UserID), ToWorkshopID: pgInt8(to.ID), WithDocuments: o.documents, WithCosts: o.costs, WithIdentity: o.identity})
		return err
	})
	s.moved(c, err, files, ac.a, to)
}

// moved answers a move: where the item is now.
func (s *Server) moved(c *gin.Context, err error, files []string, a store.Asset, to store.Workshop) {
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	for _, f := range files {
		s.deleteQuietly(f)
	}
	c.JSON(http.StatusOK, gin.H{"workshop_slug": to.Slug, "workshop_name": to.Name, "asset_id": a.ID, "kind": a.Kind, "section": itemSection(a.Kind)})
}

// POST /v1/assets/:id/handover {"to": "@handle or email", "note": "...", "documents": true, "costs": false}
func (s *Server) offerHandover(c *gin.Context) {
	ac, ok := s.loadToHandOver(c)
	if !ok {
		return
	}
	var in struct {
		To        string `json:"to"`
		Note      string `json:"note"`
		Documents *bool  `json:"documents"`
		Costs     *bool  `json:"costs"`
		Identity  *bool  `json:"identity"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	bad := func(field, msg string) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": field, "message": msg})
	}
	in.Note = strings.TrimSpace(in.Note)
	if len([]rune(in.Note)) > maxHandoverNote || strings.ContainsRune(in.Note, 0) {
		bad("note", "The message can be at most 1000 characters.")
		return
	}
	ctx := c.Request.Context()
	sent, err := s.q.CountHandoversOfferedSince(ctx, store.CountHandoversOfferedSinceParams{OfferedBy: pgInt8(ac.user.UserID), Since: time.Now().Add(-offerWindow)})
	if err != nil {
		internalError(c, err)
		return
	}
	if sent >= maxOffersPerWindow {
		c.Header("Retry-After", "3600")
		apiError(c, http.StatusTooManyRequests, "too_many", fmt.Sprintf("You can hand over up to %d items an hour. Please try again later.", maxOffersPerWindow))
		return
	}

	// Someone on a09f by @handle, or whoever has an email address. Whether an
	// address has an account is not told.
	var person *store.Profile
	email := ""
	to := strings.ToLower(strings.TrimSpace(in.To))
	switch {
	case to == "":
		bad("to", "Enter their @handle or email address.")
		return
	case strings.Contains(strings.TrimPrefix(to, "@"), "@"):
		addr, err := mail.ParseAddress(to)
		if err != nil || !strings.Contains(addr.Address, ".") || len(addr.Address) > 254 {
			bad("to", "Please enter a valid email address.")
			return
		}
		email = strings.ToLower(addr.Address)
		if email == strings.ToLower(ac.user.Email) {
			bad("to", "That is you. To put it in another workshop of yours, move it there.")
			return
		}
	default:
		p, err := s.q.GetProfileByHandle(ctx, strings.TrimPrefix(to, "@"))
		if isNotFound(err) {
			bad("to", "Nobody has that handle.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		if p.UserID == ac.user.UserID {
			bad("to", "That is you. To put it in another workshop of yours, move it there.")
			return
		}
		person = &p
	}

	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		a, err := lockToMove(ctx, c, q, ac.a.ID, ac.w.ID)
		if err != nil {
			return err
		}
		if err := q.ExpireStaleHandovers(ctx, a.ID); err != nil {
			return err
		}
		offer := store.AddHandoverParams{AssetID: pgInt8(a.ID), Item: a.Name, Kind: a.Kind, FromWorkshopID: pgInt8(ac.w.ID), OfferedBy: pgInt8(ac.user.UserID),
			ToEmail: email, Note: in.Note, WithDocuments: isSet(in.Documents, true), WithCosts: isSet(in.Costs, false), WithIdentity: isSet(in.Identity, true)}
		if person != nil {
			offer.ToUserID = pgInt8(person.UserID)
		}
		h, err := q.AddHandover(ctx, offer)
		if isUniqueViolation(err) {
			apiError(c, http.StatusConflict, "already_offered", "It is offered to someone already. Take that back first.")
			return errHandled{}
		}
		if err != nil {
			return err
		}
		return s.tellOffered(ctx, tx, q, ac, h, person)
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	offer, err := s.pendingOffer(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, offer)
}

// tellOffered: a notification (and its email, as they set it) to someone on
// a09f, an email to an address nobody signed up with. Someone who blocked the
// sender hears nothing.
func (s *Server) tellOffered(ctx context.Context, tx pgx.Tx, q *store.Queries, ac assetCtx, h store.ItemHandover, to *store.Profile) error {
	if to == nil {
		p, err := q.GetProfileByEmail(ctx, h.ToEmail)
		if err != nil && !isNotFound(err) {
			return err
		}
		if err != nil {
			by, err := q.GetProfile(ctx, ac.user.UserID)
			if err != nil {
				return err
			}
			_, err = s.jobs.InsertTx(ctx, tx, handoverEmail(s.frontendURL, by, *ac.w, h), nil)
			return err
		}
		to = &p
	}
	blocked, err := q.IsBlocked(ctx, store.IsBlockedParams{BlockerID: to.UserID, BlockedID: ac.user.UserID})
	if err != nil || blocked {
		return err
	}
	return s.notify.Add(ctx, tx, notify.Input{Recipient: to.UserID, Kind: notify.HandoverOffered, Actor: ac.user.UserID, ItemID: ac.a.ID, SecondaryID: h.ID,
		Data: map[string]string{"item_name": h.Item, "handover_id": itoa64(h.ID)}})
}

func handoverEmail(frontendURL string, by store.Profile, w store.Workshop, h store.ItemHandover) jobs.SendEmailArgs {
	note := ""
	if h.Note != "" {
		note = "They wrote:\n\n" + h.Note + "\n\n"
	}
	return jobs.SendEmailArgs{
		To:      h.ToEmail,
		Subject: fmt.Sprintf("[a09f] %s is being handed over to you", h.Item),
		Body: fmt.Sprintf(`Hello,

%s wants to hand "%s" over to you, from the workshop "%s" on a09f. Its photos and logbook come with it, so you can go on where they stopped.

%sTo see it and accept, sign in (or create an account) with this email address, %s, and open:

%s/handovers/%d

You have until %s.

If you were not expecting this, you can ignore this email.

a09f
`, offeredTo(by.Handle, by.DisplayName, ""), h.Item, w.Name, note, h.ToEmail, frontendURL, h.ID, h.ExpiresAt.UTC().Format("2 January 2006")),
	}
}

// DELETE /v1/assets/:id/handover: take the offer back.
func (s *Server) withdrawHandover(c *gin.Context) {
	ac, ok := s.loadToHandOver(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error { return withdrawHandovers(ctx, q, ac) }); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- from the other side ---------------------------------------------------------------------------

type offerLine struct {
	ID          int64     `json:"id"`
	Field       string    `json:"field"`
	Item        string    `json:"item"`
	Kind        string    `json:"kind"`
	VehicleType string    `json:"vehicle_type,omitempty"`
	Workshop    string    `json:"workshop"` // where it is now
	By          string    `json:"by"`
	ByHandle    string    `json:"by_handle"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// GET /v1/handovers: what is offered to the caller.
func (s *Server) listMyHandovers(c *gin.Context) {
	p, _ := authn.FromContext(c)
	rows, err := s.q.ListOffersFor(c.Request.Context(), store.ListOffersForParams{Viewer: p.UserID, Email: strings.ToLower(p.Email)})
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]offerLine, 0, len(rows))
	for _, r := range rows {
		out = append(out, offerLine{ID: r.ID, Field: r.Field, Item: r.Item, Kind: r.Kind, VehicleType: r.VehicleType, Workshop: r.WorkshopName, By: byLabel(r.ByName, r.ByHandle), ByHandle: r.ByHandle,
			CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt})
	}
	c.JSON(http.StatusOK, gin.H{"handovers": out})
}

type offerDetail struct {
	offerLine
	Brand     string `json:"brand"`
	Model     string `json:"model"`
	Note      string `json:"note"`
	Documents int32  `json:"documents"` // how many come with it
	Costs     bool   `json:"costs"`
	Identity  bool   `json:"identity"` // its plate, VIN and the like come along
	Entries   int32  `json:"entries"`
	Photos    int32  `json:"photos"`
	CoverURL  string `json:"cover_url,omitempty"`
	// Its page, when they may look at it already.
	URL          string         `json:"url,omitempty"`
	WorkshopSlug string         `json:"workshop_slug,omitempty"`
	PeopleOnly   bool           `json:"people_only"`
	Workshops    []takingChoice `json:"workshops"` // where it can go
}

// loadOffer: :hid, an open offer to the caller.
func (s *Server) loadOffer(c *gin.Context) (store.OfferForRow, authn.Principal, bool) {
	p, _ := authn.FromContext(c)
	id, err := strconv.ParseInt(c.Param("hid"), 10, 64)
	var h store.OfferForRow
	if err == nil && id > 0 {
		h, err = s.q.OfferFor(c.Request.Context(), store.OfferForParams{ID: id, Viewer: p.UserID, Email: strings.ToLower(p.Email)})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return h, p, false
		}
	}
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "This was taken back, has expired, was answered already, or is for a different account.")
		return h, p, false
	}
	return h, p, true
}

// GET /v1/handovers/:hid
func (s *Server) getMyHandover(c *gin.Context) {
	h, p, ok := s.loadOffer(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if _, err := s.q.MarkNotificationsReadBySecondary(ctx, store.MarkNotificationsReadBySecondaryParams{RecipientID: p.UserID, Kind: notify.HandoverOffered, SecondaryItemID: h.ID}); err != nil {
		internalError(c, err)
		return
	}
	workshops, err := s.takingChoices(ctx, p.UserID, h.FromWorkshopID, h.Kind, h.Field)
	if err != nil {
		internalError(c, err)
		return
	}
	out := offerDetail{offerLine: offerLine{ID: h.ID, Field: h.Field, Item: h.Item, Kind: h.Kind, VehicleType: h.VehicleType, Workshop: h.WorkshopName, By: byLabel(h.ByName, h.ByHandle), ByHandle: h.ByHandle,
		CreatedAt: h.CreatedAt, ExpiresAt: h.ExpiresAt}, Brand: h.Brand, Model: h.Model, Note: h.Note, Costs: h.WithCosts, Identity: h.WithIdentity, Entries: h.Entries, Photos: h.Photos,
		PeopleOnly: h.PeopleOnly, Workshops: workshops}
	if h.WithDocuments {
		out.Documents = h.Documents
	}
	if h.Cover != "" {
		out.CoverURL = s.store.URL(h.Cover)
	}
	if h.Visible {
		out.URL = fmt.Sprintf("/w/%s/%s/%d", h.WorkshopSlug, itemSection(h.Kind), h.AssetID)
	}
	if h.WorkshopVisible {
		out.WorkshopSlug = h.WorkshopSlug
	}
	c.JSON(http.StatusOK, out)
}

// POST /v1/handovers/:hid/accept {"workshop": "mine", "people_only": false}
func (s *Server) acceptHandover(c *gin.Context) {
	h, p, ok := s.loadOffer(c)
	if !ok {
		return
	}
	var in struct {
		Workshop   string `json:"workshop"`
		PeopleOnly *bool  `json:"people_only"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	ctx := c.Request.Context()
	a, err := s.q.GetAsset(ctx, h.AssetID)
	if err != nil {
		internalError(c, err)
		return
	}
	to, field, ok := s.takingWorkshop(c, in.Workshop, a)
	if !ok {
		return
	}
	if to.ID == h.FromWorkshopID {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "workshop", "message": "It is in that workshop already."})
		return
	}
	var files []string
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if a, err = lockToMove(ctx, c, q, h.AssetID, h.FromWorkshopID); err != nil {
			return err
		}
		if _, err := q.LockHandover(ctx, h.ID); isNotFound(err) {
			apiError(c, http.StatusNotFound, "not_found", "This was taken back or answered already.")
			return errHandled{}
		} else if err != nil {
			return err
		}
		from, err := q.GetWorkshopByID(ctx, h.FromWorkshopID)
		if err != nil {
			return err
		}
		giver, err := q.GetProfile(ctx, h.OfferedBy.Int64)
		if err != nil {
			return err
		}
		if files, err = moveItem(ctx, q, a, from, to, field, moveOptions{documents: h.WithDocuments, costs: h.WithCosts, identity: h.WithIdentity,
			peopleOnly: isSet(in.PeopleOnly, a.PeopleOnly), by: p.UserID, from: &giver}); err != nil {
			return err
		}
		return s.answerOffer(ctx, tx, q, h, p.UserID, "accepted", notify.HandoverAccepted, pgInt8(to.ID))
	})
	s.moved(c, err, files, a, to)
}

// answerOffer records the answer, clears the notification about the offer
// and tells who made it.
func (s *Server) answerOffer(ctx context.Context, tx pgx.Tx, q *store.Queries, h store.OfferForRow, by int64, status, kind string, to pgtype.Int8) error {
	if err := q.AnswerHandover(ctx, store.AnswerHandoverParams{ID: h.ID, Status: status, AnsweredBy: pgInt8(by), ToWorkshopID: to}); err != nil {
		return err
	}
	if _, err := q.MarkNotificationsReadBySecondary(ctx, store.MarkNotificationsReadBySecondaryParams{RecipientID: by, Kind: notify.HandoverOffered, SecondaryItemID: h.ID}); err != nil {
		return err
	}
	return s.notify.Add(ctx, tx, notify.Input{Recipient: h.OfferedBy.Int64, Kind: kind, Actor: by, ItemID: h.AssetID, SecondaryID: h.ID,
		Data: map[string]string{"workshop_name": h.WorkshopName, "workshop_slug": h.WorkshopSlug, "item_name": h.Item, "item_section": itemSection(h.Kind), "item_id": itoa64(h.AssetID)}})
}

// POST /v1/handovers/:hid/decline
func (s *Server) declineHandover(c *gin.Context) {
	h, p, ok := s.loadOffer(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		if _, err := q.LockHandover(ctx, h.ID); isNotFound(err) {
			return nil // answered or taken back meanwhile
		} else if err != nil {
			return err
		}
		return s.answerOffer(ctx, tx, q, h, p.UserID, "declined", notify.HandoverDeclined, pgtype.Int8{})
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- what a workshop handed over ------------------------------------------------------------------------

type handedOver struct {
	ID          int64      `json:"id"`
	Field       string     `json:"field"`
	Item        string     `json:"item"`
	Kind        string     `json:"kind"`
	VehicleType string     `json:"vehicle_type,omitempty"`
	Status      string     `json:"status"` // pending, accepted or moved
	By          string     `json:"by"`
	To          string     `json:"to,omitempty"`          // accepted by, or offered to
	ToWorkshop  string     `json:"to_workshop,omitempty"` // when the viewer may see it
	URL         string     `json:"url,omitempty"`         // where it is now, when the viewer may look
	CreatedAt   time.Time  `json:"created_at"`
	AnsweredAt  *time.Time `json:"answered_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// GET /v1/workshops/:slug/handovers?before=: its people see what went where.
func (s *Server) listWorkshopHandovers(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	if !wc.role.Valid() {
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people can see this.")
		return
	}
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListWorkshopHandovers(c.Request.Context(), store.ListWorkshopHandoversParams{WorkshopID: wc.w.ID, Viewer: wc.user.UserID, Before: max(before, 0), MaxRows: handoversShown + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > handoversShown
	if more {
		rows = rows[:handoversShown]
	}
	out := make([]handedOver, 0, len(rows))
	for _, r := range rows {
		h := handedOver{ID: r.ID, Field: r.Field, Item: r.Item, Kind: r.Kind, VehicleType: r.VehicleType, Status: r.Status, By: byLabel(r.ByName, r.ByHandle), ToWorkshop: r.ToWorkshop, CreatedAt: r.CreatedAt}
		email := r.ToEmail
		if !wc.role.Can(workshop.EditContent) {
			email = ""
		}
		if r.Status != "moved" {
			if h.To = offeredTo(r.ToHandle, r.ToName, email); r.ToHandle == "" && r.ToEmail != "" && email == "" {
				h.To = "someone by email"
			}
		}
		if r.AnsweredAt.Valid {
			h.AnsweredAt = &r.AnsweredAt.Time
		} else {
			h.ExpiresAt = &r.ExpiresAt
		}
		if r.AssetID != 0 && r.NowSlug != "" {
			h.URL = fmt.Sprintf("/w/%s/%s/%d", r.NowSlug, itemSection(r.Kind), r.AssetID)
		}
		out = append(out, h)
	}
	c.JSON(http.StatusOK, gin.H{"handovers": out, "has_more": more})
}
