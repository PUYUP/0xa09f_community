package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/imaging"
	"a09f/api/internal/paper"
	"a09f/api/internal/qty"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// Invoices: what a customer pays for a repair, the work and the parts, at the
// workshop's own prices. The workshop's people see them; those who can edit
// its content write them; the customer gets the PDF.
//
// Everything on an invoice is a copy, so what was billed stays as it was when
// the repair changes. What the parts cost the workshop is only offered as a
// starting price (invoiceDraft); it is never on the invoice itself.

const (
	maxInvoiceLines = 50
	invoicesPerPage = 20
)

type invoiceLine struct {
	Kind        string  `json:"kind"` // work or part
	Description string  `json:"description"`
	Quantity    qty.Qty `json:"quantity"`
	Unit        string  `json:"unit"`       // h, L, m...; "" just a number
	UnitPrice   int64   `json:"unit_price"` // hundredths, in the invoice's currency
}

func (l invoiceLine) amount() int64 { return l.Quantity.Times(l.UnitPrice) }

type invoiceRepair struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type invoiceResponse struct {
	ID        int64          `json:"id"`
	Number    string         `json:"number"`    // INV-0001
	IssuedOn  string         `json:"issued_on"` // 2026-12-31
	PaidOn    string         `json:"paid_on"`   // "": not paid yet
	Customer  deviceOwner    `json:"customer"`
	Item      string         `json:"item"`
	Repair    *invoiceRepair `json:"repair,omitempty"` // while it is still there
	Currency  string         `json:"currency"`
	Lines     []invoiceLine  `json:"lines"`
	Subtotal  int64          `json:"subtotal"`
	Discount  int64          `json:"discount"`
	Total     int64          `json:"total"`
	Note      string         `json:"note"`
	CreatedAt time.Time      `json:"created_at"`
	CanEdit   bool           `json:"can_edit"`
}

type invoiceSummary struct {
	ID       int64  `json:"id"`
	Number   string `json:"number"`
	IssuedOn string `json:"issued_on"`
	PaidOn   string `json:"paid_on"`
	Customer string `json:"customer"`
	Item     string `json:"item"`
	Total    money  `json:"total"`
}

func invoiceNumber(n int32) string { return fmt.Sprintf("INV-%04d", n) }

func dayText(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format(day)
}

// invoiceWorkshop is the workshop, for its people (and, to write invoices,
// those who can edit its content).
func (s *Server) invoiceWorkshop(c *gin.Context, edit bool) (workshopCtx, bool) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return wc, false
	}
	if !wc.role.Valid() {
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people see its invoices.")
		return wc, false
	}
	return wc, !edit || require(c, wc, workshop.EditContent)
}

func invoiceNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "Invoice not found.")
}

func invoiceParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("iid"), 10, 64)
	if err != nil || id <= 0 {
		invoiceNotFound(c)
		return 0, false
	}
	return id, true
}

// ---- reading ------------------------------------------------------------------------------

func (s *Server) invoiceRows(ctx context.Context, p store.ListInvoicesParams) ([]invoiceSummary, bool, error) {
	size := int(p.MaxRows)
	p.MaxRows++
	rows, err := s.q.ListInvoices(ctx, p)
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > size
	if more {
		rows = rows[:size]
	}
	out := make([]invoiceSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, invoiceSummary{ID: r.ID, Number: invoiceNumber(r.Number), IssuedOn: dayText(r.IssuedOn), PaidOn: dayText(r.PaidOn),
			Customer: r.CustomerName, Item: r.Item, Total: money{Amount: r.Total, Currency: r.Currency}})
	}
	return out, more, nil
}

