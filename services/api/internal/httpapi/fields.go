package httpapi

// The two fields of work: electronics and vehicles (classic cars and
// motorcycles). Every item is marked with one of them (migration 00060):
//
//   - a repair or project is electronics or a vehicle, never both;
//   - a tool or part is one of them, or "both" (a multimeter, an M6 bolt);
//   - what hangs on an item (entries, help, parts needed, ...) has the item's
//     mark, and parts and tools of one field are not used on the other's
//     items. The database sees to both; fieldRefused turns its refusal into
//     words;
//   - a workshop says which fields it works in. One that does electronics
//     only is shown nothing about vehicles, and the other way around.
//
// What belongs to one field only lives in files named after it: vehicle_*.go.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

const (
	fieldElectronics = "electronics"
	fieldVehicle     = "vehicle"
	fieldBoth        = "both"
)

var fieldNames = map[string]string{fieldElectronics: "Electronics", fieldVehicle: "Vehicle", fieldBoth: "Both"}

// workFields in the order they are always written (workshops_fields_check).
var workFields = []string{fieldElectronics, fieldVehicle}

// fieldFilter reads ?field= (electronics or vehicle; absent: both fields).
// False: it answered with an error.
func fieldFilter(c *gin.Context) (string, bool) {
	f := c.Query("field")
	if f != "" && !slices.Contains(workFields, f) {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown field of work.")
		return "", false
	}
	return f, true
}

// cleanFields puts a workshop's fields in order, each once. The message says
// what is wrong with them.
func cleanFields(in []string) ([]string, string) {
	out := []string{}
	for _, f := range workFields {
		if slices.Contains(in, f) {
			out = append(out, f)
		}
	}
	for _, f := range in {
		if !slices.Contains(workFields, f) {
			return nil, "A workshop works on electronics, vehicles or both."
		}
	}
	if len(out) == 0 {
		return nil, "Choose at least one: electronics or vehicles."
	}
	return out, ""
}

// fieldOf is the mark an item of this kind gets in a workshop: what was
// asked, or the workshop's only field. The message says why it cannot be.
func fieldOf(asked, kind string, workshopFields []string) (string, string) {
	if asked == "" {
		if len(workshopFields) != 1 {
			return "", "Say what it is for: electronics or vehicles."
		}
		return workshopFields[0], ""
	}
	switch {
	case asked == fieldBoth:
		if hasStatus(kind) {
			return "", "A repair or project is either electronics or a vehicle, not both."
		}
		if len(workshopFields) < 2 {
			return workshopFields[0], ""
		}
		return fieldBoth, ""
	case !slices.Contains(workFields, asked):
		return "", "Choose electronics or vehicle."
	case !slices.Contains(workshopFields, asked):
		if asked == fieldVehicle {
			return "", "This workshop does not work on vehicles. An admin can turn that on in its settings."
		}
		return "", "This workshop does not work on electronics. An admin can turn that on in its settings."
	}
	return asked, ""
}

// workshopFieldsOf: the fields of an item's workshop (every field when the
// workshop is gone: its maker may still change the item).
func (s *Server) workshopFieldsOf(ctx context.Context, id pgtype.Int8) ([]string, error) {
	if !id.Valid {
		return workFields, nil
	}
	w, err := s.q.GetWorkshopByID(ctx, id.Int64)
	return w.Fields, err
}

// onlyField is the one field a workshop works in ("": both).
func onlyField(fields []string) string {
	if len(fields) == 1 {
		return fields[0]
	}
	return ""
}

// droppedField: what the workshop still has of a field it stops working in, in
// words ("3 items and 1 service marked Vehicle"; "" when there is nothing).
func droppedField(ctx context.Context, q *store.Queries, workshopID int64, before, after []string) (string, error) {
	for _, f := range before {
		if slices.Contains(after, f) {
			continue
		}
		n, err := q.CountWorkshopItemsIn(ctx, store.CountWorkshopItemsInParams{WorkshopID: pgInt8(workshopID), Field: f})
		if err != nil {
			return "", err
		}
		left := []string{}
		if n.Items > 0 {
			left = append(left, plural(n.Items, "items"))
		}
		if n.Services > 0 {
			left = append(left, plural(n.Services, "services"))
		}
		if len(left) > 0 {
			return strings.Join(left, " and ") + " marked " + fieldNames[f], nil
		}
	}
	return "", nil
}

// fieldRefused: the database kept the two fields apart; says so in words
// ("" for any other error).
func fieldRefused(err error) string {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		return ""
	}
	switch pgErr.ConstraintName {
	case "fields_go_together":
		return "Electronics and vehicles are kept apart: a part or tool is used on items of its own field. Mark it \"Both\" if it is for either."
	case "service_fits":
		return "Electronics and vehicles are kept apart: a repair is done under a service of its own field. Mark the service \"Both\" if it is for either."
	case "service_of_a_vehicle":
		return "Bodywork, paint, engine, electrical, upholstery and machining are services for vehicles."
	case "breadboard_is_electronics":
		return "Breadboard is a status for electronics only."
	case "odometer_of_a_vehicle":
		return "Its logbook has odometer readings, so it stays marked Vehicle. Take the readings out of its entries first."
	case "removed_parts_of_a_vehicle", "sent_out_of_a_vehicle", "originality_of_a_vehicle":
		return "It has bags of parts, parts sent out or a list of how original it is, so it stays marked Vehicle. Remove those first."
	case "pieces_of_a_vehicle":
		return "Repairs or projects are marked as parts of it, so it stays marked Vehicle. Take them out of it first."
	case "piece_is_worked_on", "piece_has_no_pieces", "piece_not_of_itself":
		return "These two cannot be linked: a part with its own page belongs to one vehicle, and has none of its own."
	case "identity_of_a_vehicle":
		return "It has a number plate, a VIN or another number of a vehicle, so it stays marked Vehicle. Empty them first."
	case "vehicle_details":
		return "Say what it is: a car, a motorcycle or something else."
	case "outcome_when_done":
		return "The status changed meanwhile: an outcome is for a repair that is done."
	}
	return ""
}
