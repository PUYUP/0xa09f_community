package httpapi

// What only vehicles have: what kind of vehicle it is, its generation and
// engine code, and what its odometer showed when work was done. Repairs and
// projects marked "vehicle" have these; nothing else does (the database's
// vehicle_details and odometer_of_a_vehicle say the same).

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

const (
	maxGeneration = 60
	maxEngineCode = 40
	maxOdometer   = 9_999_999
)

var vehicleTypes = map[string]string{"car": "Car", "motorcycle": "Motorcycle", "other": "Other vehicle"}

var distanceUnits = map[string]string{"km": "km", "mi": "mi"}

// isVehicle: a car, a motorcycle or the like under repair or being built; a
// tool or part for vehicles is not one.
func isVehicle(field, kind string) bool { return field == fieldVehicle && hasStatus(kind) }

// vehicleInput is the part of an item's form that only vehicles have.
type vehicleInput struct {
	VehicleType  string `json:"vehicle_type"` // car, motorcycle, other
	Generation   string `json:"generation"`   // "E30", "Mk1", "Series II"
	EngineCode   string `json:"engine_code"`  // "M20B25"
	DistanceUnit string `json:"distance_unit"`
}

// clean tidies what a vehicle has and empties it for everything else; the
// field and the message name the first problem.
func (v *vehicleInput) clean(field, kind string) (string, string) {
	if !isVehicle(field, kind) {
		*v = vehicleInput{}
		return "", ""
	}
	var ok bool
	if v.Generation, ok = oneLine(v.Generation, maxGeneration); !ok {
		return "generation", fmt.Sprintf("The generation can be at most %d characters.", maxGeneration)
	}
	if v.EngineCode, ok = oneLine(v.EngineCode, maxEngineCode); !ok {
		return "engine_code", fmt.Sprintf("The engine code can be at most %d characters.", maxEngineCode)
	}
	if v.DistanceUnit == "" {
		v.DistanceUnit = "km"
	}
	switch {
	case v.VehicleType == "":
		return "vehicle_type", "Say what it is: a car, a motorcycle or something else."
	case vehicleTypes[v.VehicleType] == "":
		return "vehicle_type", "Choose a car, a motorcycle or something else."
	case distanceUnits[v.DistanceUnit] == "":
		return "distance_unit", "An odometer counts kilometers or miles."
	}
	return "", ""
}

// cleanVehicle checks all an item's form says that only vehicles have. What was
// its serial number when it was marked as electronics is its VIN now: a
// vehicle has no public serial number (vehicle_serial_is_private).
func (in *assetInput) cleanVehicle(field, kind string) (string, string) {
	if wrong, msg := in.vehicleInput.clean(field, kind); msg != "" {
		return wrong, msg
	}
	if !isVehicle(field, kind) {
		in.Identity = vehicleIdentity{}
		return "", ""
	}
	if in.Identity.VIN == "" {
		in.Identity.VIN = in.Serial
	}
	in.Serial = ""
	return in.Identity.clean()
}

func vehicleOf(a store.Asset) vehicleInput {
	return vehicleInput{VehicleType: a.VehicleType.String, Generation: a.Generation, EngineCode: a.EngineCode, DistanceUnit: a.DistanceUnit.String}
}

// ---- the odometer --------------------------------------------------------------------------------

// distance is what an odometer showed.
type distance struct {
	Value int32  `json:"value"`
	Unit  string `json:"unit"` // km, mi
}

func (d distance) String() string { return thousands(int64(d.Value)) + " " + d.Unit }

// odometerReading is the latest one in a vehicle's logbook.
type odometerReading struct {
	distance
	On time.Time `json:"on"`
}

// odometerInput: {"value": 82400, "unit": "km"}; value null: none; unit "":
// what the vehicle's odometer counts.
type odometerInput struct {
	Value *int32 `json:"value"`
	Unit  string `json:"unit"`
}

// odometer is how it is stored.
type odometer struct {
	value pgtype.Int4
	unit  pgtype.Text
}

func toDistance(value pgtype.Int4, unit string) *distance {
	if !value.Valid {
		return nil
	}
	return &distance{Value: value.Int32, Unit: unit}
}

// odometerOf checks what an entry says the odometer showed (nil: nothing); on
// a problem it answers.
func odometerOf(c *gin.Context, a store.Asset, in *odometerInput) (odometer, bool) {
	if in == nil || in.Value == nil {
		return odometer{}, true
	}
	msg := ""
	unit := in.Unit
	if unit == "" {
		unit = a.DistanceUnit.String
	}
	switch {
	case !isVehicle(a.Field, a.Kind):
		msg = "Only vehicles have an odometer."
	case *in.Value < 0 || *in.Value > maxOdometer:
		msg = "An odometer reading is a whole number from 0 to " + thousands(maxOdometer) + "."
	case distanceUnits[unit] == "":
		msg = "An odometer counts kilometers or miles."
	}
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "odometer", "message": msg})
		return odometer{}, false
	}
	return odometer{value: pgtype.Int4{Int32: *in.Value, Valid: true}, unit: pgtype.Text{String: unit, Valid: true}}, true
}

// withOdometer adds what the odometer showed last (detail).
func (s *Server) withOdometer(c *gin.Context, resp *assetResponse, a store.Asset) error {
	if !isVehicle(a.Field, a.Kind) {
		return nil
	}
	last, err := s.q.LatestOdometer(c.Request.Context(), a.ID)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	resp.Odometer = &odometerReading{distance: distance{Value: last.Value, Unit: last.Unit}, On: last.WorkedAt}
	return nil
}

// thousands writes 82400 as "82,400".
func thousands(n int64) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
