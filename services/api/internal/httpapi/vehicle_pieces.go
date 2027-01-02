package httpapi

// Parts of a vehicle with a page of their own: its radio on the electronics
// bench, its engine as a project. The one link between the two fields of work:
// each item keeps its own mark, logbook and people; the vehicle's page lists
// its pieces and a piece's page names its vehicle, to who may see the other.

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"a09f/api/internal/store"
)

// pieceOf is the vehicle an item is a part of.
type pieceOf struct {
	ID          int64         `json:"id"`
	Kind        string        `json:"kind"`
	Name        string        `json:"name"`
	VehicleType string        `json:"vehicle_type"`
	Workshop    assetWorkshop `json:"workshop"`
}

// piece is a part of a vehicle with its own page.
type piece struct {
	ID            int64         `json:"id"`
	Kind          string        `json:"kind"`
	Field         string        `json:"field"`
	Name          string        `json:"name"`
	Brand         string        `json:"brand"`
	Model         string        `json:"model"`
	VehicleType   string        `json:"vehicle_type,omitempty"`
	Status        string        `json:"status"`
	Outcome       string        `json:"outcome,omitempty"`
	CoverThumbURL *string       `json:"cover_thumb_url"`
	Entries       int32         `json:"entries"`
	Workshop      assetWorkshop `json:"workshop"`
}

// withPieces adds the vehicle an item is of, or a vehicle's pieces (there,
// though empty): those the caller may see.
func (s *Server) withPieces(ctx context.Context, ac assetCtx, r *assetResponse) error {
	if !hasStatus(ac.a.Kind) {
		return nil
	}
	v, err := s.q.VehicleOfPiece(ctx, store.VehicleOfPieceParams{AssetID: ac.a.ID, Viewer: ac.user.UserID})
	if err == nil {
		r.PartOf = &pieceOf{ID: v.ID, Kind: v.Kind, Name: v.Name, VehicleType: v.VehicleType, Workshop: assetWorkshop{Slug: v.Slug, Name: v.WorkshopName}}
	} else if !isNotFound(err) {
		return err
	}
	if !isVehicle(ac.a.Field, ac.a.Kind) {
		return nil
	}
	rows, err := s.q.ListPieces(ctx, store.ListPiecesParams{VehicleID: ac.a.ID, Viewer: ac.user.UserID})
	if err != nil {
		return err
	}
	r.Pieces = make([]piece, 0, len(rows))
	for _, p := range rows {
		one := piece{ID: p.ID, Kind: p.Kind, Field: p.Field, Name: p.Name, Brand: p.Brand, Model: p.Model, VehicleType: p.VehicleType, Status: p.Status, Outcome: p.Outcome, Entries: p.Entries,
			Workshop: assetWorkshop{Slug: p.Slug, Name: p.WorkshopName}}
		if p.CoverThumbKey != "" {
			u := s.store.URL(p.CoverThumbKey)
			one.CoverThumbURL = &u
		}
		r.Pieces = append(r.Pieces, one)
	}
	return nil
}

// listWithVehicles names the vehicle of each item in a list that is part of one.
func (s *Server) listWithVehicles(ctx context.Context, viewer int64, list []assetResponse) error {
	ids := []int64{}
	for _, a := range list {
		if hasStatus(a.Kind) {
			ids = append(ids, a.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.q.VehiclesOfPieces(ctx, store.VehiclesOfPiecesParams{Ids: ids, Viewer: viewer})
	for _, v := range rows {
		for i := range list {
			if list[i].ID == v.AssetID {
				list[i].PartOf = &pieceOf{ID: v.ID, Kind: v.Kind, Name: v.Name, VehicleType: v.VehicleType, Workshop: assetWorkshop{Slug: v.Slug}}
			}
		}
	}
	return err
}

// setVehicle makes item a part of a vehicle of the same workshop (0: of none
// any more), in q's transaction. The message says what is wrong with it.
func setVehicle(ctx context.Context, q *store.Queries, item store.Asset, vehicle, by int64) (string, error) {
	if vehicle == 0 {
		_, err := q.TakePieceOut(ctx, store.TakePieceOutParams{AssetID: item.ID})
		return "", err
	}
	if vehicle == item.ID {
		return "An item is not a part of itself.", nil
	}
	if err := q.LockItems(ctx, []int64{item.ID, vehicle}); err != nil {
		return "", err
	}
	is, err := q.PieceState(ctx, store.PieceStateParams{VehicleID: vehicle, AssetID: item.ID})
	if err != nil || is.Now == vehicle { // as it was, also when that one is in another workshop by now
		return "", err
	}
	v, err := q.GetAsset(ctx, vehicle)
	if err != nil && !isNotFound(err) {
		return "", err
	}
	if err != nil || !isVehicle(v.Field, v.Kind) || !v.WorkshopID.Valid || v.WorkshopID != item.WorkshopID {
		return "Choose a vehicle of this workshop.", nil
	}
	switch {
	case is.VehicleIsPiece:
		return v.Name + " is itself a part of a vehicle. Choose that vehicle.", nil
	case is.HasPieces:
		return item.Name + " has parts with a page of their own, so it cannot be a part itself.", nil
	}
	return "", q.SetVehicleOfPiece(ctx, store.SetVehicleOfPieceParams{AssetID: item.ID, VehicleID: vehicle, CreatedBy: pgInt8(by)})
}

// saveVehicleOf is setVehicle for a form: a refusal is answered (errHandled).
func saveVehicleOf(ctx context.Context, c *gin.Context, q *store.Queries, item store.Asset, vehicle *int64, by int64) error {
	if vehicle == nil || !hasStatus(item.Kind) {
		return nil
	}
	msg, err := setVehicle(ctx, q, item, *vehicle, by)
	if err == nil && msg != "" {
		badField(c, "vehicle_id", msg)
		return errHandled{}
	}
	return err
}

// piecesInWords: "Becker Mexico (Done, repaired), M20 engine (In repair)".
func piecesInWords(list []piece) string {
	out := make([]string, 0, len(list))
	for _, p := range list {
		out = append(out, p.Name+" ("+said(", ", statusLabels[p.Status], strings.ToLower(outcomeLabels[p.Outcome]))+")")
	}
	return strings.Join(out, ", ")
}

// PUT /v1/assets/:id/part-of {vehicle_id}: the vehicle it is a part of (0: none).
func (s *Server) setPartOf(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	var in struct {
		VehicleID int64 `json:"vehicle_id"`
	}
	if c.ShouldBindJSON(&in) != nil || in.VehicleID < 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Choose a vehicle.")
		return
	}
	if !hasStatus(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "invalid", "Only a repair or project is linked to a vehicle.")
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		return saveVehicleOf(ctx, c, q, ac.a, &in.VehicleID, ac.user.UserID)
	})
	if !answered(c, err) {
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /v1/assets/:id/pieces/:piece_id: from the vehicle's side. Also for a
// piece that is in another workshop by now.
func (s *Server) removePiece(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	id := idParam(c, "piece_id")
	n, err := s.q.TakePieceOut(c.Request.Context(), store.TakePieceOutParams{AssetID: id, VehicleID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "That is not a part of this vehicle.")
		return
	}
	c.Status(http.StatusNoContent)
}
