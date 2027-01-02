package httpapi

// Parts that are with someone else for work: chrome, machining, upholstery.
// What went, to whom, for what, and when it was promised. Every part that went
// is a line of its own and stays open until somebody says it is back, or that
// it will not come back and why: so none is forgotten there. What it cost is
// one of the vehicle's costs (costs.go).
//
// For the workshop's people only. Past the day it was promised for, the
// vehicle says so in the list of repairs, and its people are told once
// (package sentout).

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

const (
	maxSentOut      = 300 // of one vehicle
	maxSentOutParts = 200 // in one
)

type sentPart struct {
	ID       int64  `json:"id"`
	BagID    int64  `json:"bag_id,omitempty"`
	Bag      int32  `json:"bag,omitempty"` // the number on it
	Name     string `json:"name"`
	Quantity int32  `json:"quantity"`
	State    string `json:"state"` // out, back, gone
	StateOn  string `json:"state_on,omitempty"`
	StateWhy string `json:"state_why,omitempty"`
}

type sentOut struct {
	ID         int64      `json:"id"`
	Shop       string     `json:"shop"`
	Contact    string     `json:"contact,omitempty"`
	Work       string     `json:"work"`
	Note       string     `json:"note,omitempty"`
	SentOn     string     `json:"sent_on"`
	PromisedOn string     `json:"promised_on,omitempty"`
	Job        *entryJob  `json:"job,omitempty"`
	Cost       *money     `json:"cost,omitempty"`
	Open       bool       `json:"open"` // something is still out
	Overdue    bool       `json:"overdue,omitempty"`
	Parts      []sentPart `json:"parts"`
}

func (s *Server) sentOut(ctx context.Context, item int64) ([]sentOut, error) {
	rows, err := s.q.ListSentOut(ctx, store.ListSentOutParams{AssetID: item})
	if err != nil {
		return nil, err
	}
	parts, err := s.q.ListSentOutParts(ctx, store.ListSentOutPartsParams{AssetID: item})
	if err != nil {
		return nil, err
	}
	of := map[int64][]sentPart{}
	for _, p := range parts {
		of[p.SentOutID] = append(of[p.SentOutID], sentPart{ID: p.ID, BagID: p.RemovedPartID.Int64, Bag: p.Bag, Name: p.Name, Quantity: p.Quantity, State: p.State, StateOn: dayText(p.StateOn), StateWhy: p.StateWhy})
	}
	out := make([]sentOut, 0, len(rows))
	for _, r := range rows {
		o := sentOut{ID: r.ID, Shop: r.Shop, Contact: r.Contact, Work: r.Work, Note: r.Note, SentOn: dayText(r.SentOn), PromisedOn: dayText(r.PromisedOn),
			Cost: toMoney(r.Amount, r.Currency), Open: r.Open, Overdue: r.Open && pastDay(r.PromisedOn), Parts: of[r.ID]}
		if o.Parts == nil {
			o.Parts = []sentPart{}
		}
		if r.JobID.Valid {
			o.Job = &entryJob{ID: r.JobID.Int64, Name: r.JobName}
		}
		out = append(out, o)
	}
	return out, nil
}

// ---- changing them ------------------------------------------------------------------------

type sentPartInput struct {
	ID       int64  `json:"id"`     // when changed: a line it has already
	BagID    int64  `json:"bag_id"` // a bag: the name may be left out
	Name     string `json:"name"`
	Quantity int32  `json:"quantity"` // 0: one
}

type sentOutInput struct {
	Shop       string          `json:"shop"`
	Contact    string          `json:"contact"`
	Work       string          `json:"work"`
	Note       string          `json:"note"`
	SentOn     string          `json:"sent_on"` // "": today
	PromisedOn string          `json:"promised_on"`
	JobID      int64           `json:"job_id"`
	Parts      []sentPartInput `json:"parts"`
	Amount     *int64          `json:"amount"` // hundredths; absent: not known yet
	Currency   string          `json:"currency"`

	sentOn, promisedOn pgtype.Date
}

