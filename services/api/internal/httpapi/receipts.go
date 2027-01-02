package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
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

// Receipts: one purchase of several parts, with the shop, the day, shipping
// and the paper itself (photos, PDFs). The workshop's people see them; those
// who can edit its content write them.
//
// Its lines are the stock movements that put the parts in stock, so a price
// is kept in one place (see prices.go) and changed on the receipt only.
// Changing or deleting a receipt changes the stock by the difference; like a
// logbook entry, it may take the stock below zero (parts used meanwhile).
// Shipping counts in the receipt's total, not in what each part cost.

const (
	maxReceiptLines = 50
	maxReceiptFiles = 10
	receiptsPerPage = 20
	day             = "2006-01-02"
)

var oldestReceipt = time.Date(1950, 1, 1, 0, 0, 0, 0, time.UTC)

type receiptLine struct {
	PartID   int64   `json:"part_id"`
	PartName string  `json:"part_name"`
	Quantity qty.Qty `json:"quantity"`
	Unit     string  `json:"unit"`
	Cost     *money  `json:"cost,omitempty"` // for all of them together
	Stock    qty.Qty `json:"stock"`          // now
}

type receiptFile struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url,omitempty"` // photos; none: a PDF
	Width    int32  `json:"width,omitempty"`
	Height   int32  `json:"height,omitempty"`
	Size     int64  `json:"size"`
}

type receiptResponse struct {
	ID        int64         `json:"id"`
	Shop      string        `json:"shop"`
	BoughtOn  string        `json:"bought_on"` // 2026-12-31
	Note      string        `json:"note"`
	Currency  string        `json:"currency"` // "": no price on it
	Shipping  *money        `json:"shipping,omitempty"`
	Lines     []receiptLine `json:"lines"`
	GoneParts int32         `json:"gone_parts"` // deleted since; what they cost still counts
	GoneCost  *money        `json:"gone_cost,omitempty"`
	Total     costSum       `json:"total"`
	Files     []receiptFile `json:"files"`
	For       *boughtFor    `json:"for,omitempty"` // the repair or project it was bought for
	By        string        `json:"by"`
	CreatedAt time.Time     `json:"created_at"`
	CanEdit   bool          `json:"can_edit"`
}

type receiptSummary struct {
	ID       int64    `json:"id"`
	Shop     string   `json:"shop"`
	BoughtOn string   `json:"bought_on"`
	Parts    int32    `json:"parts"`
	Names    []string `json:"names"` // the first few parts
	Files    int32    `json:"files"`
	Total    costSum  `json:"total"`
}

// receiptTotal is what was paid in all: the lines, shipping, and the parts
// deleted since.
func receiptTotal(cur pgtype.Text, lines int64, shipping pgtype.Int8, gone int64, unpriced int32) costSum {
	t := costSum{Totals: []money{}, Unpriced: unpriced}
	if sum := lines + shipping.Int64 + gone; cur.Valid && (sum > 0 || unpriced == 0) {
		t.Totals = append(t.Totals, money{Amount: sum, Currency: cur.String})
	}
	return t
}

// receiptWorkshop is the workshop, for its people (and, to change receipts,
// those who can edit its content).
func (s *Server) receiptWorkshop(c *gin.Context, edit bool) (workshopCtx, bool) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return wc, false
	}
	if !wc.role.Valid() {
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people see its receipts.")
		return wc, false
	}
	return wc, !edit || require(c, wc, workshop.EditContent)
}

func receiptParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("rid"), 10, 64)
	if err != nil || id <= 0 {
		receiptNotFound(c)
		return 0, false
	}
	return id, true
}

func receiptNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "Receipt not found.")
}

// ---- reading ------------------------------------------------------------------------------