// GET /v1/workshops/:slug/invoices?unpaid=1&before=<id>: the newest first,
// and what is still to be paid on all of them.
func (s *Server) listInvoices(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	p := store.ListInvoicesParams{WorkshopID: wc.w.ID, Unpaid: c.Query("unpaid") == "1", MaxRows: invoicesPerPage}
	if before, _ := strconv.ParseInt(c.Query("before"), 10, 64); before > 0 {
		last, err := s.q.GetInvoice(ctx, store.GetInvoiceParams{ID: before, WorkshopID: wc.w.ID})
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return
		}
		p.Before = last.Number // gone meanwhile: 0, from the newest
	}
	out, more, err := s.invoiceRows(ctx, p)
	if err != nil {
		internalError(c, err)
		return
	}
	all, err := s.q.InvoiceTotals(ctx, wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	var count, unpaid int32
	toPay := []money{}
	for _, t := range all {
		count += t.Invoices
		unpaid += t.Unpaid
		if t.ToPay > 0 {
			toPay = append(toPay, money{Amount: t.ToPay, Currency: t.Currency})
		}
	}
	c.JSON(http.StatusOK, gin.H{"invoices": out, "has_more": more, "count": count, "unpaid": unpaid, "to_pay": toPay, "can_edit": wc.role.Can(workshop.EditContent)})
}

// repairInvoices are a repair's own, for its page (the workshop's people).
func (s *Server) repairInvoices(ctx context.Context, workshopID, assetID int64) ([]invoiceSummary, error) {
	out, _, err := s.invoiceRows(ctx, store.ListInvoicesParams{WorkshopID: workshopID, Asset: assetID, MaxRows: invoicesPerPage})
	return out, err
}

func (s *Server) invoiceDetail(c *gin.Context, wc workshopCtx, id int64) (invoiceResponse, bool) {
	ctx := c.Request.Context()
	v, err := s.q.GetInvoice(ctx, store.GetInvoiceParams{ID: id, WorkshopID: wc.w.ID})
	if isNotFound(err) {
		invoiceNotFound(c)
		return invoiceResponse{}, false
	}
	if err != nil {
		internalError(c, err)
		return invoiceResponse{}, false
	}
	lines, err := s.q.ListInvoiceLines(ctx, id)
	if err != nil {
		internalError(c, err)
		return invoiceResponse{}, false
	}
	out := invoiceResponse{ID: v.ID, Number: invoiceNumber(v.Number), IssuedOn: dayText(v.IssuedOn), PaidOn: dayText(v.PaidOn),
		Customer: deviceOwner{Name: v.CustomerName, Address: v.CustomerAddress, Contact: v.CustomerContact}, Item: v.Item, Currency: v.Currency,
		Lines: make([]invoiceLine, 0, len(lines)), Discount: v.Discount, Note: v.Note, CreatedAt: v.CreatedAt, CanEdit: wc.role.Can(workshop.EditContent)}
	if v.AssetID.Valid {
		out.Repair = &invoiceRepair{ID: v.AssetID.Int64, Name: v.AssetName}
	}
	for _, l := range lines {
		line := invoiceLine(l)
		out.Lines = append(out.Lines, line)
		out.Subtotal += line.amount()
	}
	out.Total = out.Subtotal - out.Discount
	return out, true
}

// GET /v1/workshops/:slug/invoices/:iid
func (s *Server) getInvoice(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, false)
	if !ok {
		return
	}
	id, ok := invoiceParam(c)
	if !ok {
		return
	}
	if v, ok := s.invoiceDetail(c, wc, id); ok {
		c.JSON(http.StatusOK, v)
	}
}

// ---- a new one, filled in ---------------------------------------------------------------------

type draftLine struct {
	Kind        string  `json:"kind"`
	Description string  `json:"description"`
	Quantity    qty.Qty `json:"quantity"`
	Unit        string  `json:"unit"`
	// What each cost the workshop: a price to start from. null: not known.
	CostEach *int64 `json:"cost_each"`
}

// deviceText is a device in words, for the invoice: "Philips B5X42A, serial 123".
func deviceText(a store.Asset) string {
	out := a.Name
	has := func(s string) bool { return strings.Contains(strings.ToLower(out), strings.ToLower(s)) }
	for _, s := range []string{a.Brand, a.Model} {
		if s != "" && !has(s) {
			out += " " + s
		}
	}
	if a.Serial != "" {
		out += ", serial " + a.Serial
	}
	if r := []rune(out); len(r) > 300 {
		out = string(r[:300])
	}
	return out
}

