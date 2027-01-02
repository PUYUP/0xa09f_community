package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/qty"
	"a09f/api/internal/store"
)

// The parts a job needs (a project's bill of materials, a repair's parts
// needed) and how many, against what already went into it (parts used, from
// the logbook or a part's page) and the stock. Parts are members only, so is
// this list; members who can edit the item change it. The workshop's shopping
// list adds up what its open jobs still need beyond the stock.

const maxBOMLines = 200

type bomLine struct {
	ID         int64   `json:"id"`
	PartID     int64   `json:"part_id"`
	PartName   string  `json:"part_name"`
	PartNumber string  `json:"part_number,omitempty"`
	Note       string  `json:"note"`             // where it goes ("C12, C13")
	JobID      int64   `json:"job_id,omitempty"` // the job it is for
	Unit       string  `json:"unit"`
	Needed     qty.Qty `json:"needed"`
	Used       qty.Qty `json:"used"`  // already went into the project
	Stock      qty.Qty `json:"stock"` // the part's stock now
	Missing    qty.Qty `json:"missing"`
	Estimate   *money  `json:"estimate,omitempty"` // what the missing ones cost at the part's last price
}

func (s *Server) bom(c *gin.Context, projectID int64) ([]bomLine, error) {
	rows, err := s.q.ListBOM(c.Request.Context(), projectID)
	if err != nil {
		return nil, err
	}
	out := make([]bomLine, 0, len(rows))
	for _, r := range rows {
		still := max(r.Needed-r.Used, 0)
		out = append(out, bomLine{ID: r.ID, PartID: r.PartID, PartName: r.PartName, PartNumber: r.PartNumber, Unit: r.Unit, Note: r.Note, JobID: r.JobID, Needed: r.Needed, Used: r.Used, Stock: r.Stock,
			Missing: still})
	}
	// The stock goes to the lines in order: a part for two jobs is on two.
	left := map[int64]qty.Qty{}
	for i, l := range out {
		have, seen := left[l.PartID]
		if !seen {
			have = max(l.Stock, 0)
		}
		take := min(have, l.Missing)
		out[i].Missing, left[l.PartID] = l.Missing-take, have-take
	}
	toBuy := map[int64]qty.Qty{}
	for _, l := range out {
		if l.Missing > 0 {
			toBuy[l.PartID] += l.Missing
		}
	}
	prices, err := s.estimates(c.Request.Context(), toBuy)
	if err != nil {
		return nil, err
	}
	for i, l := range out {
		if p := prices[l.PartID]; l.Missing > 0 && p != nil {
			out[i].Estimate = &money{Amount: qty.Share(p.Amount, l.Missing, toBuy[l.PartID]), Currency: p.Currency}
		}
	}
	return out, nil
}

// bomEstimate is what buying all that is missing should come to.
func bomEstimate(lines []bomLine) *costSum {
	sum := costSum{Totals: []money{}}
	for _, l := range lines {
		if l.Missing > 0 {
			sum.add(l.Estimate)
		}
	}
	return &sum
}

// hasBOM: the kinds that list the parts they need (repairs and projects).
func hasBOM(kind string) bool { return kind == "device" || kind == "project" }

// loadProject is loadAsset for the BOM: a repair or project the caller can edit.
func (s *Server) loadProject(c *gin.Context) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return ac, false
	}
	if !hasBOM(ac.a.Kind) || ac.w == nil {
		apiError(c, http.StatusBadRequest, "no_bom", "Only repairs and projects of a workshop list the parts they need.")
		return ac, false
	}
	return ac, true
}

