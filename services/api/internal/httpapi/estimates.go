package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/paper"
	"a09f/api/internal/qty"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// Estimates: what a repair is going to cost, before it starts. Written like
// an invoice (billInput); then sent to the customer as a PDF, and approved or
// refused by them, which the workshop writes down. An approved one becomes an
// invoice without typing it again (invoiceDraft, ?estimate=).
//
// What the customer agreed to cannot be changed: an answered estimate is
// taken back first (to sent, or to a draft).

var estimateStatuses = map[string]bool{"draft": true, "sent": true, "approved": true, "refused": true}

func estimateNumber(n int32) string { return fmt.Sprintf("EST-%04d", n) }

type estimateRef struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
}

type estimateSummary struct {
	ID         int64  `json:"id"`
	Number     string `json:"number"`
	Status     string `json:"status"` // draft, sent, approved, refused
	Expired    bool   `json:"expired"`
	IssuedOn   string `json:"issued_on"`
	ValidUntil string `json:"valid_until"`
	Customer   string `json:"customer"`
	Item       string `json:"item"`
	Total      money  `json:"total"`
	Invoiced   bool   `json:"invoiced"`
}

type estimateResponse struct {
	ID         int64          `json:"id"`
	Number     string         `json:"number"` // EST-0001
	Status     string         `json:"status"`
	Expired    bool           `json:"expired"`     // not answered, and no longer valid
	IssuedOn   string         `json:"issued_on"`   // 2026-12-31
	ValidUntil string         `json:"valid_until"` // "": not said
	SentOn     string         `json:"sent_on"`
	AnsweredOn string         `json:"answered_on"` // approved or refused
	Customer   deviceOwner    `json:"customer"`
	Item       string         `json:"item"`
	Field      string         `json:"field"`
	Repair     *invoiceRepair `json:"repair,omitempty"`
	Currency   string         `json:"currency"`
	Lines      []invoiceLine  `json:"lines"`
	Subtotal   int64          `json:"subtotal"`
	Discount   int64          `json:"discount"`
	Total      int64          `json:"total"`
	Note       string         `json:"note"`
	Invoices   []invoiceRef   `json:"invoices"` // made from it
	CreatedAt  time.Time      `json:"created_at"`
	CanEdit    bool           `json:"can_edit"`
}

type invoiceRef struct {
	ID     int64  `json:"id"`
	Number string `json:"number"`
}

// expired: nobody answered in time.
func expired(status string, until pgtype.Date, now time.Time) bool {
	return (status == "draft" || status == "sent") && until.Valid && now.UTC().Format(day) > until.Time.Format(day)
}

func estimateNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "Estimate not found.")
}

// ---- reading ------------------------------------------------------------------------------

func (s *Server) estimateRows(ctx context.Context, p store.ListEstimatesParams) ([]estimateSummary, bool, error) {
	size := int(p.MaxRows)
	p.MaxRows++
	rows, err := s.q.ListEstimates(ctx, p)
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	out := make([]estimateSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, estimateSummary{ID: r.ID, Number: estimateNumber(r.Number), Status: r.Status, Expired: expired(r.Status, r.ValidUntil, time.Now()),
			IssuedOn: dayText(r.IssuedOn), ValidUntil: dayText(r.ValidUntil), Customer: r.CustomerName, Item: r.Item,
			Total: money{Amount: r.Total, Currency: r.Currency}, Invoiced: r.Invoices > 0})
	}
	return out, more, nil
}

// repairEstimates are a repair's own, for its page (the workshop's people).
func (s *Server) repairEstimates(ctx context.Context, workshopID, assetID int64) ([]estimateSummary, error) {
	out, _, err := s.estimateRows(ctx, store.ListEstimatesParams{WorkshopID: workshopID, Asset: assetID, MaxRows: invoicesPerPage})
	return out, err
}

// GET /v1/workshops/:slug/estimates?open=1&before=<id>: the newest first;
// open: not answered yet.
func (s *Server) listEstimates(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	p := store.ListEstimatesParams{WorkshopID: wc.w.ID, Open: c.Query("open") == "1", MaxRows: invoicesPerPage}
	if before, _ := strconv.ParseInt(c.Query("before"), 10, 64); before > 0 {
		last, err := s.q.GetEstimate(ctx, store.GetEstimateParams{ID: before, WorkshopID: wc.w.ID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return
		}
		p.Before = last.Number // gone meanwhile: 0, from the newest
	}
	out, more, err := s.estimateRows(ctx, p)
	if err != nil {
		internalError(c, err)
		return
	}
	n, err := s.q.CountEstimates(ctx, wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"estimates": out, "has_more": more, "count": n.Estimates, "open": n.Open, "can_edit": wc.role.Can(workshop.EditContent)})
}