// GET /v1/workshops/:slug/receipts?before=<id>: the last bought first, and
// what all of them come to.
func (s *Server) listReceipts(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListReceipts(ctx, store.ListReceiptsParams{WorkshopID: wc.w.ID, Before: max(before, 0), MaxRows: receiptsPerPage + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	all, err := s.q.ReceiptTotals(ctx, wc.w.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > receiptsPerPage
	if more {
		rows = rows[:receiptsPerPage]
	}
	out := make([]receiptSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, receiptSummary{ID: r.ID, Shop: r.Shop, BoughtOn: r.BoughtOn.Time.Format(day), Parts: r.Parts + r.GoneParts,
			Names: r.Names, Files: r.Files, Total: receiptTotal(r.Currency, r.Cost, r.Shipping, r.GoneCost, r.Unpriced)})
	}
	var count int32
	totals := []money{}
	for _, t := range all {
		count += t.Receipts
		if t.Currency != "" {
			totals = append(totals, money{Amount: t.Cost, Currency: t.Currency})
		}
	}
	c.JSON(http.StatusOK, gin.H{"receipts": out, "has_more": more, "count": count, "totals": totals, "can_edit": wc.role.Can(workshop.EditContent)})
}

// GET /v1/workshops/:slug/receipts/:rid
func (s *Server) getReceipt(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, false)
	if !ok {
		return
	}
	id, ok := receiptParam(c)
	if !ok {
		return
	}
	s.receiptJSON(c, http.StatusOK, wc, id)
}

func (s *Server) receiptJSON(c *gin.Context, status int, wc workshopCtx, id int64) {
	if r, _, ok := s.receiptDetail(c, wc, id); ok {
		c.JSON(status, r)
	}
}

// receiptDetail reads a receipt, and its files as stored; when it cannot,
// the answer has been given.
func (s *Server) receiptDetail(c *gin.Context, wc workshopCtx, id int64) (receiptResponse, []store.ListReceiptFilesRow, bool) {
	var none receiptResponse
	ctx := c.Request.Context()
	r, err := s.q.GetReceipt(ctx, store.GetReceiptParams{ID: id, WorkshopID: wc.w.ID})
	if isNotFound(err) {
		receiptNotFound(c)
		return none, nil, false
	}
	if err != nil {
		internalError(c, err)
		return none, nil, false
	}
	lines, err := s.q.ListReceiptLines(ctx, pgtype.Int8{Int64: id, Valid: true})
	if err != nil {
		internalError(c, err)
		return none, nil, false
	}
	files, err := s.q.ListReceiptFiles(ctx, id)
	if err != nil {
		internalError(c, err)
		return none, nil, false
	}
	out := receiptResponse{ID: r.ID, Shop: r.Shop, BoughtOn: r.BoughtOn.Time.Format(day), Note: r.Note, Currency: r.Currency.String,
		Shipping: toMoney(r.Shipping, r.Currency), Lines: make([]receiptLine, 0, len(lines)), GoneParts: r.GoneParts,
		Files: make([]receiptFile, 0, len(files)), By: byLabel(r.ByName, r.ByHandle), CreatedAt: r.CreatedAt,
		CanEdit: wc.role.Can(workshop.EditContent)}
	if r.AssetID.Valid {
		out.For = &boughtFor{ID: r.AssetID.Int64, Kind: r.AssetKind, VehicleType: r.VehicleType, Name: r.AssetName}
	}
	if r.GoneCost > 0 {
		out.GoneCost = toMoney(pgtype.Int8{Int64: r.GoneCost, Valid: true}, r.Currency)
	}
	var paid int64
	var unpriced int32
	for _, l := range lines {
		if l.Cost.Valid {
			paid += l.Cost.Int64
		} else {
			unpriced++
		}
		out.Lines = append(out.Lines, receiptLine{PartID: l.PartID, PartName: l.PartName, Quantity: l.Quantity, Unit: l.Unit, Cost: toMoney(l.Cost, r.Currency), Stock: l.Stock})
	}
	out.Total = receiptTotal(r.Currency, paid, r.Shipping, r.GoneCost, unpriced)
	for _, f := range files {
		rf := receiptFile{ID: f.ID, Name: f.Name, URL: s.store.URL(f.Key), Width: f.Width, Height: f.Height, Size: f.Size}
		if f.ThumbKey.Valid {
			rf.ThumbURL = s.store.URL(f.ThumbKey.String)
		}
		out.Files = append(out.Files, rf)
	}
	return out, files, true
}

// GET /v1/workshops/:slug/receipts/:rid/pdf: the receipt as a PDF, with its
// photos. Attached PDFs are only named in it.
func (s *Server) receiptPDF(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, false)
	if !ok {
		return
	}
	id, ok := receiptParam(c)
	if !ok {
		return
	}
	r, files, ok := s.receiptDetail(c, wc, id)
	if !ok {
		return
	}
	bought, err := time.Parse(day, r.BoughtOn)
	if err != nil {
		internalError(c, err)
		return
	}
	amount := func(m *money) *int64 {
		if m == nil {
			return nil
		}
		return &m.Amount
	}
	p := paper.Receipt{Workshop: wc.w.Name, Shop: r.Shop, BoughtOn: bought, By: r.By, Note: r.Note, Currency: r.Currency,
		GoneParts: r.GoneParts, Shipping: amount(r.Shipping), Unpriced: r.Total.Unpriced, ExportedAt: time.Now()}
	if r.GoneCost != nil {
		p.GoneCost = r.GoneCost.Amount
	}
	if len(r.Total.Totals) > 0 { // one currency per receipt
		p.Total = &r.Total.Totals[0].Amount
	}
	for _, l := range r.Lines {
		p.Lines = append(p.Lines, paper.Line{Name: l.PartName, Quantity: l.Quantity, Unit: l.Unit, Cost: amount(l.Cost)})
	}
	for _, f := range files {
		if !f.ThumbKey.Valid {
			p.NotIncluded = append(p.NotIncluded, f.Name)
			continue
		}
		data, err := s.store.Get(c.Request.Context(), f.Key, imaging.MaxPhotoBytes)
		if err != nil { // the rest is still worth having, and the PDF says so
			slog.Warn("receipt photo not in its pdf", "key", f.Key, "err", err)
			p.NotIncluded = append(p.NotIncluded, f.Name)
			continue
		}
		p.Photos = append(p.Photos, paper.Photo{Name: f.Name, JPEG: data})
	}
	out, err := paper.WriteReceipt(p)
	if err != nil {
		internalError(c, err)
		return
	}
	name := "receipt-" + r.BoughtOn
	if shop := strings.TrimSuffix(safeFileName(strings.ReplaceAll(r.Shop, "/", " ")+".pdf"), ".pdf"); shop != "document" {
		name += "-" + strings.ToLower(shop)
	}
	pdfFile(c, name, out)
}

