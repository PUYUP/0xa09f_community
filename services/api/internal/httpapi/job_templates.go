package httpapi

import (
	"slices"

	"a09f/api/internal/store"
)

// Ready lists of jobs to start an item with. Each belongs to one field of work
// and some kinds of item, and is only offered there. They are starting points:
// once added, the jobs and tasks are the item's own.

type templateJob struct {
	Name  string   `json:"name"`
	Tasks []string `json:"tasks"`
}

type jobTemplate struct {
	ID          string        `json:"id"`
	Field       string        `json:"field"`
	Kinds       []string      `json:"kinds"`
	Vehicles    []string      `json:"vehicles,omitempty"` // only for these types of vehicle
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Jobs        []templateJob `json:"jobs"`
}

// fits: for this item's field, kind and type of vehicle.
func (t jobTemplate) fits(a store.Asset) bool {
	return t.Field == a.Field && slices.Contains(t.Kinds, a.Kind) && madeFor(t.Vehicles, a)
}

// jobTemplates is every list there is, in the order they are offered.
var jobTemplates = slices.Concat(electronicsTemplates, vehicleJobs)

var electronicsTemplates = []jobTemplate{
	{ID: "electronics-repair", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Electronics repair", Description: "Any device that came in with a fault.", Jobs: []templateJob{
		{Name: "Inspection", Tasks: []string{"Photos of the outside, the labels and the connectors", "Write down the symptom in the owner's words", "Check the fuse, the cord and the plug", "Open it and take photos before anything moves", "Look for burnt, leaking or loose parts"}},
		{Name: "Find the fault", Tasks: []string{"Measure the supply voltages", "Compare with the schematic or a working unit", "Name the faulty part or stage"}},
		{Name: "Repair", Tasks: []string{"Order the parts", "Replace the faulty parts", "Check the solder joints around them"}},
		{Name: "Test", Tasks: []string{"First power-up with limited current", "Measure the voltages again", "Test every function and input", "Let it run for an hour or more"}},
		{Name: "Close up", Tasks: []string{"Clean the inside and the case", "All screws, feet and covers back", "Photos of the finished work"}},
	}},
	{ID: "audio-restoration", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Amplifier or receiver restoration", Description: "Solid-state hi-fi that should work for years again.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos of every side and every board", "First power-up on a dim bulb tester or variac", "Measure the DC offset and the supply rails", "List what works and what does not"}},
		{Name: "Power supply", Tasks: []string{"Measure the filter capacitors: capacitance, ESR, leakage", "Replace dried-out electrolytics", "Check the rectifier and the regulators", "Measure ripple under load"}},
		{Name: "Protection and relay", Tasks: []string{"Check the protection circuit", "Clean or replace the speaker relay", "Measure the relay's contact resistance"}},
		{Name: "Amplifier boards", Tasks: []string{"Check the output and driver transistors", "Replace the electrolytics on the boards", "Renew thermal paste and insulators", "Resolder cracked joints"}},
		{Name: "Preamp, phono and tone controls", Tasks: []string{"Replace noisy transistors and capacitors", "Test every input, left and right"}},
		{Name: "Switches and controls", Tasks: []string{"Clean the potentiometers", "Clean the switches and the input selector", "Check the jacks and the speaker terminals"}},
		{Name: "Tuner and dial", Tasks: []string{"Replace the dial lamps", "Check the dial cord", "Check the FM and AM alignment"}},
		{Name: "Adjustments", Tasks: []string{"Set the DC offset", "Set the idle current", "Set them again after warming up"}},
		{Name: "Case and front panel", Tasks: []string{"Wash the knobs and the front panel", "Repair the wood or the case"}},
		{Name: "Final test", Tasks: []string{"Output power into a dummy load", "Noise, hum and channel balance", "Listen for several hours"}},
	}},
	{ID: "tube-restoration", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Tube radio or amplifier restoration", Description: "High voltages inside: discharge the capacitors first, every time.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos of the chassis, top and bottom", "Write down every tube and its place", "Check the transformers for shorts and open windings", "Do not plug it in yet"}},
		{Name: "Safety", Tasks: []string{"Replace the mains cord", "Add or check the fuse", "Replace line capacitors with X and Y safety types", "Check the isolation of the chassis"}},
		{Name: "Power supply", Tasks: []string{"Replace the filter capacitors", "Check the rectifier", "Bring the voltage up slowly and measure B+"}},
		{Name: "Coupling and bypass capacitors", Tasks: []string{"Replace paper and wax capacitors", "Replace the cathode bypass capacitors"}},
		{Name: "Resistors", Tasks: []string{"Measure every resistor in place", "Replace those more than 20% off"}},
		{Name: "Tubes and sockets", Tasks: []string{"Test the tubes", "Clean and tighten the sockets"}},
		{Name: "Output stage and speaker", Tasks: []string{"Measure the plate and screen voltages", "Set the bias", "Check the output transformer and the speaker"}},
		{Name: "Alignment", Tasks: []string{"Align the IF stages", "Align the oscillator and the antenna circuit"}},
		{Name: "Cabinet", Tasks: []string{"Clean or refinish the cabinet", "Grille cloth, knobs and dial glass"}},
		{Name: "Final test", Tasks: []string{"Run for several hours and check the temperatures", "Measure the voltages again and write them down"}},
	}},
	{ID: "computer-repair", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Computer, console or logic board", Description: "From power rail to picture.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos of the board, front and back", "Remove a leaking battery first", "Back up the disk or the ROMs if they can be read"}},
		{Name: "Power", Tasks: []string{"Measure every rail without the board", "Look for shorts on the rails", "Replace the capacitors of the power supply"}},
		{Name: "Board", Tasks: []string{"Clean corrosion and repair the traces", "Replace leaking electrolytics", "Check the clock and the reset", "Check the CPU, the bus and the memory"}},
		{Name: "Storage and drives", Tasks: []string{"Clean and lubricate the drives", "Test reading and writing"}},
		{Name: "Connectors, keyboard and controllers", Tasks: []string{"Clean the edge connectors and the ports", "Test every key and button"}},
		{Name: "Case", Tasks: []string{"Clean the plastics", "Feet, labels and missing screws"}},
		{Name: "Final test", Tasks: []string{"Run a diagnostic or a memory test", "Let it run for several hours"}},
	}},
	{ID: "tape-turntable", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Tape deck or turntable service", Description: "Moving parts, rubber and alignment.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos of the mechanism before anything moves", "Test every function and note the faults"}},
		{Name: "Mechanism", Tasks: []string{"Replace the belts and the idler tires", "Clean the old grease and lubricate again", "Check the motors and the bearings"}},
		{Name: "Heads or cartridge", Tasks: []string{"Clean and demagnetize the heads, or check the stylus", "Measure the wear"}},
		{Name: "Electronics", Tasks: []string{"Replace dried-out electrolytics", "Clean the switches and the potentiometers"}},
		{Name: "Adjustments", Tasks: []string{"Set the speed and measure wow and flutter", "Set the azimuth, or the tracking force and anti-skate", "Set the levels and the bias"}},
		{Name: "Final test", Tasks: []string{"Play and record on every track or both sides", "Listen for an hour or more"}},
	}},
	{ID: "instrument-repair", Field: fieldElectronics, Kinds: []string{"device"}, Name: "Test instrument repair", Description: "Repaired first, then checked against a reference.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos and the serial number", "Self-test and error codes", "Measure how far off it is before touching anything"}},
		{Name: "Power supply", Tasks: []string{"Measure the rails and the ripple", "Replace leaking capacitors"}},
		{Name: "Repair", Tasks: []string{"Find the faulty stage with the service manual", "Replace the faulty parts"}},
		{Name: "Switches, display and controls", Tasks: []string{"Clean the range switches and the connectors", "Check every segment, lamp and button"}},
		{Name: "Calibration", Tasks: []string{"Warm up as the manual says", "Check every range against a reference", "Adjust and check again", "Write down the results"}},
	}},
	{ID: "electronics-build", Field: fieldElectronics, Kinds: []string{"project"}, Name: "Electronics build", Description: "From idea to a finished device in its case.", Jobs: []templateJob{
		{Name: "Design", Tasks: []string{"Write down what it has to do", "Choose the main parts and read their datasheets", "Draw the schematic"}},
		{Name: "Breadboard", Tasks: []string{"Build and test each block", "Measure the current it draws"}},
		{Name: "Circuit board", Tasks: []string{"Lay out the board", "Check the footprints against the real parts", "Order or etch the boards"}},
		{Name: "Assembly", Tasks: []string{"Solder the power supply and test it first", "Solder the rest", "Check for shorts"}},
		{Name: "Firmware", Tasks: []string{"First program: blink a light", "Test every input and output"}},
		{Name: "Enclosure", Tasks: []string{"Drill and fit the connectors and controls", "Labels"}},
		{Name: "Test", Tasks: []string{"Test every function", "Let it run for a day", "Write down what to change next time"}},
	}},
	{ID: "kit-build", Field: fieldElectronics, Kinds: []string{"project"}, Name: "Kit build", Description: "A kit with its manual.", Jobs: []templateJob{
		{Name: "Unpack", Tasks: []string{"Check the parts against the list", "Read the manual once from start to end"}},
		{Name: "Assembly", Tasks: []string{"Low parts first: resistors and diodes", "Then sockets, capacitors and connectors", "Check every solder joint"}},
		{Name: "First power-up", Tasks: []string{"Check for shorts", "Measure the supply before putting in the chips"}},
		{Name: "Adjust and finish", Tasks: []string{"Set it up as the manual says", "Close the case"}},
	}},
}