func (in *sentOutInput) clean(now time.Time) (string, string) {
	var ok bool
	if in.Shop, ok = oneLine(in.Shop, 120); !ok || in.Shop == "" {
		return "shop", "Say who has it, in at most 120 characters."
	}
	if in.Contact, ok = oneLine(in.Contact, 200); !ok {
		return "contact", "How to reach them can be at most 200 characters."
	}
	if in.Work, ok = oneLine(in.Work, 500); !ok || in.Work == "" {
		return "work", "Say what they do with it, in at most 500 characters."
	}
	if in.Note, ok = someLines(in.Note, 1000); !ok {
		return "note", "The note can be at most 1000 characters."
	}
	if in.SentOn == "" {
		in.SentOn = now.UTC().Format(day)
	}
	on, ok := cleanDay(in.SentOn, now)
	if !ok {
		return "sent_on", "Enter the day it went, not in the future."
	}
	in.sentOn = pgtype.Date{Time: on, Valid: true}
	if in.promisedOn, ok = dayAfter(in.PromisedOn, on); !ok {
		return "promised_on", "It cannot be promised for before it went."
	}
	switch {
	case len(in.Parts) == 0:
		return "parts", "Say which parts went: each is ticked off when it is back."
	case len(in.Parts) > maxSentOutParts:
		return "parts", fmt.Sprintf("List at most %d parts.", maxSentOutParts)
	case in.Amount != nil && (*in.Amount < 0 || *in.Amount > maxCost):
		return "amount", "Enter the amount, 0 or more."
	}
	bags := map[int64]bool{}
	for i := range in.Parts {
		p := &in.Parts[i]
		if p.Name, ok = oneLine(p.Name, 120); !ok || (p.Name == "" && p.BagID == 0) {
			return "parts", "Name each part, in at most 120 characters."
		}
		if p.Quantity == 0 {
			p.Quantity = 1
		}
		if p.Quantity < 1 || p.Quantity > 99_999 {
			return "parts", "Count from 1 to 99,999."
		}
		if p.BagID != 0 && bags[p.BagID] {
			return "parts", "A bag is on the list twice."
		}
		bags[p.BagID] = true
	}
	return "", ""
}

func (s *Server) readSentOut(c *gin.Context) (ac assetCtx, in sentOutInput, job pgtype.Int8, ok bool) {
	if ac, ok = s.loadVehicleWork(c, true); !ok {
		return
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return ac, in, job, false
	}
	if field, msg := in.clean(time.Now()); msg != "" {
		badField(c, field, msg)
		return ac, in, job, false
	}
	job, ok = s.chosenJob(c, ac, in.JobID)
	return ac, in, job, ok
}

// goes puts one part on the list of what went. A bag must be off the vehicle
// and not out already.
func (p sentPartInput) goes(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, sent int64) error {
	if p.BagID != 0 {
		b, err := loadBag(ctx, c, q, ac, p.BagID)
		if err != nil {
			return err
		}
		if b.State == "refitted" {
			badField(c, "parts", fmt.Sprintf("Bag %d, %s, is back on the vehicle. Take that back first.", b.Number, b.Name))
			return errHandled{}
		}
		shop, err := q.BagIsOutAt(ctx, b.ID)
		if err == nil {
			badField(c, "parts", fmt.Sprintf("Bag %d, %s, is out at %s already.", b.Number, b.Name, shop))
			return errHandled{}
		}
		if !isNotFound(err) {
			return err
		}
		if p.Name == "" {
			p.Name = b.Name
		}
	}
	return q.AddSentOutPart(ctx, store.AddSentOutPartParams{SentOutID: sent, AssetID: ac.a.ID, BagID: optionalID(p.BagID), Name: p.Name, Quantity: p.Quantity})
}

// bill keeps what the work cost among the vehicle's costs: added, changed, or
// (no amount) taken out again.
func (in sentOutInput) bill(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, sent int64, cost, job pgtype.Int8) error {
	if in.Amount == nil {
		if !cost.Valid {
			return nil
		}
		_, err := q.DeleteItemCost(ctx, store.DeleteItemCostParams{ID: cost.Int64, AssetID: ac.a.ID})
		return err
	}
	cur, err := itemCurrency(ctx, c, q, ac, in.Currency)
	if err != nil {
		return err
	}
	what := in.Work
	if r := []rune(what); len(r) > 200 {
		what = string(r[:199]) + "…"
	}
	if cost.Valid {
		return q.SetSentOutAmount(ctx, store.SetSentOutAmountParams{ID: cost.Int64, Amount: *in.Amount, Currency: cur, Vendor: in.Shop, Description: what, JobID: job})
	}
	n, err := q.CountItemCosts(ctx, ac.a.ID)
	if err != nil {
		return err
	}
	if n >= maxItemCosts {
		apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("An item can list at most %d costs.", maxItemCosts))
		return errHandled{}
	}
	id, err := q.AddItemCost(ctx, store.AddItemCostParams{AssetID: ac.a.ID, JobID: job, Kind: "outside_work", Description: what, Vendor: in.Shop,
		PaidOn: pgtype.Date{Time: today(), Valid: true}, Amount: *in.Amount, Currency: cur, CreatedBy: pgInt8(ac.user.UserID)})
	if err != nil {
		return err
	}
	return q.SetSentOutCost(ctx, store.SetSentOutCostParams{ID: sent, CostID: pgInt8(id)})
}

// POST /v1/assets/:id/sent-out
func (s *Server) addSentOut(c *gin.Context) {
	ac, in, job, ok := s.readSentOut(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		n, err := q.CountSentOut(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxSentOut {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("A vehicle can list at most %d of them.", maxSentOut))
			return errHandled{}
		}
		if id, err = q.AddSentOut(ctx, store.AddSentOutParams{AssetID: ac.a.ID, Shop: in.Shop, Contact: in.Contact, Work: in.Work, Note: in.Note,
			SentOn: in.sentOn, PromisedOn: in.promisedOn, JobID: job, CreatedBy: pgInt8(ac.user.UserID)}); err != nil {
			return err
		}
		for _, p := range in.Parts {
			if err := p.goes(ctx, c, q, ac, id); err != nil {
				return err
			}
		}
		if err := in.bill(ctx, c, q, ac, id, pgtype.Int8{}, job); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func sentOutNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "That is no longer on this vehicle's list.")
}

