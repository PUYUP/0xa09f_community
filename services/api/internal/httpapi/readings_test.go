package httpapi

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"a09f/api/internal/store"
)

func TestPlainNumber(t *testing.T) {
	for text, want := range map[string]float64{"12": 12, "12.4": 12.4, "12,4": 12.4, "-3": -3, "+0.5": 0.5, "000123456789": 123456789} {
		if n, ok := plainNumber(text); !ok || n != want {
			t.Errorf("%q: %v %v, want %v", text, n, ok, want)
		}
	}
	for _, text := range []string{"", "OL", "12 V", "1.2.3", "1,234.5", ".5", "5.", "--3", "+-3", "-", "1e5", "1234567890123", "0.1234567890", "٣"} {
		if n, ok := plainNumber(text); ok {
			t.Errorf("%q was read as %v", text, n)
		}
	}
}

func TestReadingsAreHeldAgainstTheirLimits(t *testing.T) {
	lo, hi := 10.0, 12.0
	for _, c := range []struct {
		value  string
		lo, hi *float64
		want   string
	}{{"9.9", &lo, &hi, "low"}, {"10", &lo, &hi, "ok"}, {"12,1", &lo, &hi, "high"}, {"9", nil, &hi, "ok"}, {"13", &lo, nil, "ok"}, {"5", nil, nil, ""}, {"OL", &lo, &hi, ""}, {"", &lo, &hi, ""}} {
		if got := stateOf(c.value, c.lo, c.hi); got != c.want {
			t.Errorf("%q: %q, want %q", c.value, got, c.want)
		}
	}
	rows := []readingRow{{Min: &lo, Before: "5", After: "11"}, {Min: &lo, Before: "5"}, {Min: &lo, After: "4"}, {Min: &lo, Before: "4", After: "OL"}}
	for i := range rows {
		rows[i].judge()
	}
	if n := outOf(rows); n != 2 {
		t.Errorf("%d out of limits, want 2: the value after the work counts when there is one", n)
	}
}

func TestSheetInput(t *testing.T) {
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	one, two, nan := 1.0, 2.0, math.NaN()
	for _, c := range []struct {
		name string
		in   sheetInput
		ok   bool
	}{
		{"plain", sheetInput{Name: " Rails ", Rows: []readingRow{{Label: " +5 V ", Min: &one, Max: &two}}}, true},
		{"no name", sheetInput{Rows: []readingRow{{Label: "x"}}}, false},
		{"no lines", sheetInput{Name: "x"}, false},
		{"a line without a name", sheetInput{Name: "x", Rows: []readingRow{{Before: "5"}}}, false},
		{"limits the wrong way round", sheetInput{Name: "x", Rows: []readingRow{{Label: "x", Min: &two, Max: &one}}}, false},
		{"not a limit", sheetInput{Name: "x", Rows: []readingRow{{Label: "x", Min: &nan}}}, false},
		{"long value", sheetInput{Name: "x", Rows: []readingRow{{Label: "x", After: strings.Repeat("5", 41)}}}, false},
		{"too many lines", sheetInput{Name: "x", Rows: slices.Repeat([]readingRow{{Label: "x"}}, maxSheetRows+1)}, false},
		{"measured next week", sheetInput{Name: "x", BeforeOn: "2027-01-09", Rows: []readingRow{{Label: "x"}}}, false},
		{"not a day", sheetInput{Name: "x", AfterOn: "yesterday", Rows: []readingRow{{Label: "x"}}}, false},
	} {
		if msg := c.in.clean(now); (msg == "") != c.ok {
			t.Errorf("%s: %q", c.name, msg)
		}
	}
	in := sheetInput{Name: " Rails ", Rows: []readingRow{{Label: " +5  V ", Before: " 4.9 ", BeforeState: "low"}}}
	in.clean(now)
	if in.Name != "Rails" || in.Rows[0].Label != "+5 V" || in.Rows[0].Before != "4.9" || in.Rows[0].BeforeState != "" {
		t.Errorf("not tidied: %+v", in)
	}
	if !in.before.Valid || in.after.Valid {
		t.Error("values without a day were measured today; no values, no day")
	}
}