// ---- writing ------------------------------------------------------------------------------

type receiptLineInput struct {
	PartID   int64   `json:"part_id"`
	Quantity qty.Qty `json:"quantity"`
	Cost     *int64  `json:"cost"` // hundredths, for all of them together; null: not said
}

type receiptFileInput struct {
	Key  string `json:"key"` // tmp/receipt/<workshop>/<user>/<random>
	Name string `json:"name"`
}

type receiptInput struct {
	Shop     string             `json:"shop"`
	BoughtOn string             `json:"bought_on"`
	Note     string             `json:"note"`
	Shipping *int64             `json:"shipping"`
	Currency string             `json:"currency"` // only read while the workshop has none yet
	Lines    []receiptLineInput `json:"lines"`
	Files    []receiptFileInput `json:"files"`    // when added; later: /files
	AssetID  int64              `json:"asset_id"` // the repair or project it was for (0: none): its shipping counts there

	boughtOn time.Time
}

// clean checks and tidies what was sent; now: to refuse a day still to come
// (a day ahead is fine: it is already tomorrow in some time zones).
func (in *receiptInput) clean(now time.Time) string {
	price := priceInput{Cost: in.Shipping, Shop: in.Shop, Currency: in.Currency}
	if msg := price.clean(); msg != "" {
		return msg
	}
	in.Shop, in.Currency, in.Note = price.Shop, price.Currency, strings.TrimSpace(in.Note)
	var err error
	in.boughtOn, err = time.Parse(day, in.BoughtOn)
	switch {
	case err != nil || in.boughtOn.Before(oldestReceipt):
		return "Enter the day it was bought."
	case in.boughtOn.After(now.UTC().Add(24 * time.Hour)):
		return "The day it was bought cannot be in the future."
	case utf8.RuneCountInString(in.Note) > 2000 || strings.ContainsRune(in.Note, 0):
		return "The note can be at most 2000 characters."
	case len(in.Lines) > maxReceiptLines:
		return fmt.Sprintf("A receipt can list at most %d parts.", maxReceiptLines)
	case len(in.Files) > maxReceiptFiles:
		return fmt.Sprintf("A receipt can have at most %d photos and PDFs.", maxReceiptFiles)
	}
	seen := map[int64]bool{}
	for _, l := range in.Lines {
		switch {
		case l.PartID <= 0 || l.Quantity <= 0 || l.Quantity > maxPerUse:
			return "Each part needs a quantity above 0, at most 10000."
		case l.Cost != nil && (*l.Cost < 0 || *l.Cost > maxCost):
			return "The price must be 0 or more."
		case seen[l.PartID]:
			return "A part is on the receipt twice: put them on one line."
		}
		seen[l.PartID] = true
	}
	return ""
}

