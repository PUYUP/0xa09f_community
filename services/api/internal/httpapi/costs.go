package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// What a repair or project cost, all of it: the parts used from the stock (by
// what was paid for them, prices.go), the shipping on receipts for it, and its
// own costs (outside work, materials, the item itself, ...). Each amount keeps
// its currency and nothing is converted, so the totals are the money spent.
//
// Members only, like every price. A job has its share; a job and the item can
// have a budget to hold against it.

const maxItemCosts = 500

// costKinds in the order they are added up on the page. stock is worked out;
// the others are kinds of item_costs (item_costs_kind_check).
var costKinds = []string{"stock", "part", "material", "outside_work", "shipping", "tool_hire", "other", "item", "money_back"}

var ownCostKinds = map[string]bool{"item": true, "part": true, "material": true, "outside_work": true, "shipping": true, "tool_hire": true, "other": true, "money_back": true}

type costLine struct {
	ID          int64     `json:"id"`
	Kind        string    `json:"kind"`
	Description string    `json:"description"`
	Vendor      string    `json:"vendor"`
	PaidOn      string    `json:"paid_on"` // 2026-12-31
	Cost        money     `json:"cost"`    // money_back: subtracted in the totals
	JobID       int64     `json:"job_id,omitempty"`
	By          string    `json:"by"`
	CreatedAt   time.Time `json:"created_at"`
}

type costReceipt struct {
	ID       int64  `json:"id"`
	Shop     string `json:"shop"`
	BoughtOn string `json:"bought_on"`
	Parts    int32  `json:"parts"`
	Shipping *money `json:"shipping,omitempty"`
}

type kindCost struct {
	Kind  string  `json:"kind"`
	Total costSum `json:"total"`
}

type itemCosts struct {
	Total    costSum       `json:"total"`
	Kinds    []kindCost    `json:"kinds"`
	Lines    []costLine    `json:"lines"`
	Receipts []costReceipt `json:"receipts"`
	Budget   *money        `json:"budget,omitempty"`
	// What is in no job, when the item has jobs.
	NoJob *costSum `json:"no_job,omitempty"`
}

// put adds one row of ItemCostTotals.
func (s *costSum) put(r store.ItemCostTotalsRow) {
	if r.Currency == "" {
		s.Unpriced += r.Parts
		return
	}
	s.add(&money{Amount: r.Amount, Currency: r.Currency})
}

// itemCosts adds an item's costs up, and gives each of its jobs its share.
func (s *Server) itemCosts(ctx context.Context, ac assetCtx, jobs []itemJob) (*itemCosts, error) {
	rows, err := s.q.ItemCostTotals(ctx, ac.a.ID)
	if err != nil {
		return nil, err
	}
	out := itemCosts{Total: costSum{Totals: []money{}}, Kinds: []kindCost{}, Lines: []costLine{}, Receipts: []costReceipt{}, Budget: toMoney(ac.a.Budget, ac.a.BudgetCurrency)}
	byKind, byJob := map[string]*costSum{}, map[int64]*costSum{}
	sum := func(m *costSum) *costSum {
		if m == nil {
			return &costSum{Totals: []money{}}
		}
		return m
	}
	for _, r := range rows {
		out.Total.put(r)
		byKind[r.Kind], byJob[r.JobID] = sum(byKind[r.Kind]), sum(byJob[r.JobID])
		byKind[r.Kind].put(r)
		byJob[r.JobID].put(r)
	}
	for _, k := range costKinds {
		if t := byKind[k]; t != nil {
			out.Kinds = append(out.Kinds, kindCost{Kind: k, Total: *t})
		}
	}
	for i := range jobs {
		jobs[i].Cost = sum(byJob[jobs[i].ID])
	}
	if len(jobs) > 0 {
		out.NoJob = sum(byJob[0])
	}
	lines, err := s.q.ListItemCosts(ctx, ac.a.ID)
	if err != nil {
		return nil, err
	}
	for _, l := range lines {
		out.Lines = append(out.Lines, costLine{ID: l.ID, Kind: l.Kind, Description: l.Description, Vendor: l.Vendor, PaidOn: l.PaidOn.Time.Format(day),
			Cost: money{Amount: l.Amount, Currency: l.Currency}, JobID: l.JobID.Int64, By: byLabel(l.ByName, l.ByHandle), CreatedAt: l.CreatedAt})
	}
	receipts, err := s.q.ListItemReceipts(ctx, ac.a.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range receipts {
		out.Receipts = append(out.Receipts, costReceipt{ID: r.ID, Shop: r.Shop, BoughtOn: r.BoughtOn.Time.Format(day), Parts: r.Parts, Shipping: toMoney(r.Shipping, r.Currency)})
	}
	return &out, nil
}

// ---- changing them ------------------------------------------------------------------------

// itemCurrency is what an amount on an item is in: the one chosen, else the
// workshop's. The first one chosen becomes the workshop's.
func itemCurrency(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, chosen string) (string, error) {
	if chosen == "" && ac.w != nil && ac.w.Currency.Valid {
		return ac.w.Currency.String, nil
	}
	if chosen == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "currency_needed", "field": "currency", "message": "Choose the currency."})
		return "", errHandled{}
	}
	cur, ok := cleanCurrency(chosen)
	if !ok {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "currency", "message": "Choose a currency."})
		return "", errHandled{}
	}
	if ac.w != nil && !ac.w.Currency.Valid {
		return cur, q.StartWorkshopCurrency(ctx, store.StartWorkshopCurrencyParams{ID: ac.w.ID, Currency: cur})
	}
	return cur, nil
}