// Ready sheets and checklists are each for one field and some kinds of item,
// and keep to the limits of one made by hand.
func TestReadingTemplatesAreValid(t *testing.T) {
	seen := map[string]bool{}
	for _, tpl := range readingTemplates {
		if seen[tpl.ID] || tpl.ID == "" || tpl.Description == "" {
			t.Errorf("%q is there twice, or has no id or description", tpl.ID)
		}
		seen[tpl.ID] = true
		if !slices.Contains(workFields, tpl.Field) || len(tpl.Kinds) == 0 || slices.ContainsFunc(tpl.Kinds, func(k string) bool { return !hasLogbook(k) }) {
			t.Errorf("%s: for field %q and kinds %q", tpl.ID, tpl.Field, tpl.Kinds)
		}
		if (tpl.Per == "") != (len(tpl.Places) == 0) {
			t.Errorf("%s: places without what they are, or the other way round", tpl.ID)
		}
		in := sheetInput{Name: tpl.Name, Rows: tpl.rows(nil)}
		want := slices.Clone(in.Rows)
		if msg := in.clean(time.Now()); msg != "" {
			t.Errorf("%s: %s", tpl.ID, msg)
		}
		if !slices.Equal(in.Rows, want) {
			t.Errorf("%s: untidy text", tpl.ID)
		}
	}
}

func TestChecklistTemplatesAreValid(t *testing.T) {
	seen := map[string]bool{}
	for _, tpl := range checklistTemplates {
		if seen[tpl.ID] || tpl.ID == "" || tpl.Description == "" {
			t.Errorf("%q is there twice, or has no id or description", tpl.ID)
		}
		seen[tpl.ID] = true
		if !slices.Contains(workFields, tpl.Field) || len(tpl.Kinds) == 0 || slices.ContainsFunc(tpl.Kinds, func(k string) bool { return !hasJobs(k) }) {
			t.Errorf("%s: for field %q and kinds %q", tpl.ID, tpl.Field, tpl.Kinds)
		}
		in := checklistInput{Name: tpl.Name, Items: tpl.items()}
		want := slices.Clone(in.Items)
		if msg := in.clean(); msg != "" {
			t.Errorf("%s: %s", tpl.ID, msg)
		}
		if !slices.Equal(in.Items, want) {
			t.Errorf("%s: untidy or empty text", tpl.ID)
		}
	}
}

func TestReadyOnesStayInTheirField(t *testing.T) {
	for _, field := range workFields {
		for _, kind := range []string{"device", "project", "tool", "part"} {
			a := store.Asset{Kind: kind, Field: field}
			for _, tpl := range jobTemplates {
				if tpl.fits(a) && tpl.Field != field {
					t.Errorf("%s is offered for a %s of %s", tpl.ID, kind, field)
				}
			}
			for _, tpl := range readingTemplates {
				if tpl.fits(a) && tpl.Field != field {
					t.Errorf("%s is offered for a %s of %s", tpl.ID, kind, field)
				}
			}
			for _, tpl := range checklistTemplates {
				if tpl.fits(a) && tpl.Field != field {
					t.Errorf("%s is offered for a %s of %s", tpl.ID, kind, field)
				}
			}
		}
	}
}

