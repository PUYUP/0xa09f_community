package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/qty"
	"a09f/api/internal/store"
)

// What a logbook entry took out and fitted, a line per place ("C12, C13",
// "front left"). A line takes a part from the workshop's stock, or names one
// that never was in it, or only says what came out.
//
// The lines are the record people read: visitors too, when the workshop shows
// its parts (workshops.show_parts). The stock is the workshop's own: it moves
// through stock_movements, one movement per part and entry, and visitors never
// see it, nor prices or shops.

const (
	maxPartLines   = 50
	maxFittedParts = 300 // on an item's page
	maxStock       = qty.Qty(maxStockQuantity * 1000)
	maxPerUse      = qty.Qty(maxPartsPerUse * 1000)
	maxNeeded      = qty.Qty(100_000 * 1000)
)

// logPart is a line as people see it.
type logPart struct {
	ID         int64   `json:"id,omitempty"`
	PartName   string  `json:"part_name"` // "": nothing was fitted
	PartNumber string  `json:"part_number,omitempty"`
	Quantity   qty.Qty `json:"quantity"`
	Unit       string  `json:"unit"`
	Place      string  `json:"place,omitempty"`
	Removed    string  `json:"removed,omitempty"`
	Origin     string  `json:"origin,omitempty"`
	// Members only: the part in stock (0: not from it), and its stock now.
	PartID int64    `json:"part_id,omitempty"`
	Stock  *qty.Qty `json:"stock,omitempty"`
}

// fittedPart is a line on the item's own list, with the entry it is in.
type fittedPart struct {
	logPart
	EntryID  int64     `json:"entry_id"`
	WorkedAt time.Time `json:"worked_at"`
}

// usedLine is a line as sent.
type usedLine struct {
	PartID   int64   `json:"part_id"`
	Name     string  `json:"name"` // when it is not from the stock
	Quantity qty.Qty `json:"quantity"`
	Unit     string  `json:"unit"` // of one not from the stock; "" pcs
	Place    string  `json:"place"`
	Removed  string  `json:"removed"`
	Origin   string  `json:"origin"` // "": as the part says
}

// usedLines checks an entry's lines; on a problem it answers.
func usedLines(c *gin.Context, lines []usedLine) ([]usedLine, bool) {
	bad := func(msg string) ([]usedLine, bool) {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return nil, false
	}
	if len(lines) > maxPartLines {
		return bad(fmt.Sprintf("An entry can list at most %d parts.", maxPartLines))
	}
	out := make([]usedLine, 0, len(lines))
	for _, l := range lines {
		for _, s := range []*string{&l.Name, &l.Place, &l.Removed} {
			if *s = strings.Join(strings.Fields(*s), " "); strings.ContainsRune(*s, 0) {
				return bad("The text contains characters that cannot be stored.")
			}
		}
		if l.PartID == 0 && l.Quantity == 0 {
			l.Quantity = qty.Of(1)
		}
		if l.Unit == "" {
			l.Unit = "pcs"
		}
		switch {
		case l.PartID < 0 || l.Quantity <= 0 || l.Quantity > maxPerUse:
			return bad("Each part needs a quantity above 0, at most 10000.")
		case l.PartID == 0 && l.Name == "" && l.Removed == "":
			return bad("Name the part that went in, or what came out.")
		case utf8.RuneCountInString(l.Name) > 120:
			return bad("A part's name can be at most 120 characters.")
		case utf8.RuneCountInString(l.Place) > 200 || utf8.RuneCountInString(l.Removed) > 200:
			return bad("Where it goes and what came out can be at most 200 characters each.")
		case !qty.ValidUnit(l.Unit):
			return bad("Choose a unit.")
		case l.Origin != "" && qty.Origins[l.Origin] == "":
			return bad("Choose where the part comes from.")
		}
		out = append(out, l)
	}
	return out, true
}

// fromStock: the lines take parts from the workshop's stock.
func fromStock(lines []usedLine) bool {
	return slices.ContainsFunc(lines, func(l usedLine) bool { return l.PartID != 0 })
}