func (in *receiptInput) hasPrice() bool {
	return in.Shipping != nil || slices.ContainsFunc(in.Lines, func(l receiptLineInput) bool { return l.Cost != nil })
}

// boughtAt is where a day's purchase goes in the parts' history: today's is
// now, an earlier one the middle of its day.
func boughtAt(on, now time.Time) time.Time {
	if noon := on.Add(12 * time.Hour); on.Format(day) < now.UTC().Format(day) {
		return noon
	}
	return now
}

func optInt8(n *int64) pgtype.Int8 {
	if n == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *n, Valid: true}
}

func readReceipt(c *gin.Context) (in receiptInput, ok bool) {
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

func noParts(c *gin.Context) {
	apiError(c, http.StatusBadRequest, "no_parts", "Add the parts that were bought.")
}

// POST /v1/workshops/:slug/receipts: the parts on it go into the stock.
func (s *Server) addReceipt(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, true)
	if !ok {
		return
	}
	in, ok := readReceipt(c)
	if !ok {
		return
	}
	if len(in.Lines) == 0 {
		noParts(c)
		return
	}
	item, ok := s.receiptItem(c, wc, in.AssetID)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	files := make([]store.AddReceiptFileParams, 0, len(in.Files))
	dropFiles := func() {
		for _, f := range files {
			s.deleteReceiptFile(f.Key, f.ThumbKey)
		}
	}
	for _, f := range in.Files {
		p, ok := s.storeReceiptFile(c, wc, f)
		if !ok {
			dropFiles()
			return
		}
		files = append(files, p)
	}
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		cur, err := receiptCurrency(ctx, c, q, wc, pgtype.Text{}, in)
		if err != nil {
			return err
		}
		id, err = q.AddReceipt(ctx, store.AddReceiptParams{WorkshopID: wc.w.ID, Shop: in.Shop, BoughtOn: pgtype.Date{Time: in.boughtOn, Valid: true},
			Currency: cur, Shipping: optInt8(in.Shipping), Note: in.Note, AssetID: item, CreatedBy: pgtype.Int8{Int64: wc.user.UserID, Valid: true}})
		if err != nil {
			return err
		}
		if err := setReceiptLines(ctx, c, q, wc, id, cur, in.Shop, boughtAt(in.boughtOn, time.Now()), nil, in.Lines); err != nil {
			return err
		}
		for _, f := range files {
			f.ReceiptID = id
			if err := q.AddReceiptFile(ctx, f); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		dropFiles() // the uploads stay: sending the form again finds them
		if _, handled := err.(errHandled); !handled {
			internalError(c, err)
		}
		return
	}
	for _, f := range in.Files {
		s.deleteQuietly(f.Key)
	}
	s.receiptJSON(c, http.StatusCreated, wc, id)
}