// budgetValues is a budget as stored, with its currency (amount nil: none).
func budgetValues(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, amount *int64, chosen string) (pgtype.Int8, pgtype.Text, error) {
	if amount == nil {
		return pgtype.Int8{}, pgtype.Text{}, nil
	}
	cur, err := itemCurrency(ctx, c, q, ac, chosen)
	return pgInt8(*amount), pgtype.Text{String: cur, Valid: err == nil}, err
}

type costInput struct {
	Kind        string `json:"kind"`
	Description string `json:"description"`
	Vendor      string `json:"vendor"`
	PaidOn      string `json:"paid_on"`
	Amount      *int64 `json:"amount"`   // hundredths
	Currency    string `json:"currency"` // "": the workshop's
	JobID       int64  `json:"job_id"`   // 0: none

	paidOn time.Time
}

func (in *costInput) clean(now time.Time) string {
	var ok bool
	if !ownCostKinds[in.Kind] {
		return "Choose what kind of cost it is."
	}
	if in.Description, ok = oneLine(in.Description, 200); !ok || in.Description == "" {
		return "Say what it was for, at most 200 characters."
	}
	if in.Vendor, ok = oneLine(in.Vendor, 120); !ok {
		return "Who was paid can be at most 120 characters."
	}
	var err error
	in.paidOn, err = time.Parse(day, in.PaidOn)
	switch {
	case in.Amount == nil || *in.Amount < 0 || *in.Amount > maxCost:
		return "Enter the amount, 0 or more."
	case err != nil || in.paidOn.Year() < 1900:
		return "Enter the day it was paid."
	case in.paidOn.After(now.UTC().Add(24 * time.Hour)):
		return "The day it was paid cannot be in the future."
	}
	return ""
}

func (s *Server) readCost(c *gin.Context) (ac assetCtx, in costInput, job pgtype.Int8, ok bool) {
	if ac, ok = s.loadWork(c); !ok {
		return
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return ac, in, job, false
	}
	if msg := in.clean(time.Now()); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return ac, in, job, false
	}
	job, ok = s.chosenJob(c, ac, in.JobID)
	return ac, in, job, ok
}

// POST /v1/assets/:id/costs
func (s *Server) addItemCost(c *gin.Context) {
	ac, in, job, ok := s.readCost(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		n, err := q.CountItemCosts(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxItemCosts {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("An item can list at most %d costs.", maxItemCosts))
			return errHandled{}
		}
		cur, err := itemCurrency(ctx, c, q, ac, in.Currency)
		if err != nil {
			return err
		}
		if id, err = q.AddItemCost(ctx, store.AddItemCostParams{AssetID: ac.a.ID, JobID: job, Kind: in.Kind, Description: in.Description, Vendor: in.Vendor,
			PaidOn: pgtype.Date{Time: in.paidOn, Valid: true}, Amount: *in.Amount, Currency: cur, CreatedBy: pgInt8(ac.user.UserID)}); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func costNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "That cost is no longer listed.")
}

// PUT /v1/assets/:id/costs/:cost_id: as when added.
func (s *Server) updateItemCost(c *gin.Context) {
	ac, in, job, ok := s.readCost(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		cur, err := itemCurrency(ctx, c, q, ac, in.Currency)
		if err != nil {
			return err
		}
		n, err := q.SetItemCost(ctx, store.SetItemCostParams{ID: idParam(c, "cost_id"), AssetID: ac.a.ID, JobID: job, Kind: in.Kind, Description: in.Description,
			Vendor: in.Vendor, PaidOn: pgtype.Date{Time: in.paidOn, Valid: true}, Amount: *in.Amount, Currency: cur})
		if err == nil && n == 0 {
			costNotFound(c)
			return errHandled{}
		}
		return err
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// DELETE /v1/assets/:id/costs/:cost_id
func (s *Server) deleteItemCost(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteItemCost(c.Request.Context(), store.DeleteItemCostParams{ID: idParam(c, "cost_id"), AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		costNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}

// PUT /v1/assets/:id/budget {"budget", "currency"}: null takes it off.
func (s *Server) setItemBudget(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	var in struct {
		Budget   *int64 `json:"budget"`
		Currency string `json:"currency"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if in.Budget != nil && (*in.Budget < 1 || *in.Budget > maxCost) {
		apiError(c, http.StatusBadRequest, "invalid", "A budget must be above 0.")
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		budget, cur, err := budgetValues(ctx, c, q, ac, in.Budget, in.Currency)
		if err != nil {
			return err
		}
		return q.SetItemBudget(ctx, store.SetItemBudgetParams{ID: ac.a.ID, Budget: budget, Currency: cur})
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// ---- a receipt's item -----------------------------------------------------------------------

// boughtFor is the repair or project a receipt's parts were bought for.
type boughtFor struct {
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	VehicleType string `json:"vehicle_type,omitempty"`
	Name        string `json:"name"`
}

// receiptItem checks the item a receipt names (0: none).
func (s *Server) receiptItem(c *gin.Context, wc workshopCtx, id int64) (pgtype.Int8, bool) {
	if id == 0 {
		return pgtype.Int8{}, true
	}
	d, err := s.q.GetWorkshopDevice(c.Request.Context(), store.GetWorkshopDeviceParams{ID: id, WorkshopID: pgInt8(wc.w.ID)})
	if isNotFound(err) || (err == nil && !hasJobs(d.Kind)) {
		apiError(c, http.StatusBadRequest, "unknown_item", "Choose one of this workshop's repairs or projects.")
		return pgtype.Int8{}, false
	}
	if err != nil {
		internalError(c, err)
		return pgtype.Int8{}, false
	}
	return pgInt8(d.ID), true
}