// estimateOf is the estimate :eid of the workshop, for its people (edit: for
// those who can change it).
func (s *Server) estimateOf(c *gin.Context, edit bool) (workshopCtx, estimateResponse, bool) {
	wc, ok := s.invoiceWorkshop(c, edit)
	if !ok {
		return wc, estimateResponse{}, false
	}
	v, ok := s.estimateDetail(c, wc, idParam(c, "eid"))
	return wc, v, ok
}

func (s *Server) estimateDetail(c *gin.Context, wc workshopCtx, id int64) (estimateResponse, bool) {
	ctx := c.Request.Context()
	v, err := s.q.GetEstimate(ctx, store.GetEstimateParams{ID: id, WorkshopID: wc.w.ID})
	if isNotFound(err) {
		estimateNotFound(c)
		return estimateResponse{}, false
	}
	if err != nil {
		internalError(c, err)
		return estimateResponse{}, false
	}
	lines, err := s.q.ListEstimateLines(ctx, id)
	if err != nil {
		internalError(c, err)
		return estimateResponse{}, false
	}
	invoices, err := s.q.InvoicesOfEstimate(ctx, id)
	if err != nil {
		internalError(c, err)
		return estimateResponse{}, false
	}
	out := estimateResponse{ID: v.ID, Number: estimateNumber(v.Number), Status: v.Status, Expired: expired(v.Status, v.ValidUntil, time.Now()),
		IssuedOn: dayText(v.IssuedOn), ValidUntil: dayText(v.ValidUntil), SentOn: dayText(v.SentOn), AnsweredOn: dayText(v.AnsweredOn),
		Customer: deviceOwner{Name: v.CustomerName, Address: v.CustomerAddress, Contact: v.CustomerContact}, Item: v.Item, Field: v.Field, Currency: v.Currency,
		Lines: make([]invoiceLine, 0, len(lines)), Discount: v.Discount, Note: v.Note, Invoices: make([]invoiceRef, 0, len(invoices)),
		CreatedAt: v.CreatedAt, CanEdit: wc.role.Can(workshop.EditContent)}
	if v.AssetID.Valid {
		out.Repair = &invoiceRepair{ID: v.AssetID.Int64, Name: v.AssetName}
	}
	for _, l := range lines {
		line := invoiceLine(l)
		out.Lines = append(out.Lines, line)
		out.Subtotal += line.amount()
	}
	out.Total = out.Subtotal - out.Discount
	for _, i := range invoices {
		out.Invoices = append(out.Invoices, invoiceRef{ID: i.ID, Number: invoiceNumber(i.Number)})
	}
	return out, true
}

// GET /v1/workshops/:slug/estimates/:eid
func (s *Server) getEstimate(c *gin.Context) {
	if _, v, ok := s.estimateOf(c, false); ok {
		c.JSON(http.StatusOK, v)
	}
}

// GET /v1/workshops/:slug/estimates/:eid/pdf: what the customer gets, with a
// place to sign.
func (s *Server) estimatePDF(c *gin.Context) {
	wc, v, ok := s.estimateOf(c, false)
	if !ok {
		return
	}
	issued, err := time.Parse(day, v.IssuedOn)
	if err != nil {
		internalError(c, err)
		return
	}
	p := paper.Invoice{Estimate: true, Number: v.Number, Workshop: wc.w.Name, IssuedOn: issued, Customer: v.Customer.Name, Address: v.Customer.Address, Contact: v.Customer.Contact,
		Item: v.Item, Vehicle: v.Field == fieldVehicle, Currency: v.Currency, Discount: v.Discount, Note: v.Note, LogoPNG: s.paperLogo(c.Request.Context(), wc), ExportedAt: time.Now(), ValidUntil: dayOf(v.ValidUntil)}
	p.Work, p.Parts = paperLines(v.Lines)
	switch v.Status {
	case "approved":
		p.ApprovedOn = dayOf(v.AnsweredOn)
	case "refused":
		p.RefusedOn = dayOf(v.AnsweredOn)
	}
	out, err := paper.WriteInvoice(p)
	if err != nil {
		internalError(c, err)
		return
	}
	pdfFile(c, strings.ToLower(v.Number)+"-"+v.IssuedOn, out)
}

// ---- a new one, filled in ---------------------------------------------------------------------