// PUT /v1/workshops/:slug/receipts/:rid: as when added, without the files.
// The stock follows the difference.
func (s *Server) updateReceipt(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := receiptParam(c)
	if !ok {
		return
	}
	in, ok := readReceipt(c)
	if !ok {
		return
	}
	item, ok := s.receiptItem(c, wc, in.AssetID)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		r, err := lockReceipt(ctx, c, q, wc, id)
		if err != nil {
			return err
		}
		if len(in.Lines) == 0 && r.GoneParts == 0 {
			noParts(c)
			return errHandled{}
		}
		cur, err := receiptCurrency(ctx, c, q, wc, r.Currency, in)
		if err != nil {
			return err
		}
		current, err := q.ListReceiptLines(ctx, pgtype.Int8{Int64: id, Valid: true})
		if err != nil {
			return err
		}
		if err := q.SetReceipt(ctx, store.SetReceiptParams{ID: id, Shop: in.Shop, BoughtOn: pgtype.Date{Time: in.boughtOn, Valid: true},
			Currency: cur, Shipping: optInt8(in.Shipping), Note: in.Note, AssetID: item}); err != nil {
			return err
		}
		// Parts added to it later were bought with the others.
		at := boughtAt(in.boughtOn, time.Now())
		if in.boughtOn.Equal(r.BoughtOn.Time) {
			at = boughtAt(in.boughtOn, r.CreatedAt)
		}
		if err := setReceiptLines(ctx, c, q, wc, id, cur, in.Shop, at, current, in.Lines); err != nil {
			return err
		}
		rid := pgtype.Int8{Int64: id, Valid: true}
		if !in.boughtOn.Equal(r.BoughtOn.Time) {
			if err := q.SetReceiptLinesBought(ctx, store.SetReceiptLinesBoughtParams{ReceiptID: rid, CreatedAt: at}); err != nil {
				return err
			}
		}
		return q.SetReceiptLinesShop(ctx, store.SetReceiptLinesShopParams{ReceiptID: rid, Shop: in.Shop})
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.receiptJSON(c, http.StatusOK, wc, id)
}

// DELETE /v1/workshops/:slug/receipts/:rid: its parts leave the stock again,
// and its files go.
func (s *Server) deleteReceipt(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := receiptParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var files []store.ListReceiptFilesRow
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := lockReceipt(ctx, c, q, wc, id); err != nil {
			return err
		}
		current, err := q.ListReceiptLines(ctx, pgtype.Int8{Int64: id, Valid: true})
		if err != nil {
			return err
		}
		if err := setReceiptLines(ctx, c, q, wc, id, pgtype.Text{}, "", time.Time{}, current, nil); err != nil {
			return err
		}
		if files, err = q.ListReceiptFiles(ctx, id); err != nil {
			return err
		}
		return q.DeleteReceipt(ctx, id)
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	for _, f := range files {
		s.deleteReceiptFile(f.Key, f.ThumbKey)
	}
	c.Status(http.StatusNoContent)
}

func lockReceipt(ctx context.Context, c *gin.Context, q *store.Queries, wc workshopCtx, id int64) (store.Receipt, error) {
	r, err := q.GetReceiptForUpdate(ctx, store.GetReceiptForUpdateParams{ID: id, WorkshopID: wc.w.ID})
	if isNotFound(err) {
		receiptNotFound(c)
		return r, errHandled{}
	}
	return r, err
}

// receiptCurrency is what its prices are in: its own once it has one, else
// the workshop's (which the first price chooses). None without a price.
func receiptCurrency(ctx context.Context, c *gin.Context, q *store.Queries, wc workshopCtx, own pgtype.Text, in receiptInput) (pgtype.Text, error) {
	if own.Valid || !in.hasPrice() {
		return own, nil
	}
	some := int64(0)
	_, cur, err := priceValues(ctx, c, q, wc.w.ID, wc.w.Currency, priceInput{Cost: &some, Currency: in.Currency})
	return cur, err
}

