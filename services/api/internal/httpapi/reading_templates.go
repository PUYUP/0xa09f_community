package httpapi

import (
	"slices"

	"a09f/api/internal/store"
)

// Ready sheets of readings. Each belongs to one field of work and is offered
// for the kinds of item it says. Limits are only given where they hold for
// any item; the others come from its service manual.

type templateReading struct {
	Label     string   `json:"label"`
	Unit      string   `json:"unit,omitempty"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	Expected  string   `json:"expected,omitempty"`
	Reference string   `json:"reference,omitempty"`
}

type readingTemplate struct {
	ID          string   `json:"id"`
	Field       string   `json:"field"`
	Kinds       []string `json:"kinds"`
	Vehicles    []string `json:"vehicles,omitempty"` // only for these types of vehicle
	Group       string   `json:"group,omitempty"`    // under which heading it is offered
	Name        string   `json:"name"`
	Description string   `json:"description"`
	// Its lines are repeated for each of these: Per "Tube", Places V1, V2, V3.
	Per    string            `json:"per,omitempty"`
	Places []string          `json:"places,omitempty"`
	Rows   []templateReading `json:"rows"`
}

// fits: for this item's field (a tool for both: either one's) and kind.
func (t readingTemplate) fits(a store.Asset) bool {
	return (t.Field == a.Field || a.Field == fieldBoth) && slices.Contains(t.Kinds, a.Kind) && madeFor(t.Vehicles, a)
}

// rows are the template's lines, once for each place.
func (t readingTemplate) rows(places []string) []readingRow {
	var at []string
	if t.Per != "" {
		for _, p := range places {
			if p, _ = oneLine(p, 1000); p != "" {
				at = append(at, p)
			}
		}
		if len(at) == 0 {
			at = t.Places
		}
	} else {
		at = []string{""}
	}
	var out []readingRow
	for _, p := range at {
		for _, r := range t.Rows {
			out = append(out, readingRow{Place: p, Label: r.Label, Unit: r.Unit, Min: r.Min, Max: r.Max, Expected: r.Expected, Reference: r.Reference})
		}
	}
	return out
}

func limit(n float64) *float64 { return &n }

// readingTemplates is every ready sheet, in the order they are offered.
var readingTemplates = slices.Concat(electronicsReadings, vehicleReadings)

var electronicsReadings = []readingTemplate{
	{ID: "supply-rails", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Supply voltages", Description: "Every rail of the power supply, under its normal load.",
		Per: "Rail", Places: []string{"+5 V", "+12 V", "-12 V"}, Rows: []templateReading{
			{Label: "Resistance to ground, power off", Unit: "Ω"}, {Label: "Voltage", Unit: "V"}, {Label: "Ripple, peak to peak", Unit: "mV"}}},
	{ID: "tube-voltages", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Tube voltages", Description: "At each tube's pins, warmed up, against the schematic. High voltage: one hand, insulated probes.",
		Per: "Tube", Places: []string{"V1", "V2", "V3"}, Rows: []templateReading{
			{Label: "Plate (anode)", Unit: "V"}, {Label: "Screen grid", Unit: "V"}, {Label: "Control grid", Unit: "V"}, {Label: "Cathode", Unit: "V"}, {Label: "Heater", Unit: "V"}}},
	{ID: "amplifier-channels", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Amplifier, per channel", Description: "DC offset and idle current before the speakers go back on, then the output.",
		Per: "Channel", Places: []string{"Left", "Right"}, Rows: []templateReading{
			{Label: "DC offset at the output", Unit: "mV", Min: limit(-50), Max: limit(50), Reference: "Common limit; the service manual may say less"},
			{Label: "Idle current", Unit: "mA"}, {Label: "Output power into 8 Ω", Unit: "W"}, {Label: "Distortion at 1 kHz", Unit: "%"}, {Label: "Signal to noise", Unit: "dB"}}},
	{ID: "capacitors", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Capacitors", Description: "Measured out of the circuit, or with one leg lifted.",
		Per: "Capacitor", Places: []string{"C1", "C2", "C3"}, Rows: []templateReading{
			{Label: "Capacitance", Unit: "µF"}, {Label: "ESR", Unit: "Ω"}, {Label: "Leakage at its rated voltage", Unit: "µA"}}},
	{ID: "test-points", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Test points", Description: "The voltages and signals the schematic gives.",
		Per: "Test point", Places: []string{"TP1", "TP2", "TP3"}, Rows: []templateReading{
			{Label: "DC voltage", Unit: "V"}, {Label: "Signal, peak to peak", Unit: "V"}}},
	{ID: "tuner", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Tuner alignment", Description: "For a radio, receiver or tuner.", Rows: []templateReading{
		{Label: "AM intermediate frequency", Unit: "kHz"}, {Label: "FM intermediate frequency", Unit: "MHz"}, {Label: "Dial error at the low end", Unit: "kHz"}, {Label: "Dial error at the high end", Unit: "kHz"},
		{Label: "FM sensitivity", Unit: "µV"}, {Label: "Stereo separation at 1 kHz", Unit: "dB"}}},
	{ID: "tape-deck", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Tape deck", Description: "With a test tape; write down which one in the note.", Rows: []templateReading{
		{Label: "Speed, as the frequency of the test tone", Unit: "Hz"}, {Label: "Wow and flutter", Unit: "%"}, {Label: "Take-up torque", Unit: "g·cm"}, {Label: "Azimuth, phase between channels at 10 kHz", Unit: "°"},
		{Label: "Playback level, left", Unit: "dB"}, {Label: "Playback level, right", Unit: "dB"}}},
	{ID: "turntable", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Turntable", Description: "Speed, and how the cartridge is set up.", Rows: []templateReading{
		{Label: "Speed at 33⅓", Unit: "rpm", Expected: "33.33"}, {Label: "Speed at 45", Unit: "rpm", Expected: "45.00"}, {Label: "Wow and flutter", Unit: "%"}, {Label: "Tracking force", Unit: "g"}, {Label: "Anti-skate", Unit: "g"}}},
	{ID: "battery-pack", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Battery cells", Description: "Each cell, charged and rested.",
		Per: "Cell", Places: []string{"Cell 1", "Cell 2", "Cell 3"}, Rows: []templateReading{
			{Label: "Open-circuit voltage", Unit: "V"}, {Label: "Internal resistance", Unit: "mΩ"}, {Label: "Capacity", Unit: "mAh"}}},
	{ID: "instrument-check", Field: fieldElectronics, Kinds: []string{"tool", "device"}, Name: "Instrument against a reference", Description: "What it reads on each range when the reference is applied. Set the limits from its accuracy.",
		Per: "Range", Places: []string{"DC 1 V", "DC 10 V", "DC 100 V", "1 kΩ", "100 kΩ"}, Rows: []templateReading{{Label: "Reading"}}},
}