func (s *Server) loadSentOut(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx) (store.SentOut, error) {
	o, err := q.GetSentOut(ctx, store.GetSentOutParams{ID: idParam(c, "sid"), AssetID: ac.a.ID})
	if isNotFound(err) {
		sentOutNotFound(c)
		return o, errHandled{}
	}
	return o, err
}

// PUT /v1/assets/:id/sent-out/:sid: as when added; the parts with an id stay as
// they are (out, or back since), those left out are taken off the list.
func (s *Server) updateSentOut(c *gin.Context) {
	ac, in, job, ok := s.readSentOut(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		was, err := s.loadSentOut(ctx, c, q, ac)
		if err != nil {
			return err
		}
		if err := q.SetSentOut(ctx, store.SetSentOutParams{ID: was.ID, Shop: in.Shop, Contact: in.Contact, Work: in.Work, Note: in.Note,
			SentOn: in.sentOn, PromisedOn: in.promisedOn, JobID: job}); err != nil {
			return err
		}
		keep := []int64{}
		for _, p := range in.Parts {
			if p.ID != 0 {
				keep = append(keep, p.ID)
			}
		}
		if err := q.KeepSentOutParts(ctx, store.KeepSentOutPartsParams{SentOutID: was.ID, Ids: keep}); err != nil {
			return err
		}
		for _, p := range in.Parts {
			if p.ID == 0 {
				if err := p.goes(ctx, c, q, ac, was.ID); err != nil {
					return err
				}
				continue
			}
			if p.Name == "" {
				badField(c, "parts", "Name each part, in at most 120 characters.")
				return errHandled{}
			}
			n, err := q.SetSentOutPart(ctx, store.SetSentOutPartParams{ID: p.ID, SentOutID: was.ID, Name: p.Name, Quantity: p.Quantity})
			if err != nil {
				return err
			}
			if n == 0 {
				apiError(c, http.StatusConflict, "changed", "The list of parts changed meanwhile. Open it again.")
				return errHandled{}
			}
		}
		if err := in.bill(ctx, c, q, ac, was.ID, was.CostID, job); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// POST /v1/assets/:id/sent-out/:sid/back {"on": "2026-12-31", "parts": [{"id", "state": "back"|"gone"|"out", "why"}]}
// Only the parts named change.
func (s *Server) sentOutBack(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	var in struct {
		On    string `json:"on"` // "": today
		Parts []struct {
			ID    int64  `json:"id"`
			State string `json:"state"`
			Why   string `json:"why"`
		} `json:"parts"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	now := time.Now()
	if in.On == "" {
		in.On = now.UTC().Format(day)
	}
	on, fine := cleanDay(in.On, now)
	if !fine {
		badField(c, "on", "Enter the day it came back, not in the future.")
		return
	}
	if len(in.Parts) == 0 || len(in.Parts) > maxSentOutParts {
		badField(c, "parts", "Tick the parts that are back.")
		return
	}
	for i := range in.Parts {
		p := &in.Parts[i]
		var short bool
		p.Why, short = oneLine(p.Why, 300)
		switch {
		case p.State != "back" && p.State != "gone" && p.State != "out":
			badField(c, "parts", "Say whether each part is back.")
			return
		case p.State == "gone" && (p.Why == "" || !short):
			badField(c, "why", "Say why it will not come back, in at most 300 characters.")
			return
		case p.State != "gone":
			p.Why = ""
		}
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		o, err := s.loadSentOut(ctx, c, q, ac)
		if err != nil {
			return err
		}
		if on.Before(o.SentOn.Time) {
			badField(c, "on", "It cannot be back before it went.")
			return errHandled{}
		}
		for _, p := range in.Parts {
			n, err := q.SetSentOutPartState(ctx, store.SetSentOutPartStateParams{ID: p.ID, SentOutID: o.ID, State: p.State, StateOn: pgtype.Date{Time: on, Valid: p.State != "out"}, StateWhy: p.Why})
			if isUniqueViolation(err) {
				badField(c, "parts", "That bag is out somewhere else meanwhile.")
				return errHandled{}
			}
			if err != nil {
				return err
			}
			if n == 0 {
				apiError(c, http.StatusConflict, "changed", "The list of parts changed meanwhile. Open it again.")
				return errHandled{}
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// DELETE /v1/assets/:id/sent-out/:sid. What it cost stays among the costs.
func (s *Server) deleteSentOut(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	n, err := s.q.DeleteSentOut(c.Request.Context(), store.DeleteSentOutParams{ID: idParam(c, "sid"), AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		sentOutNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}
