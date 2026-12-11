package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// A project's bill of materials: the parts it needs and how many, against
// what already went into it (parts used, from the logbook or a part's page)
// and the stock. Parts are members only, so is the BOM; members who can edit
// the project change it. The workshop's shopping list adds up what its open
// projects still need beyond the stock.

const maxBOMLines = 200

type bomLine struct {
	ID       int64  `json:"id"`
	PartID   int64  `json:"part_id"`
	PartName string `json:"part_name"`
	Needed   int32  `json:"needed"`
	Used     int32  `json:"used"`  // already went into the project
	Stock    int32  `json:"stock"` // the part's stock now
	Missing  int32  `json:"missing"`
}

func (s *Server) bom(c *gin.Context, projectID int64) ([]bomLine, error) {
	rows, err := s.q.ListBOM(c.Request.Context(), projectID)
	if err != nil {
		return nil, err
	}
	out := make([]bomLine, 0, len(rows))
	for _, r := range rows {
		still := max(r.Needed-r.Used, 0)
		out = append(out, bomLine{ID: r.ID, PartID: r.PartID, PartName: r.PartName, Needed: r.Needed, Used: r.Used, Stock: r.Stock,
			Missing: max(still-max(r.Stock, 0), 0)})
	}
	return out, nil
}

// loadProject is loadAsset for the BOM: a project the caller can edit.
func (s *Server) loadProject(c *gin.Context) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return ac, false
	}
	if ac.a.Kind != "project" || ac.w == nil {
		apiError(c, http.StatusBadRequest, "not_a_project", "Only projects of a workshop have a bill of materials.")
		return ac, false
	}
	return ac, true
}

// POST /v1/assets/:id/bom {"lines": [{"part_id", "quantity"}]}: add parts, or set how many.
func (s *Server) addBOMLines(c *gin.Context) {
	ac, ok := s.loadProject(c)
	if !ok {
		return
	}
	var in struct {
		Lines []partLine `json:"lines"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.Lines) == 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Choose the parts the project needs.")
		return
	}
	ids, qty, ok := partLines(c, in.Lines)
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
			if _, err := q.SetBOMLine(ctx, store.SetBOMLineParams{AssetID: ac.a.ID, PartID: id, Quantity: qty[id]}); err != nil {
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

// PATCH /v1/assets/:id/bom/:line_id {"quantity"}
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
		Quantity int32 `json:"quantity"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Quantity < 1 || in.Quantity > 100000 {
		apiError(c, http.StatusBadRequest, "invalid", "Enter how many the project needs, from 1.")
		return
	}
	n, err := s.q.SetBOMQuantity(c.Request.Context(), store.SetBOMQuantityParams{ID: id, AssetID: ac.a.ID, Quantity: in.Quantity})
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
	PartID   int64  `json:"part_id"`
	PartName string `json:"part_name"`
	Stock    int32  `json:"stock"`
	Needed   int32  `json:"needed"` // what the open projects still need
	ToBuy    int32  `json:"to_buy"`
	Projects string `json:"projects"`
}

// GET /v1/workshops/:slug/shopping: the parts the open projects still need
// beyond the stock (members only, like parts).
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
		out = append(out, shoppingItem{PartID: r.PartID, PartName: r.PartName, Stock: r.Stock, Needed: r.Needed, ToBuy: r.ToBuy, Projects: string(r.Projects)})
	}
	c.JSON(http.StatusOK, gin.H{"items": out})
}
