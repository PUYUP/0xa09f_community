package httpapi

import (
	"slices"

	"a09f/api/internal/store"
)

// Ready checklists. Each belongs to one field of work and is offered for the
// kinds of item it says.

type templateCheck struct {
	Section string   `json:"section"`
	Items   []string `json:"items"`
}

type checklistTemplate struct {
	ID          string          `json:"id"`
	Field       string          `json:"field"`
	Kinds       []string        `json:"kinds"`
	Vehicles    []string        `json:"vehicles,omitempty"` // only for these types of vehicle
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Sections    []templateCheck `json:"sections"`
}

func (t checklistTemplate) fits(a store.Asset) bool {
	return t.Field == a.Field && slices.Contains(t.Kinds, a.Kind) && madeFor(t.Vehicles, a)
}

func (t checklistTemplate) items() []checkItem {
	var out []checkItem
	for _, s := range t.Sections {
		for _, i := range s.Items {
			out = append(out, checkItem{Section: s.Section, Text: i})
		}
	}
	return out
}

// checklistTemplates is every ready checklist, in the order they are offered.
var checklistTemplates = slices.Concat(electronicsChecklists, vehicleChecklists)

var electronicsChecklists = []checklistTemplate{
	{ID: "electronics-intake", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Received", Description: "What came in, and in which state, before it goes on the bench.", Sections: []templateCheck{
		{Section: "With it", Items: []string{"Power cord or adapter", "Remote control", "Cables and accessories", "Manual or papers"}},
		{Section: "Outside", Items: []string{"Case without cracks or dents", "Front panel, glass and display", "Knobs, buttons and switches complete", "Feet and screws complete", "Serial number readable"}},
		{Section: "Signs of trouble", Items: []string{"No smell of burning", "No liquid or corrosion", "No earlier repairs", "Nothing loose inside when tilted"}},
		{Section: "The complaint", Items: []string{"The symptom was seen here too", "Photos taken of every side"}},
	}},
	{ID: "first-power-up", Field: fieldElectronics, Kinds: []string{"device", "project"}, Name: "Safe to power up", Description: "Before the first time it gets power on the bench.", Sections: []templateCheck{
		{Section: "Power off", Items: []string{"Cord and plug undamaged", "Fuse present, with the right rating", "Nothing loose, burnt or leaking inside", "Set to the local mains voltage", "No short on the supply rails", "Mains to chassis measured, insulation good"}},
		{Section: "First power", Items: []string{"Current limited: dim bulb tester, variac or bench supply", "Speakers and expensive loads disconnected", "No smoke, smell or noise", "Rails come up and stay", "Current draw is normal", "Nothing gets too hot in ten minutes"}},
	}},
	{ID: "audio-final", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Final test, audio", Description: "For an amplifier, receiver or radio that is about to leave the bench.", Sections: []templateCheck{
		{Section: "Sound", Items: []string{"Both channels, same level", "No hum or hiss at normal volume", "No crackle from the volume, balance and tone controls", "Headphone output", "No pop when switching on or off"}},
		{Section: "Inputs", Items: []string{"Phono", "Tuner FM", "Tuner AM", "Tape and monitor", "Auxiliary or line"}},
		{Section: "Protection and heat", Items: []string{"Protection relay clicks in", "DC offset within limits", "Two hours at normal volume without getting too hot"}},
		{Section: "Looks", Items: []string{"All lamps and the dial pointer", "Meters move alike", "Cover, feet and screws back"}},
	}},
	{ID: "tape-final", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Final test, tape deck", Description: "Every function of the mechanism, then the sound.", Sections: []templateCheck{
		{Section: "Mechanism", Items: []string{"Play, both directions if it has them", "Fast forward and rewind to the end", "Pause and stop", "Automatic stop at the end of the tape", "Counter", "Does not crease or eat the tape"}},
		{Section: "Sound", Items: []string{"Playback, both channels", "Recording, both channels", "Erases completely", "Noise reduction", "Level meters"}},
	}},
	{ID: "computer-final", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Final test, computer or console", Description: "From a cold start to hours of running.", Sections: []templateCheck{
		{Section: "Start", Items: []string{"Starts cold, several times", "Picture clean and stable", "Sound", "Memory test without errors"}},
		{Section: "Ports and drives", Items: []string{"Keyboard: every key", "Mouse and controllers, every port", "Cartridge, card or expansion slots", "Drives read and write", "Serial, parallel and network ports"}},
		{Section: "Running", Items: []string{"Clock keeps time without power", "Four hours without a fault", "No part gets too hot"}},
	}},
	{ID: "instrument-final", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Final test, test instrument", Description: "Before it is trusted again.", Sections: []templateCheck{
		{Section: "Function", Items: []string{"Self-test passes", "Every range and mode", "Every button, knob and connector", "Display: every segment or the whole trace"}},
		{Section: "Accuracy", Items: []string{"Warmed up as the manual says", "Every range checked against a reference", "Results written down as readings"}},
		{Section: "Safety", Items: []string{"Right fuses fitted", "Probes and cords undamaged", "Case closed, all screws in"}},
	}},
	{ID: "build-final", Field: fieldElectronics, Kinds: []string{"project"}, Name: "Build test", Description: "For something you built, before it goes to work.", Sections: []templateCheck{
		{Section: "Before power", Items: []string{"Polarity of the supply, diodes and electrolytics", "No solder bridges", "No short between supply and ground"}},
		{Section: "Function", Items: []string{"Supply voltages right under load", "Every input", "Every output", "Starts again by itself after losing power"}},
		{Section: "Finish", Items: []string{"Strain relief on the cables", "Runs for a day without a fault", "Code, schematic and board files saved here"}},
	}},
	{ID: "electronics-handover", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Hand-over", Description: "When the owner comes to collect it.", Sections: []templateCheck{
		{Section: "Ready", Items: []string{"Closed, all screws in", "Electrical safety checked after closing", "Cleaned", "Everything that came with it is back"}},
		{Section: "With the owner", Items: []string{"Shown working", "Explained what was done, and what was not", "Old parts shown or given back", "Warranty explained"}},
	}},
}
