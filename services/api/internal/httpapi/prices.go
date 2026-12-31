package httpapi

import (
	"context"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/currency"

	"a09f/api/internal/store"
)

// What parts cost. A purchase (parts added to the stock) can say what was
// paid for all of them together, as on the receipt, and where. From that:
// a part's last and average price, what the parts in a job cost (the average
// paid by the time they were used, see stock_use_cost in migration 00054),
// and what a shopping list should come to (at the last price).
//
// Members only, everywhere, like parts themselves. Prices keep their own
// currency and are never converted: sums are per currency.

const maxCost = 100_000_000_000_000 // hundredths: also the CHECK in the table

// money is an amount in whole hundredths of the currency's unit (IDR 20,000
// is 2000000), for every currency.
type money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// costSum adds up prices: one total per currency, and how many different
// parts have no price (so a total never looks complete when it is not).
type costSum struct {
	Totals   []money `json:"totals"`
	Unpriced int32   `json:"unpriced"`
}

func (s *costSum) add(m *money) {
	if m == nil {
		s.Unpriced++
		return
	}
	for i := range s.Totals {
		if s.Totals[i].Currency == m.Currency {
			s.Totals[i].Amount += m.Amount
			return
		}
	}
	s.Totals = append(s.Totals, *m)
}

// partPrice is what a part costs, by its purchases.
type partPrice struct {
	Currency string `json:"currency"`
	// The last purchase: what was paid for how many.
	LastCost     int64     `json:"last_cost"`
	LastQuantity int32     `json:"last_quantity"`
	LastShop     string    `json:"last_shop"`
	LastAt       time.Time `json:"last_at"`
	// Every purchase in that currency together: the average is cost / quantity.
	TotalCost     int64 `json:"total_cost"`
	TotalQuantity int64 `json:"total_quantity"`
}

func (s *Server) partPrice(ctx context.Context, partID int64) (*partPrice, error) {
	p, err := s.q.PartPrice(ctx, partID)
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &partPrice{Currency: p.Currency, LastCost: p.LastCost, LastQuantity: p.LastQuantity, LastShop: p.LastShop, LastAt: p.LastAt,
		TotalCost: p.TotalCost, TotalQuantity: p.TotalQuantity}, nil
}

// partsCost is what the parts that went into a job cost.
func (s *Server) partsCost(ctx context.Context, assetID int64) (*costSum, error) {
	rows, err := s.q.PartsUsedCosts(ctx, pgtype.Int8{Int64: assetID, Valid: true})
	if err != nil {
		return nil, err
	}
	out := costSum{Totals: []money{}}
	for _, r := range rows {
		if r.Currency == "" {
			out.Unpriced = r.Parts
		} else {
			out.Totals = append(out.Totals, money{Amount: r.Cost, Currency: r.Currency})
		}
	}
	return &out, nil
}

// estimates is what buying n of each part would cost at its last price
// (parts without one are left out).
func (s *Server) estimates(ctx context.Context, toBuy map[int64]int32) (map[int64]*money, error) {
	ids := make([]int64, 0, len(toBuy))
	for id := range toBuy {
		ids = append(ids, id)
	}
	out := map[int64]*money{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.LastPrices(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.AssetID] = &money{Amount: share(r.Cost, toBuy[r.AssetID], r.Quantity), Currency: r.Currency}
	}
	return out, nil
}

// share is cost * n / of, rounded to the nearest hundredth (big: the product
// can pass 64 bits).
func share(cost int64, n, of int32) int64 {
	num := new(big.Int).Mul(big.NewInt(cost), big.NewInt(2*int64(n)))
	num.Add(num, big.NewInt(int64(of)))
	return num.Quo(num, big.NewInt(2*int64(of))).Int64()
}

func toMoney(amount pgtype.Int8, cur pgtype.Text) *money {
	if !amount.Valid || !cur.Valid {
		return nil
	}
	return &money{Amount: amount.Int64, Currency: cur.String}
}

// ---- recording a price ------------------------------------------------------------------

// priceInput is what was paid for the parts added, all together.
type priceInput struct {
	Cost *int64 `json:"cost"` // hundredths; null: not said
	Shop string `json:"shop"`
	// Only read while the workshop has no currency yet: it becomes its own.
	Currency string `json:"currency"`
}

func cleanCurrency(s string) (string, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if _, err := currency.ParseISO(s); err != nil {
		return "", false
	}
	return s, true
}

func (in *priceInput) clean() string {
	in.Shop = strings.TrimSpace(in.Shop)
	switch {
	case in.Cost != nil && (*in.Cost < 0 || *in.Cost > maxCost):
		return "The price must be 0 or more."
	case utf8.RuneCountInString(in.Shop) > 120 || strings.ContainsRune(in.Shop, 0):
		return "The shop can be at most 120 characters."
	}
	if in.Currency != "" {
		c, ok := cleanCurrency(in.Currency)
		if !ok {
			return "Choose a currency."
		}
		in.Currency = c
	}
	return ""
}

// priceValues is the price as stored: the cost with the workshop's currency
// (which the first price chooses). Run it in the transaction that stores it.
func priceValues(ctx context.Context, c *gin.Context, q *store.Queries, workshopID int64, known pgtype.Text, in priceInput) (pgtype.Int8, pgtype.Text, error) {
	if in.Cost == nil {
		return pgtype.Int8{}, pgtype.Text{}, nil
	}
	cur := known.String
	if !known.Valid {
		if in.Currency == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "currency_needed", "field": "currency", "message": "Choose the currency of the price."})
			return pgtype.Int8{}, pgtype.Text{}, errHandled{}
		}
		cur = in.Currency
		if err := q.StartWorkshopCurrency(ctx, store.StartWorkshopCurrencyParams{ID: workshopID, Currency: in.Currency}); err != nil {
			return pgtype.Int8{}, pgtype.Text{}, err
		}
	}
	return pgtype.Int8{Int64: *in.Cost, Valid: true}, pgtype.Text{String: cur, Valid: true}, nil
}

// PATCH /v1/assets/:id/stock/:movement_id {"cost", "shop", "currency"}: what
// parts added earlier cost (cost null: not known after all).
func (s *Server) setStockPrice(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	id, err := strconv.ParseInt(c.Param("movement_id"), 10, 64)
	if err != nil || id <= 0 || ac.a.Kind != "part" || ac.w == nil {
		apiError(c, http.StatusNotFound, "not_found", "Not in this part's history.")
		return
	}
	var in priceInput
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	err = s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		cost, cur, err := priceValues(ctx, c, q, ac.w.ID, ac.w.Currency, in)
		if err != nil {
			return err
		}
		n, err := q.SetStockPrice(ctx, store.SetStockPriceParams{ID: id, AssetID: ac.a.ID, Cost: cost, Currency: cur, Shop: in.Shop})
		if err != nil {
			return err
		}
		if n == 0 { // on a receipt, another part's, or parts taken out: those have no price
			on, err := q.StockMovementReceipt(ctx, store.StockMovementReceiptParams{ID: id, AssetID: ac.a.ID})
			if err != nil && !isNotFound(err) {
				return err
			}
			if on.Valid {
				apiError(c, http.StatusConflict, "on_receipt", "This price is on a receipt. Change it there.")
				return errHandled{}
			}
			apiError(c, http.StatusNotFound, "not_found", "Only parts added to the stock have a price.")
			return errHandled{}
		}
		return nil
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