// GET /v1/assets/:id/invoice-draft: an invoice for this repair as it could
// start: its owner, the device, its service and the parts that went in.
func (s *Server) invoiceDraft(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if ac.a.Kind != "device" || ac.w == nil || !ac.role.Valid() {
		apiError(c, http.StatusBadRequest, "not_a_repair", "Invoices are for a workshop's repairs.")
		return
	}
	ctx := c.Request.Context()
	lines := []draftLine{}
	if ac.a.ServiceID.Valid {
		svc, err := s.q.GetWorkshopService(ctx, ac.a.ServiceID.Int64)
		if err != nil && !isNotFound(err) {
			internalError(c, err)
			return
		}
		if err == nil {
			lines = append(lines, draftLine{Kind: "work", Description: svc.Name, Quantity: qty.Of(1)})
		}
	}
	parts, err := s.q.PartsForInvoice(ctx, pgtype.Int8{Int64: ac.a.ID, Valid: true})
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
			each := qty.Share(p.Cost, qty.Of(1), p.Quantity)
			l.CostEach = &each
		}
		lines = append(lines, l)
	}
	// Parts fitted that never were in the stock.
	fitted, err := s.fittedParts(ctx, ac.a.ID, true)
	if err != nil {
		internalError(c, err)
		return
	}
	slices.Reverse(fitted) // in the order of the work
	for _, f := range fitted {
		if f.PartID == 0 && f.PartName != "" && len(lines) < maxInvoiceLines {
			lines = append(lines, draftLine{Kind: "part", Description: cutText(f.PartName, 200), Quantity: f.Quantity, Unit: invoiceUnit(f.Unit)})
		}
	}
	before, err := s.repairInvoices(ctx, ac.w.ID, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"repair": invoiceRepair{ID: ac.a.ID, Name: ac.a.Name}, "item": deviceText(ac.a),
		"customer": deviceOwner{Name: ac.a.OwnerName, Address: ac.a.OwnerAddress, Contact: ac.a.OwnerContact}, "lines": lines, "invoices": before})
}

// invoiceUnit: pieces are just a number on an invoice.
func invoiceUnit(u string) string {
	if u == "pcs" {
		return ""
	}
	return u
}