// GET /v1/assets/:id/estimate-draft: an estimate for this repair as it could
// start: its owner, the device, its jobs (or its service) as the work, and
// the parts it needs.
func (s *Server) estimateDraft(c *gin.Context) {
	ac, ok := s.billedRepair(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	lines := []draftLine{}
	jobs, err := s.q.ListItemJobs(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	for _, j := range jobs {
		if j.Status != "not_needed" && len(lines) < maxInvoiceLines {
			lines = append(lines, draftLine{Kind: "work", Description: j.Name, Quantity: qty.Of(1)})
		}
	}
	if len(lines) == 0 && ac.a.ServiceID.Valid {
		svc, err := s.q.GetWorkshopService(ctx, ac.a.ServiceID.Int64)
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return
		}
		if err == nil {
			lines = append(lines, draftLine{Kind: "work", Description: svc.Name, Quantity: qty.Of(1)})
		}
	}
	parts, err := s.q.NeededForEstimate(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	for _, p := range parts {
		if len(lines) == maxInvoiceLines {
			break
		}
		l := draftLine{Kind: "part", Description: cutText(p.Name, 200), Quantity: min(p.Quantity, maxPerUse), Unit: invoiceUnit(p.Unit)}
		if p.Currency != "" && p.Currency == ac.w.Currency.String {
			each := qty.Share(p.Cost, qty.Of(1), p.Bought)
			l.CostEach = &each
		}
		lines = append(lines, l)
	}
	before, err := s.repairEstimates(ctx, ac.w.ID, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	identity, err := identityOf(ctx, s.q, ac.a)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"repair": invoiceRepair{ID: ac.a.ID, Name: ac.a.Name}, "item": deviceText(ac.a, identity), "field": ac.a.Field, "customer": ownerOf(ac.a), "lines": lines, "estimates": before})
}

// draftFromEstimate is an invoice as the approved estimate ?estimate= says.
func (s *Server) draftFromEstimate(c *gin.Context, ac assetCtx, before []invoiceSummary) {
	id, _ := strconv.ParseInt(c.Query("estimate"), 10, 64)
	e, ok := s.estimateDetail(c, workshopCtx{w: *ac.w, role: ac.role, user: ac.user}, id)
	if !ok {
		return
	}
	if e.Status != "approved" || e.Repair == nil || e.Repair.ID != ac.a.ID {
		apiError(c, http.StatusBadRequest, "unknown_estimate", "Choose an approved estimate of this repair.")
		return
	}
	lines := make([]draftLine, 0, len(e.Lines))
	for _, l := range e.Lines {
		lines = append(lines, draftLine{Kind: l.Kind, Description: l.Description, Quantity: l.Quantity, Unit: l.Unit, UnitPrice: &l.UnitPrice})
	}
	hours, err := s.workedHours(c.Request.Context(), ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"repair": e.Repair, "item": e.Item, "field": ac.a.Field, "customer": e.Customer, "lines": lines, "hours": hours, "invoices": before,
		"estimate": estimateRef{ID: e.ID, Number: e.Number}, "discount": e.Discount, "note": e.Note, "currency": e.Currency})
}

// ---- writing ------------------------------------------------------------------------------

type estimateInput struct {
	billInput
	ValidUntil string `json:"valid_until"` // "": not said

	valid pgtype.Date
}

func (in *estimateInput) clean(now time.Time) string {
	if msg := in.billInput.clean(now); msg != "" {
		return msg
	}
	var ok bool
	if in.valid, ok = dayAfter(in.ValidUntil, in.issuedOn); !ok {
		return "An estimate is valid until its own day or later."
	}
	return ""
}

func readEstimate(c *gin.Context) (in estimateInput, ok bool) {
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return in, false
	}
	if msg := in.clean(time.Now()); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return in, false
	}
	return in, true
}

func addEstimateLines(ctx context.Context, q *store.Queries, id int64, lines []invoiceLine) error {
	for _, l := range lines {
		if err := q.AddEstimateLine(ctx, store.AddEstimateLineParams{EstimateID: id, Kind: l.Kind, Description: l.Description, Quantity: l.Quantity, Unit: l.Unit, UnitPrice: l.UnitPrice}); err != nil {
			return err
		}
	}
	return nil
}

