package httpapi

import (
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

func TestSameFault(t *testing.T) {
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"Dried out filter capacitors", "The filter capacitor was dried out", true},
		{"Capacitors dried out", "Dried-out electrolytic capacitors in the power supply", true},
		{"Faulty power switch", "Faulty power supply", false}, // faulty says nothing
		{"Open resistor R12", "Open resistor R45", false},     // two places
		{"Open resistor R12", "R12 was an open resistor", true},
		{"Cracked solder joint at the tuner", "Cracked solder joints", true},
		{"Fuse", "fuse", true},
		{"Fuse", "Blown mains fuse", false},
		{"C31", "C31 shorted", false},
		{"C31", "c31", true},
		{"", "", false},
		{"Bad", "Broken", false}, // nothing said at all
		{"Kondensator kering", "Kondensator sudah kering", true},
	} {
		if got := sameFault(c.a, c.b); got != c.same || sameFault(c.b, c.a) != got {
			t.Errorf("sameFault(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestModelFaults(t *testing.T) {
	got := modelFaults([]store.ModelFaultsRow{
		{ID: 1, Cause: "Leaky coupling capacitor", Fix: "Replaced it", Outcome: "fixed"},
		{ID: 2, Cause: "Filter capacitors dried out", Symptom: "Hum", Outcome: "fixed"},
		{ID: 3, Cause: "Dried out filter capacitor", Outcome: "partly_fixed"},
		{ID: 4, OutcomeReason: "No spare filter capacitors dried out", Outcome: "not_repairable"}, // a reason is no cause
	})
	if len(got) != 3 || got[0].What != "Filter capacitors dried out" || got[0].Repairs != 2 || got[0].Cases[1].Item.ID != 3 ||
		got[1].Cases[0].Fix != "Replaced it" || got[2].Cases[0].Reason == "" {
		t.Errorf("faults: %+v", got)
	}
}

func TestModelParts(t *testing.T) {
	got, from := modelParts([]store.ModelPartsRow{
		{AssetID: 1, Name: "47 uF 450 V", Place: "C12, C13", Removed: "50 uF Frako"},
		{AssetID: 1, Name: "Selenium rectifier"},
		{AssetID: 2, Name: "47uF / 450V", Place: "c12", Removed: "50uF Frako"},
		{AssetID: 2, Name: "47uF / 450V", Place: "C14"},
		{AssetID: 3, Removed: "Cord"},
		{AssetID: 3, Name: "Motor belt", PartNumber: "B-77"},
		{AssetID: 2, Name: "Belt", PartNumber: "b77"},
	})
	want := modelPart{Name: "47 uF 450 V", Repairs: 2, Places: []string{"C12", "C13", "C14"}, Removed: []string{"50 uF Frako"}}
	if from != 3 || len(got) != 4 || !reflect.DeepEqual(got[0], want) || got[1].PartNumber != "B-77" || got[1].Repairs != 2 || got[3].Name != "" {
		t.Errorf("parts from %d: %+v", from, got)
	}
}

func TestModelReadings(t *testing.T) {
	n := func(f float64) pgtype.Float8 { return pgtype.Float8{Float64: f, Valid: true} }
	got := modelReadings([]store.ModelReadingsRow{
		{AssetID: 1, Sheet: "Voltages", Place: "V1", Label: "Anode", Unit: "V", Min: n(200), Max: n(240), BeforeValue: n(150), AfterValue: n(221)},
		{AssetID: 1, Sheet: "Voltages", Place: "V1", Label: "Cathode", Unit: "V", BeforeValue: n(2), Outcome: "fixed"},
		{AssetID: 2, Sheet: "Tube voltages", Place: "v1", Label: "anode", Unit: "V", Min: n(200), Max: n(240), BeforeValue: n(215)},
		{AssetID: 2, Sheet: "Tube voltages", Place: "V1", Label: "Cathode", Unit: "V", BeforeValue: n(9)}, // no limits, not fixed: who knows
		{AssetID: 3, Sheet: "Tube voltages", Place: "V1", Label: "Anode", Unit: "V", Min: n(190), BeforeValue: n(120)},
		{AssetID: 1, Sheet: "Older", Place: "V1", Label: "Anode", Unit: "V", AfterValue: n(999)}, // an older sheet of the same one
		{AssetID: 3, Sheet: "Supply", Label: "Output", Unit: "V", BeforeValue: n(5)},             // nothing to go by
		{AssetID: 3, Sheet: "Other supply", Label: "Output", Unit: "V", Max: n(12)},
	})
	if len(got) != 2 || got[0].Name != "Voltages" || len(got[0].Rows) != 2 || got[1].Name != "Other supply" {
		t.Fatalf("sheets: %+v", got)
	}
	a, k := got[0].Rows[0], got[0].Rows[1]
	if *a.Min != 200 || *a.Max != 240 || !reflect.DeepEqual(a.Healthy, &measured{Low: 215, Middle: 218, High: 221, Repairs: 2}) || !reflect.DeepEqual(a.Before, &measured{150, 150, 150, 1}) {
		t.Errorf("anode: %+v %+v %+v", a, a.Healthy, a.Before)
	}
	if k.Healthy.Repairs != 1 || k.Healthy.Middle != 2 || k.Before != nil {
		t.Errorf("cathode: %+v", k)
	}
}