func cutText(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// ---- writing ------------------------------------------------------------------------------

type invoiceInput struct {
	Repair   int64         `json:"repair"` // when added: the repair's id
	IssuedOn string        `json:"issued_on"`
	Customer deviceOwner   `json:"customer"`
	Item     string        `json:"item"`
	Lines    []invoiceLine `json:"lines"`
	Discount int64         `json:"discount"`
	Note     string        `json:"note"`
	Currency string        `json:"currency"` // only read while the workshop has none yet

	issuedOn time.Time
}

// cleanDay reads a day: not before 1950, at most a day ahead (it is already
// tomorrow in some time zones).
func cleanDay(s string, now time.Time) (time.Time, bool) {
	t, err := time.Parse(day, s)
	return t, err == nil && !t.Before(oldestReceipt) && !t.After(now.UTC().Add(24*time.Hour))
}

func (in *invoiceInput) clean(now time.Time) string {
	for _, s := range []*string{&in.Customer.Name, &in.Customer.Address, &in.Customer.Contact, &in.Item, &in.Note} {
		*s = strings.TrimSpace(*s)
		if strings.ContainsRune(*s, 0) {
			return "The text contains characters that cannot be stored."
		}
	}
	long := func(s string, n int) bool { return utf8.RuneCountInString(s) > n }
	var ok bool
	in.issuedOn, ok = cleanDay(in.IssuedOn, now)
	switch {
	case in.Customer.Name == "":
		return "Enter the customer's name."
	case long(in.Customer.Name, 120):
		return "The customer's name can be at most 120 characters."
	case long(in.Customer.Address, 500):
		return "The customer's address can be at most 500 characters."
	case long(in.Customer.Contact, 200):
		return "The customer's contact can be at most 200 characters."
	case long(in.Item, 300):
		return "The device can be at most 300 characters."
	case long(in.Note, 2000):
		return "The note can be at most 2000 characters."
	case !ok:
		return "Enter the date of the invoice, not in the future."
	case len(in.Lines) == 0:
		return "Add the work or the parts to charge for."
	case len(in.Lines) > maxInvoiceLines:
		return fmt.Sprintf("An invoice can have at most %d lines.", maxInvoiceLines)
	}
	var subtotal int64
	for i := range in.Lines {
		l := &in.Lines[i]
		l.Description = strings.Join(strings.Fields(l.Description), " ")
		l.Unit = invoiceUnit(l.Unit)
		switch {
		case l.Kind != "work" && l.Kind != "part":
			return "Each line is work or a part."
		case l.Description == "" || strings.ContainsRune(l.Description, 0):
			return "Describe each line."
		case long(l.Description, 200):
			return "A description can be at most 200 characters."
		case l.Quantity <= 0 || l.Quantity > maxPerUse:
			return l.Description + ": enter how many, above 0 and at most 10000."
		case l.Unit != "" && l.Unit != "h" && !qty.ValidUnit(l.Unit):
			return l.Description + ": choose a unit."
		case l.UnitPrice < 0 || l.UnitPrice > maxCost || l.UnitPrice > maxCost*1000/int64(l.Quantity):
			return l.Description + ": enter a price of 0 or more."
		}
		subtotal += l.amount()
	}
	if in.Discount < 0 || in.Discount > subtotal {
		return "The discount can be at most what the lines come to."
	}
	if in.Currency != "" {
		cur, ok := cleanCurrency(in.Currency)
		if !ok {
			return "Choose a currency."
		}
		in.Currency = cur
	}
	return ""
}

func readInvoice(c *gin.Context) (in invoiceInput, ok bool) {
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

func addInvoiceLines(ctx context.Context, q *store.Queries, id int64, lines []invoiceLine) error {
	for _, l := range lines {
		if err := q.AddInvoiceLine(ctx, store.AddInvoiceLineParams{InvoiceID: id, Kind: l.Kind, Description: l.Description, Quantity: l.Quantity, Unit: l.Unit, UnitPrice: l.UnitPrice}); err != nil {
			return err
		}
	}
	return nil
}

// POST /v1/workshops/:slug/invoices
func (s *Server) addInvoice(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	in, ok := readInvoice(c)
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
		n, err := q.NextInvoiceNumber(ctx, wc.w.ID)
		if err != nil {
			return err
		}
		id, err = q.AddInvoice(ctx, store.AddInvoiceParams{WorkshopID: wc.w.ID, AssetID: pgInt8(repair.ID), Number: n, IssuedOn: pgtype.Date{Time: in.issuedOn, Valid: true},
			CustomerName: in.Customer.Name, CustomerAddress: in.Customer.Address, CustomerContact: in.Customer.Contact, Item: in.Item,
			Currency: cur.String, Discount: in.Discount, Note: in.Note, CreatedBy: pgInt8(wc.user.UserID)})
		if err != nil {
			return err
		}
		return addInvoiceLines(ctx, q, id, in.Lines)
	})
	s.invoiceSaved(c, wc, id, http.StatusCreated, err)
}

// PUT /v1/workshops/:slug/invoices/:iid: as when added. Its number, its
// repair and its currency stay.
func (s *Server) updateInvoice(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := invoiceParam(c)
	if !ok {
		return
	}
	in, ok := readInvoice(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetInvoiceForUpdate(ctx, store.GetInvoiceForUpdateParams{ID: id, WorkshopID: wc.w.ID}); isNotFound(err) {
			invoiceNotFound(c)
			return errHandled{}
		} else if err != nil {
			return err
		}
		if err := q.SetInvoice(ctx, store.SetInvoiceParams{ID: id, IssuedOn: pgtype.Date{Time: in.issuedOn, Valid: true}, CustomerName: in.Customer.Name,
			CustomerAddress: in.Customer.Address, CustomerContact: in.Customer.Contact, Item: in.Item, Discount: in.Discount, Note: in.Note}); err != nil {
			return err
		}
		if err := q.DeleteInvoiceLines(ctx, id); err != nil {
			return err
		}
		return addInvoiceLines(ctx, q, id, in.Lines)
	})
	s.invoiceSaved(c, wc, id, http.StatusOK, err)
}