// setReceiptLines makes a receipt's lines what was sent, and the stock of
// each part follows the difference. at: when parts added now were bought.
func setReceiptLines(ctx context.Context, c *gin.Context, q *store.Queries, wc workshopCtx, receiptID int64, cur pgtype.Text, shop string, at time.Time,
	current []store.ListReceiptLinesRow, want []receiptLineInput) error {
	had := map[int64]store.ListReceiptLinesRow{}
	delta := map[int64]qty.Qty{}
	for _, l := range current {
		had[l.PartID] = l
		delta[l.PartID] -= l.Quantity
	}
	keep := map[int64]bool{}
	for _, l := range want {
		keep[l.PartID] = true
		delta[l.PartID] += l.Quantity
	}
	// Always in the same order, so two receipts at once never wait for each other.
	parts := make([]int64, 0, len(delta))
	for id := range delta {
		parts = append(parts, id)
	}
	slices.Sort(parts)
	for _, id := range parts {
		if delta[id] == 0 {
			continue
		}
		p, err := q.GetWorkshopPartForUpdate(ctx, store.GetWorkshopPartForUpdateParams{ID: id, WorkshopID: pgtype.Int8{Int64: wc.w.ID, Valid: true}})
		if isNotFound(err) {
			apiError(c, http.StatusBadRequest, "unknown_part", "Choose parts of this workshop.")
			return errHandled{}
		}
		if err != nil {
			return err
		}
		if n := stockOf(p) + delta[id]; n > maxStock || n < -maxStock {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("%s: stock can be at most %d.", p.Name, maxStockQuantity))
			return errHandled{}
		}
		if _, err := q.ApplyStockDelta(ctx, store.ApplyStockDeltaParams{ID: id, Delta: delta[id]}); err != nil {
			return err
		}
	}
	for _, l := range current {
		if !keep[l.PartID] {
			if err := q.DeleteStockMovement(ctx, l.ID); err != nil {
				return err
			}
		}
	}
	for _, l := range want {
		var lineCur pgtype.Text
		if l.Cost != nil {
			lineCur = cur
		}
		var err error
		if old, ok := had[l.PartID]; ok {
			err = q.SetReceiptLine(ctx, store.SetReceiptLineParams{ID: old.ID, Delta: l.Quantity, Cost: optInt8(l.Cost), Currency: lineCur})
		} else {
			err = q.AddReceiptLine(ctx, store.AddReceiptLineParams{AssetID: l.PartID, Delta: l.Quantity, ReceiptID: pgtype.Int8{Int64: receiptID, Valid: true},
				CreatedBy: pgtype.Int8{Int64: wc.user.UserID, Valid: true}, Cost: optInt8(l.Cost), Currency: lineCur, Shop: shop, CreatedAt: at})
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// ---- the paper itself ------------------------------------------------------------------------

func tmpReceiptPrefix(workshopID, userID int64) string {
	return fmt.Sprintf("tmp/receipt/%d/%d/", workshopID, userID)
}

// POST /v1/workshops/:slug/receipt-files/upload {content_type, size} -> a
// presigned PUT for one photo or PDF (also for a receipt not added yet)
func (s *Server) presignReceiptFile(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, true)
	if !ok {
		return
	}
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if !logoTypes[in.ContentType] && in.ContentType != "application/pdf" {
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a photo (PNG, JPEG or WebP) or a PDF.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxPhotoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A photo or PDF can be at most 15 MB.")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpReceiptPrefix(wc.w.ID, wc.user.UserID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, up)
}

func cleanFileName(name string) string {
	name = path.Base(strings.ReplaceAll(strings.ReplaceAll(name, "\x00", ""), `\`, "/"))
	name = strings.Join(strings.Fields(strings.ToValidUTF8(name, "")), " ")
	if r := []rune(name); len(r) > 120 {
		name = string(r[:120])
	}
	if name == "" || name == "." || name == "/" {
		name = "Receipt"
	}
	return name
}

// storeReceiptFile checks an upload by its bytes and keeps it: a photo is
// re-encoded (its metadata, such as where it was taken, goes), a PDF is kept
// as it is. The upload itself is left for the caller to remove.
func (s *Server) storeReceiptFile(c *gin.Context, wc workshopCtx, f receiptFileInput) (store.AddReceiptFileParams, bool) {
	ctx := c.Request.Context()
	out := store.AddReceiptFileParams{Name: cleanFileName(f.Name), CreatedBy: pgtype.Int8{Int64: wc.user.UserID, Valid: true}}
	if !strings.HasPrefix(f.Key, tmpReceiptPrefix(wc.w.ID, wc.user.UserID)) || strings.Contains(f.Key, "..") || len(f.Key) > 200 {
		apiError(c, http.StatusBadRequest, "invalid_key", "Upload the photo or PDF first.")
		return out, false
	}
	raw, err := s.store.Get(ctx, f.Key, imaging.MaxPhotoBytes)
	if err != nil {
		apiError(c, http.StatusBadRequest, "upload_missing", "The upload did not arrive. Please try again.")
		return out, false
	}
	base := fmt.Sprintf("receipts/%d/%s", wc.w.ID, randomHex(16))
	if strings.Contains(string(raw[:min(len(raw), 1024)]), "%PDF-") {
		out.Key, out.Size = base+"/"+safeFileName(out.Name), int64(len(raw))
		if err := s.store.Copy(ctx, f.Key, out.Key, "application/pdf"); err != nil {
			internalError(c, err)
			return out, false
		}
		return out, true
	}
	photo, err := imaging.ProcessPhoto(raw)
	if errors.Is(err, imaging.ErrNotAnImage) {
		apiError(c, http.StatusBadRequest, "invalid_file", fmt.Sprintf("%s is not a photo or a PDF.", out.Name))
		return out, false
	}
	if errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrPhotoTooSmall) {
		apiError(c, http.StatusBadRequest, "invalid_image", capitalize(err.Error())+".")
		return out, false
	}
	if err != nil {
		internalError(c, err)
		return out, false
	}
	out.Key, out.ThumbKey = base+".jpg", pgtype.Text{String: base + "-thumb.jpg", Valid: true}
	out.Width, out.Height = pgtype.Int4{Int32: int32(photo.Width), Valid: true}, pgtype.Int4{Int32: int32(photo.Height), Valid: true}
	out.Size = int64(len(photo.Large))
	if err := s.putPhoto(ctx, out.Key, out.ThumbKey.String, photo); err != nil {
		internalError(c, err)
		return out, false
	}
	return out, true
}

func (s *Server) deleteReceiptFile(key string, thumb pgtype.Text) {
	s.deleteQuietly(key)
	if thumb.Valid {
		s.deleteQuietly(thumb.String)
	}
}

// POST /v1/workshops/:slug/receipts/:rid/files {"key", "name"}: one more
// photo or PDF, on a receipt already there.
func (s *Server) addReceiptFile(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := receiptParam(c)
	if !ok {
		return
	}
	var in receiptFileInput
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	ctx := c.Request.Context()
	if _, err := s.q.GetReceipt(ctx, store.GetReceiptParams{ID: id, WorkshopID: wc.w.ID}); isNotFound(err) { // before the work on the file
		receiptNotFound(c)
		return
	} else if err != nil {
		internalError(c, err)
		return
	}
	f, ok := s.storeReceiptFile(c, wc, in)
	if !ok {
		return
	}
	f.ReceiptID = id
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := lockReceipt(ctx, c, q, wc, id); err != nil { // serialise the count check
			return err
		}
		n, err := q.CountReceiptFiles(ctx, id)
		if err != nil {
			return err
		}
		if n >= maxReceiptFiles {
			apiError(c, http.StatusBadRequest, "too_many_files", fmt.Sprintf("A receipt can have at most %d photos and PDFs.", maxReceiptFiles))
			return errHandled{}
		}
		return q.AddReceiptFile(ctx, f)
	})
	if err != nil {
		s.deleteReceiptFile(f.Key, f.ThumbKey)
		if _, handled := err.(errHandled); !handled {
			internalError(c, err)
		}
		return
	}
	s.deleteQuietly(in.Key)
	s.receiptJSON(c, http.StatusCreated, wc, id)
}

// DELETE /v1/workshops/:slug/receipts/:rid/files/:file_id
func (s *Server) removeReceiptFile(c *gin.Context) {
	wc, ok := s.receiptWorkshop(c, true)
	if !ok {
		return
	}
	id, ok := receiptParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	fileID, _ := strconv.ParseInt(c.Param("file_id"), 10, 64)
	if _, err := s.q.GetReceipt(ctx, store.GetReceiptParams{ID: id, WorkshopID: wc.w.ID}); isNotFound(err) {
		receiptNotFound(c)
		return
	} else if err != nil {
		internalError(c, err)
		return
	}
	f, err := s.q.DeleteReceiptFile(ctx, store.DeleteReceiptFileParams{ID: fileID, ReceiptID: id})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "That file is not on this receipt.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.deleteReceiptFile(f.Key, f.ThumbKey)
	c.Status(http.StatusNoContent)
}