// POST /v1/workshops/:slug/estimates
func (s *Server) addEstimate(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	in, ok := readEstimate(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	repair, err := s.q.GetWorkshopDevice(ctx, store.GetWorkshopDeviceParams{ID: in.Repair, WorkshopID: pgInt8(wc.w.ID)})
	if err != nil && !isNotFound(err) {
		internalError(c, err)
		return
	}
	if err != nil || repair.Kind != "device" {
		apiError(c, http.StatusBadRequest, "unknown_repair", "Choose one of this workshop's repairs.")
		return
	}
	var id int64
	err = s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		some := int64(0)
		_, cur, err := priceValues(ctx, c, q, wc.w.ID, wc.w.Currency, priceInput{Cost: &some, Currency: in.Currency})
		if err != nil {
			return err
		}
		n, err := q.NextEstimateNumber(ctx, wc.w.ID)
		if err != nil {
			return err
		}
		id, err = q.AddEstimate(ctx, store.AddEstimateParams{WorkshopID: wc.w.ID, AssetID: pgInt8(repair.ID), Number: n, IssuedOn: pgtype.Date{Time: in.issuedOn, Valid: true}, ValidUntil: in.valid,
			CustomerName: in.Customer.Name, CustomerAddress: in.Customer.Address, CustomerContact: in.Customer.Contact, Item: in.Item,
			Currency: cur.String, Discount: in.Discount, Note: in.Note, CreatedBy: pgInt8(wc.user.UserID)})
		if err != nil {
			return err
		}
		return addEstimateLines(ctx, q, id, in.Lines)
	})
	if answered(c, err) {
		if v, ok := s.estimateDetail(c, wc, id); ok {
			c.JSON(http.StatusCreated, v)
		}
	}
}

// lockEstimate is the estimate :eid, locked until the transaction ends.
func lockEstimate(ctx context.Context, c *gin.Context, q *store.Queries, wc workshopCtx) (store.Estimate, error) {
	e, err := q.GetEstimateForUpdate(ctx, store.GetEstimateForUpdateParams{ID: idParam(c, "eid"), WorkshopID: wc.w.ID})
	if isNotFound(err) {
		estimateNotFound(c)
		return e, errHandled{}
	}
	return e, err
}

// PUT /v1/workshops/:slug/estimates/:eid: as when added, while the customer
// has not answered. Its number, its repair and its currency stay.
func (s *Server) updateEstimate(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	in, ok := readEstimate(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		e, err := lockEstimate(ctx, c, q, wc)
		if err != nil {
			return err
		}
		if e.AnsweredOn.Valid {
			apiError(c, http.StatusConflict, "answered", "The customer has answered this estimate. Take the answer back to change it, or make a new one.")
			return errHandled{}
		}
		id = e.ID
		if err := q.SetEstimate(ctx, store.SetEstimateParams{ID: id, IssuedOn: pgtype.Date{Time: in.issuedOn, Valid: true}, ValidUntil: in.valid, CustomerName: in.Customer.Name,
			CustomerAddress: in.Customer.Address, CustomerContact: in.Customer.Contact, Item: in.Item, Discount: in.Discount, Note: in.Note}); err != nil {
			return err
		}
		if err := q.DeleteEstimateLines(ctx, id); err != nil {
			return err
		}
		return addEstimateLines(ctx, q, id, in.Lines)
	})
	if answered(c, err) {
		if v, ok := s.estimateDetail(c, wc, id); ok {
			c.JSON(http.StatusOK, v)
		}
	}
}

// PUT /v1/workshops/:slug/estimates/:eid/status {"status", "on": "2026-12-31"}
// (on: the day it was sent or answered; absent: today).
func (s *Server) setEstimateStatus(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	var in struct {
		Status string `json:"status"`
		On     string `json:"on"`
	}
	if c.ShouldBindJSON(&in) != nil || !estimateStatuses[in.Status] {
		apiError(c, http.StatusBadRequest, "invalid", "Choose draft, sent, approved or refused.")
		return
	}
	now := time.Now()
	on := now.UTC().Truncate(24 * time.Hour)
	if in.On != "" {
		if on, ok = cleanDay(in.On, now); !ok {
			apiError(c, http.StatusBadRequest, "invalid", "Enter the day, not in the future.")
			return
		}
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		e, err := lockEstimate(ctx, c, q, wc)
		if err != nil {
			return err
		}
		that := pgtype.Date{Time: on, Valid: true}
		set := store.SetEstimateStatusParams{ID: e.ID, Status: in.Status, SentOn: that}
		if in.Status == "approved" || in.Status == "refused" {
			set.AnsweredOn = that
		} else if n, err := q.InvoicesOfEstimate(ctx, e.ID); err != nil {
			return err
		} else if len(n) > 0 {
			apiError(c, http.StatusConflict, "invoiced", fmt.Sprintf("%s was made from this estimate. Delete that invoice first.", invoiceNumber(n[0].Number)))
			return errHandled{}
		}
		return q.SetEstimateStatus(ctx, set)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// DELETE /v1/workshops/:slug/estimates/:eid (its number is not used again; an
// invoice made from it stays)
func (s *Server) deleteEstimate(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	n, err := s.q.DeleteEstimate(c.Request.Context(), store.DeleteEstimateParams{ID: idParam(c, "eid"), WorkshopID: wc.w.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		estimateNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}