func (s *Server) invoiceSaved(c *gin.Context, wc workshopCtx, id int64, status int, err error) {
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if v, ok := s.invoiceDetail(c, wc, id); ok {
		c.JSON(status, v)
	}
}

// PUT /v1/workshops/:slug/invoices/:iid/paid {"paid_on": "2026-12-31"}
// ("": not paid after all)
func (s *Server) setInvoicePaid(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := invoiceParam(c)
	if !ok {
		return
	}
	var in struct {
		PaidOn string `json:"paid_on"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	var paid pgtype.Date
	if in.PaidOn != "" {
		t, ok := cleanDay(in.PaidOn, time.Now())
		if !ok {
			apiError(c, http.StatusBadRequest, "invalid", "Enter the day it was paid, not in the future.")
			return
		}
		paid = pgtype.Date{Time: t, Valid: true}
	}
	n, err := s.q.SetInvoicePaid(c.Request.Context(), store.SetInvoicePaidParams{ID: id, WorkshopID: wc.w.ID, PaidOn: paid})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		invoiceNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/workshops/:slug/invoices/:iid (its number is not used again)
func (s *Server) deleteInvoice(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := invoiceParam(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteInvoice(c.Request.Context(), store.DeleteInvoiceParams{ID: id, WorkshopID: wc.w.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		invoiceNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /v1/workshops/:slug/invoices/:iid/pdf: what the customer gets.
func (s *Server) invoicePDF(c *gin.Context) {
	wc, ok := s.invoiceWorkshop(c, false)
	if !ok {
		return
	}
	id, ok := invoiceParam(c)
	if !ok {
		return
	}
	v, ok := s.invoiceDetail(c, wc, id)
	if !ok {
		return
	}
	issued, err := time.Parse(day, v.IssuedOn)
	if err != nil {
		internalError(c, err)
		return
	}
	p := paper.Invoice{Number: v.Number, Workshop: wc.w.Name, IssuedOn: issued, Customer: v.Customer.Name, Address: v.Customer.Address, Contact: v.Customer.Contact,
		Item: v.Item, Currency: v.Currency, Discount: v.Discount, Note: v.Note, ExportedAt: time.Now()}
	if v.PaidOn != "" {
		paid, err := time.Parse(day, v.PaidOn)
		if err != nil {
			internalError(c, err)
			return
		}
		p.PaidOn = &paid
	}
	for _, l := range v.Lines {
		line := paper.InvoiceLine{Description: l.Description, Quantity: l.Quantity, Unit: l.Unit, UnitPrice: l.UnitPrice}
		if l.Kind == "work" {
			p.Work = append(p.Work, line)
		} else {
			p.Parts = append(p.Parts, line)
		}
	}
	if wc.w.LogoKey.Valid {
		if p.LogoPNG, err = s.store.Get(c.Request.Context(), wc.w.LogoKey.String, imaging.MaxLogoBytes); err != nil { // the invoice does without
			slog.Warn("logo not on the invoice", "key", wc.w.LogoKey.String, "err", err)
		}
	}
	out, err := paper.WriteInvoice(p)
	if err != nil {
		internalError(c, err)
		return
	}
	pdfFile(c, strings.ToLower(v.Number)+"-"+v.IssuedOn, out)
}

// pdfFile answers with a PDF to download, for the caller only.
func pdfFile(c *gin.Context, name string, data []byte) {
	c.Header("Content-Disposition", `attachment; filename="`+name+`.pdf"`)
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, "application/pdf", data)
}