// A car is not offered what is for a motorcycle, nor the other way round;
// another vehicle is offered both. What is only for vehicles of some type is
// for vehicles.
func TestReadyOnesForEachTypeOfVehicle(t *testing.T) {
	offered := func(vehicle string) map[string]bool {
		a := store.Asset{Kind: "device", Field: fieldVehicle, VehicleType: optText(&vehicle)}
		out := map[string]bool{}
		for _, tpl := range jobTemplates {
			out["job "+tpl.ID] = tpl.fits(a)
		}
		for _, tpl := range checklistTemplates {
			out["check "+tpl.ID] = tpl.fits(a)
		}
		for _, tpl := range readingTemplates {
			out["read "+tpl.ID] = tpl.fits(a)
		}
		return out
	}
	car, motorcycle, other := offered("car"), offered("motorcycle"), offered("other")
	for id, want := range map[string][2]bool{
		"job car-restoration": {true, false}, "job motorcycle-restoration": {false, true}, "job engine-rebuild": {true, true},
		"check car-first-drive": {true, false}, "check motorcycle-first-ride": {false, true}, "check first-start": {true, true},
		"read wheel-alignment": {true, false}, "read motorcycle-forks": {false, true}, "read compression": {true, true},
		"job audio-restoration": {false, false}, "read torque-wrench-check": {false, false},
	} {
		if car[id] != want[0] || motorcycle[id] != want[1] || other[id] != (want[0] || want[1]) {
			t.Errorf("%s: for a car %v, a motorcycle %v, another %v", id, car[id], motorcycle[id], other[id])
		}
	}
	for _, tpl := range jobTemplates {
		for _, v := range tpl.Vehicles {
			if vehicleTypes[v] == "" || tpl.Field != fieldVehicle {
				t.Errorf("%s: for %q in %s", tpl.ID, v, tpl.Field)
			}
		}
	}
	for _, tpl := range checklistTemplates {
		for _, v := range tpl.Vehicles {
			if vehicleTypes[v] == "" || tpl.Field != fieldVehicle {
				t.Errorf("%s: for %q in %s", tpl.ID, v, tpl.Field)
			}
		}
	}
	for _, tpl := range readingTemplates {
		for _, v := range tpl.Vehicles {
			if vehicleTypes[v] == "" || tpl.Field != fieldVehicle {
				t.Errorf("%s: for %q in %s", tpl.ID, v, tpl.Field)
			}
		}
	}
}

func TestTemplatePlaces(t *testing.T) {
	tpl := readingTemplate{Per: "Tube", Places: []string{"V1", "V2"}, Rows: []templateReading{{Label: "Plate"}, {Label: "Cathode"}}}
	var got []string
	for _, r := range tpl.rows([]string{" V7 ", "", "V8"}) {
		got = append(got, r.Place+" "+r.Label)
	}
	if !slices.Equal(got, []string{"V7 Plate", "V7 Cathode", "V8 Plate", "V8 Cathode"}) {
		t.Errorf("%q", got)
	}
	if n := len(tpl.rows(nil)); n != 4 {
		t.Errorf("without places of their own: %d lines, want its own two times two", n)
	}
}

func TestChecklistEntry(t *testing.T) {
	items := []checkItem{
		{Section: "Sound", Text: "Both channels", Result: "pass"},
		{Section: "Sound", Text: "No hum", Result: "fail", Value: "4 mV", Note: "Gone with the cover on"},
		{Section: "Inputs", Text: "Phono", Result: "na"},
		{Section: "Inputs", Text: "Tape"},
	}
	title, body := checklistEntry("Final test", "On the bench", items)
	if title != "Final test: 1 passed, 1 failed, 1 not needed, 1 not checked" {
		t.Errorf("title %q", title)
	}
	want := "On the bench\n\n**Failed**\n- ✗ Sound: No hum (4 mV). Gone with the cover on\n\n**Sound**\n- ✓ Both channels\n\n**Inputs**\n- – Phono (not needed)\n- ○ Tape (not checked)"
	if body != want {
		t.Errorf("body:\n%s", body)
	}
	// The longest list there can be still makes an entry.
	x := strings.Repeat("x", 300)
	long := slices.Repeat([]checkItem{{Section: x[:60], Text: x[:200], Result: "fail", Value: x[:60], Note: x}}, maxCheckItems)
	if title, body = checklistEntry(x[:120], x, long); len([]rune(title)) > 120 || len([]rune(body)) > maxLogBody {
		t.Errorf("too long: a title of %d and a body of %d", len([]rune(title)), len([]rune(body)))
	}
}