// saveEntryParts makes an entry's parts what was sent. Each part's stock
// follows the difference, in one movement per part and entry (changed in
// place, so a part's history stays one line), dated when the work was done;
// parts taken off go back to the stock.
func (s *Server) saveEntryParts(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, entryID int64, reason string, worked time.Time, lines []usedLine) ([]logPart, error) {
	current, err := q.ListLogEntryMovements(ctx, pgInt8(entryID))
	if err != nil {
		return nil, err
	}
	had := map[int64][]store.ListLogEntryMovementsRow{}
	want := map[int64]qty.Qty{}
	var ids []int64
	for _, m := range current {
		had[m.AssetID] = append(had[m.AssetID], m)
		ids = append(ids, m.AssetID)
	}
	for _, l := range lines {
		if l.PartID != 0 {
			want[l.PartID] += l.Quantity
			ids = append(ids, l.PartID)
		}
	}
	// Always in the same order, so two entries at once never wait for each other.
	slices.Sort(ids)
	ids = slices.Compact(ids)
	parts := map[int64]store.Asset{}
	stock := map[int64]qty.Qty{}
	var workshopID pgtype.Int8
	if ac.w != nil {
		workshopID = pgInt8(ac.w.ID)
	}
	me := pgInt8(ac.user.UserID)
	for _, id := range ids {
		part, err := q.GetWorkshopPartForUpdate(ctx, store.GetWorkshopPartForUpdateParams{ID: id, WorkshopID: workshopID})
		if isNotFound(err) {
			apiError(c, http.StatusBadRequest, "unknown_part", "Choose parts of this workshop.")
			return nil, errHandled{}
		}
		if err != nil {
			return nil, err
		}
		parts[id], stock[id] = part, stockOf(part)
		var old qty.Qty
		for _, m := range had[id] {
			old += m.Quantity
		}
		n := want[id]
		if n == old {
			continue
		}
		if left := stock[id] - (n - old); left < -maxStock || left > maxStock || n > maxPerUse {
			apiError(c, http.StatusBadRequest, "invalid", "That is more than the stock can record.")
			return nil, errHandled{}
		}
		switch {
		case len(had[id]) == 0: // newly added
			if _, err := q.AddStockMovement(ctx, store.AddStockMovementParams{
				AssetID: id, Delta: -n, Reason: reason, DeviceID: pgInt8(ac.a.ID), LogEntryID: pgInt8(entryID), CreatedBy: me,
				CreatedAt: pgtype.Timestamptz{Time: worked, Valid: true},
			}); err != nil {
				return nil, err
			}
		case n > 0: // a different number: the first line says it, any others go
			if err := q.SetStockMovementDelta(ctx, store.SetStockMovementDeltaParams{ID: had[id][0].ID, Delta: -n}); err != nil {
				return nil, err
			}
			had[id] = had[id][1:]
			fallthrough
		default: // taken off the entry
			for _, m := range had[id] {
				if err := q.DeleteStockMovement(ctx, m.ID); err != nil {
					return nil, err
				}
			}
		}
		if stock[id], err = q.ApplyStockDelta(ctx, store.ApplyStockDeltaParams{ID: id, Delta: old - n}); err != nil {
			return nil, err
		}
	}
	if err := q.ClearLogEntryParts(ctx, entryID); err != nil {
		return nil, err
	}
	var out []logPart
	for _, l := range lines {
		row := store.AddLogEntryPartParams{EntryID: entryID, AssetID: ac.a.ID, Name: l.Name, Quantity: l.Quantity, Unit: l.Unit, Place: l.Place, Removed: l.Removed,
			Origin: pgtype.Text{String: l.Origin, Valid: l.Origin != ""}}
		shown := logPart{PartName: l.Name, Quantity: l.Quantity, Unit: l.Unit, Place: l.Place, Removed: l.Removed}
		if l.PartID != 0 {
			p, left := parts[l.PartID], stock[l.PartID]
			row.PartID, row.Name, row.PartNumber, row.Unit = pgInt8(p.ID), p.Name, p.PartNumber, p.Unit
			if !row.Origin.Valid {
				row.Origin = p.Origin
			}
			shown.PartID, shown.PartName, shown.PartNumber, shown.Unit, shown.Stock = p.ID, p.Name, p.PartNumber, p.Unit, &left
		}
		shown.Origin = row.Origin.String
		if shown.ID, err = q.AddLogEntryPart(ctx, row); err != nil {
			return nil, err
		}
		out = append(out, shown)
	}
	return out, nil
}

// stockOf is how much of a part there is.
func stockOf(a store.Asset) qty.Qty {
	if a.Quantity == nil {
		return 0
	}
	return *a.Quantity
}

// fittedParts is all that was taken out of and fitted to an item, the latest
// work first; members also see which parts of the stock they were.
func (s *Server) fittedParts(ctx context.Context, assetID int64, members bool) ([]fittedPart, error) {
	rows, err := s.q.ListFittedParts(ctx, store.ListFittedPartsParams{AssetID: assetID, MaxRows: maxFittedParts})
	if err != nil {
		return nil, err
	}
	out := make([]fittedPart, 0, len(rows))
	for _, r := range rows {
		p := fittedPart{EntryID: r.EntryID, WorkedAt: r.WorkedAt, logPart: logPart{ID: r.ID, PartName: r.Name, PartNumber: r.PartNumber,
			Quantity: r.Quantity, Unit: r.Unit, Place: r.Place, Removed: r.Removed, Origin: r.Origin}}
		if members {
			p.PartID = r.PartID
		}
		out = append(out, p)
	}
	return out, nil
}