// POST /v1/assets/:id/bom {"lines": [{"part_id", "quantity"}], "job_id"}: add
// parts (for one of its jobs), or set how many.
func (s *Server) addBOMLines(c *gin.Context) {
	ac, ok := s.loadProject(c)
	if !ok {
		return
	}
	var in struct {
		Lines []neededLine `json:"lines"` // part_id, quantity, note (where it goes)
		JobID int64        `json:"job_id"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Lines) == 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Choose the parts it needs.")
		return
	}
	plain := make([]partLine, 0, len(in.Lines))
	notes := map[int64]string{}
	for _, l := range in.Lines {
		plain = append(plain, partLine{PartID: l.PartID, Quantity: l.Quantity})
		if note := strings.TrimSpace(l.Note); note != "" {
			if utf8.RuneCountInString(note) > 200 || strings.ContainsRune(note, 0) {
				apiError(c, http.StatusBadRequest, "invalid", "Where it goes: at most 200 characters.")
				return
			}
			notes[l.PartID] = note
		}
	}
	ids, many, ok := partLines(c, plain)
	if !ok {
		return
	}
	job, ok := s.chosenJob(c, ac, in.JobID)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		n, err := q.CountBOM(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if int(n)+len(ids) > maxBOMLines {
			apiError(c, http.StatusBadRequest, "too_many", "A bill of materials can list at most 200 parts.")
			return errHandled{}
		}
		for _, id := range ids {
			if _, err := q.GetWorkshopPartForUpdate(ctx, store.GetWorkshopPartForUpdateParams{ID: id, WorkshopID: pgtype.Int8{Int64: ac.w.ID, Valid: true}}); isNotFound(err) {
				apiError(c, http.StatusBadRequest, "unknown_part", "Choose parts of this workshop.")
				return errHandled{}
			} else if err != nil {
				return err
			}
			if _, err := q.SetBOMLine(ctx, store.SetBOMLineParams{AssetID: ac.a.ID, PartID: id, Quantity: many[id], Note: notes[id], JobID: job}); err != nil {
				return err
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	lines, err := s.bom(c, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"bom": lines})
}

func bomLineID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("line_id"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Not on the bill of materials.")
		return 0, false
	}
	return id, true
}

// PATCH /v1/assets/:id/bom/:line_id {"quantity", "note", "job_id"}: how many it
// needs, where it goes, for which job (any of them).
func (s *Server) setBOMQuantity(c *gin.Context) {
	ac, ok := s.loadProject(c)
	if !ok {
		return
	}
	id, ok := bomLineID(c)
	if !ok {
		return
	}
	var in struct {
		Quantity *qty.Qty `json:"quantity"`
		Note     *string  `json:"note"`
		JobID    *int64   `json:"job_id"` // 0: none
	}
	if c.ShouldBindJSON(&in) != nil || (in.Quantity == nil && in.Note == nil && in.JobID == nil) || (in.Quantity != nil && (*in.Quantity <= 0 || *in.Quantity > maxNeeded)) {
		apiError(c, http.StatusBadRequest, "invalid", "Enter how many it needs, above 0.")
		return
	}
	var note string
	if in.Note != nil {
		note = strings.TrimSpace(*in.Note)
		if utf8.RuneCountInString(note) > 200 || strings.ContainsRune(note, 0) {
			apiError(c, http.StatusBadRequest, "invalid", "Where it goes: at most 200 characters.")
			return
		}
	}
	var job pgtype.Int8
	if in.JobID != nil {
		if job, ok = s.chosenJob(c, ac, *in.JobID); !ok {
			return
		}
	}
	ctx := c.Request.Context()
	var n int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		var err error
		if in.Quantity != nil {
			if n, err = q.SetBOMQuantity(ctx, store.SetBOMQuantityParams{ID: id, AssetID: ac.a.ID, Quantity: *in.Quantity}); err != nil {
				return err
			}
		}
		if in.Note != nil {
			if n, err = q.SetBOMNote(ctx, store.SetBOMNoteParams{ID: id, AssetID: ac.a.ID, Note: note}); err != nil {
				return err
			}
		}
		if in.JobID != nil {
			n, err = q.SetBOMJob(ctx, store.SetBOMJobParams{ID: id, AssetID: ac.a.ID, JobID: job})
		}
		return err
	})
	if isUniqueViolation(err) {
		apiError(c, http.StatusConflict, "already_listed", "That job lists this part already. Change how many it needs there.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "Not on the list of parts.")
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/assets/:id/bom/:line_id
func (s *Server) deleteBOMLine(c *gin.Context) {
	ac, ok := s.loadProject(c)
	if !ok {
		return
	}
	id, ok := bomLineID(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteBOMLine(c.Request.Context(), store.DeleteBOMLineParams{ID: id, AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "Not on the bill of materials.")
		return
	}
	c.Status(http.StatusNoContent)
}

type shoppingItem struct {
	PartID      int64         `json:"part_id"`
	PartName    string        `json:"part_name"`
	PartNumber  string        `json:"part_number,omitempty"`
	Spec        string        `json:"spec,omitempty"`
	Equivalents string        `json:"equivalents,omitempty"`
	Unit        string        `json:"unit"`
	Stock       qty.Qty       `json:"stock"`
	MinStock    *qty.Qty      `json:"min_stock,omitempty"` // how many it keeps on the shelf
	Needed      qty.Qty       `json:"needed"`              // what the open jobs still need
	ToBuy       qty.Qty       `json:"to_buy"`
	For         []shoppingFor `json:"for"`                // the jobs that still need it
	Estimate    *money        `json:"estimate,omitempty"` // what those to buy cost at the part's last price
}

type shoppingFor struct {
	ID          int64   `json:"id"`
	Kind        string  `json:"kind"` // device or project
	VehicleType string  `json:"vehicle_type,omitempty"`
	Name        string  `json:"name"`
	Short       qty.Qty `json:"short"` // how many it still needs
}

// GET /v1/workshops/:slug/shopping: the parts the open repairs and projects still need
// beyond the stock, and those below their minimum (members only, like parts).
func (s *Server) shoppingList(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	if !wc.role.Valid() {
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people see its parts.")
		return
	}
	rows, err := s.q.ShoppingList(c.Request.Context(), pgtype.Int8{Int64: wc.w.ID, Valid: true})
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]shoppingItem, 0, len(rows))
	for _, r := range rows {
		it := shoppingItem{PartID: r.PartID, PartName: r.PartName, PartNumber: r.PartNumber, Spec: r.Spec, Equivalents: r.Equivalents, Unit: r.Unit,
			Stock: r.Stock, Needed: r.Needed, ToBuy: r.ToBuy}
		if r.MinStock > 0 {
			it.MinStock = &r.MinStock
		}
		if err := json.Unmarshal([]byte(r.ForItems), &it.For); err != nil {
			internalError(c, err)
			return
		}
		out = append(out, it)
	}
	toBuy := map[int64]qty.Qty{}
	for _, it := range out {
		toBuy[it.PartID] = it.ToBuy
	}
	prices, err := s.estimates(c.Request.Context(), toBuy)
	if err != nil {
		internalError(c, err)
		return
	}
	total := costSum{Totals: []money{}}
	for i := range out {
		out[i].Estimate = prices[out[i].PartID]
		total.add(out[i].Estimate)
	}
	c.JSON(http.StatusOK, gin.H{"items": out, "estimate": total})
}
