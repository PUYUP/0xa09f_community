package httpapi

// The numbers that say which vehicle this one is: its plate, its VIN or frame
// number, the number on its engine. With them someone can look up whose it
// is and where it lives, so only the workshop's people see them
// (canSeeOwner): not on the public page, in search, in the Feed or in an
// export for others. They live in a table of their own (00072) which nothing
// a visitor sees reads.

import (
	"context"
	"fmt"
	"strings"

	"a09f/api/internal/store"
)

type vehicleIdentity struct {
	Plate     string `json:"plate"`
	VIN       string `json:"vin"` // or the chassis or frame number
	EngineNo  string `json:"engine_no"`
	GearboxNo string `json:"gearbox_no"`
	BodyNo    string `json:"body_no"`
	Other     string `json:"other"` // key numbers, the radio's code
}

// vinLabel: what the number that identifies it is called.
func vinLabel(vehicleType string) string {
	if vehicleType == "motorcycle" {
		return "VIN or frame number"
	}
	return "VIN or chassis number"
}

func (v vehicleIdentity) empty() bool { return v == vehicleIdentity{} }

// clean tidies the numbers; the field and the message name the first problem.
func (v *vehicleIdentity) clean() (string, string) {
	for _, n := range []struct {
		field, name string
		value       *string
		max         int
	}{
		{"plate", "number plate", &v.Plate, 30},
		{"vin", "VIN or frame number", &v.VIN, 80},
		{"engine_no", "engine number", &v.EngineNo, 80},
		{"gearbox_no", "gearbox number", &v.GearboxNo, 80},
		{"body_no", "body number", &v.BodyNo, 80},
	} {
		var ok bool
		if *n.value, ok = oneLine(*n.value, n.max); !ok {
			return n.field, fmt.Sprintf("The %s can be at most %d characters.", n.name, n.max)
		}
	}
	v.Other = strings.TrimSpace(plainSpaces(strings.ReplaceAll(v.Other, "\r\n", "\n")))
	if len([]rune(v.Other)) > 500 || strings.ContainsRune(v.Other, 0) {
		return "other", "The other numbers can be at most 500 characters."
	}
	return "", ""
}

// identityOf reads a vehicle's numbers (empty: none written down, or not a
// vehicle). Ask only for someone who may see them.
func identityOf(ctx context.Context, q *store.Queries, a store.Asset) (vehicleIdentity, error) {
	if !isVehicle(a.Field, a.Kind) {
		return vehicleIdentity{}, nil
	}
	r, err := q.VehicleIdentity(ctx, a.ID)
	if isNotFound(err) {
		return vehicleIdentity{}, nil
	}
	return vehicleIdentity{Plate: r.Plate, VIN: r.Vin, EngineNo: r.EngineNo, GearboxNo: r.GearboxNo, BodyNo: r.BodyNo, Other: r.Other}, err
}

func saveIdentity(ctx context.Context, q *store.Queries, item int64, v vehicleIdentity) error {
	if v.empty() {
		return q.DropVehicleIdentity(ctx, item)
	}
	return q.SetVehicleIdentity(ctx, store.SetVehicleIdentityParams{AssetID: item, Plate: v.Plate, Vin: v.VIN, EngineNo: v.EngineNo, GearboxNo: v.GearboxNo, BodyNo: v.BodyNo, Other: v.Other})
}

// withIdentity adds the numbers to r when the caller may see them.
func (s *Server) withIdentity(ctx context.Context, ac assetCtx, r *assetResponse, a store.Asset) error {
	if !ac.canSeeOwner || !isVehicle(a.Field, a.Kind) {
		return nil
	}
	v, err := identityOf(ctx, s.q, a)
	if err != nil {
		return err
	}
	r.Identity = &v
	return nil
}
