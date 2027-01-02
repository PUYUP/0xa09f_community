package httpapi

import (
	"slices"

	"a09f/api/internal/store"
)

// Ready lists of jobs for vehicles. The two restorations go from the papers
// to the road, one job per stage; the others are for one trade or one
// problem. Nobody has to take a list whole: the jobs are chosen one by one.

var theWork = []string{"device", "project"} // a vehicle under repair, or one being built

// madeFor: whether something for these types of vehicle (none named: every
// one) is for this item. Another vehicle than a car or a motorcycle, such as
// a van, a tractor or a sidecar, is offered what there is for both.
func madeFor(types []string, a store.Asset) bool {
	return len(types) == 0 || a.VehicleType.String == "other" || slices.Contains(types, a.VehicleType.String)
}

var (
	cars        = []string{"car"}
	motorcycles = []string{"motorcycle"}
)

var vehicleJobs = []jobTemplate{
	{ID: "car-restoration", Field: fieldVehicle, Kinds: theWork, Vehicles: cars, Name: "Car restoration", Description: "From the papers to the road, one job for each stage. Leave out what this car does not need.", Jobs: []templateJob{
		{Name: "Goal and planning", Tasks: []string{"Decide what it will be: preserved, conserved, restored, repaired or modified, and why", "Check the title and the registration papers", "Set a budget for each job, with a reserve", "Find the service manual, the parts catalog and the wiring diagram", "Make room: shelves, boxes, bags and labels"}},
		{Name: "Identity and originality", Tasks: []string{"Photograph and write down the chassis number, engine, gearbox and body numbers", "Compare them with the papers", "Check casting numbers and date codes: cast before the car was built", "Read the trim plate, the paint code and the option codes", "Collect its history: owners, receipts, old photos", "Ask the maker's archive for the build record"}},
		{Name: "First inspection", Tasks: []string{"Photos all around, underneath, inside and of the engine bay, before anything moves", "Measure the panel gaps", "Map the rust and the old filler, with a paint gauge or a magnet", "Try every light, motor and instrument, and write down what works", "Compression and leak-down test", "Check the oil pressure and look for leaks", "List what is missing, wrong or not original"}},
		{Name: "Strip-down", Tasks: []string{"Photograph every part in place: cable and hose routes, shims, their order", "Bag and label: what it is, where it came from, left or right, how many bolts", "Write down the size, length and grade of the bolts", "Decide for each part: reuse, refurbish, replace, or missing", "Keep the original parts that will not go back on", "Note where every box is kept"}},
		{Name: "Shell and structure", Tasks: []string{"Support the shell before cutting: braces and a level stand", "Measure it against the factory dimensions", "Remove paint and rust: blasting or chemical", "Cut out the rust, make and weld in the repairs, one area at a time", "Photos before, during and after every repair", "Measure again after welding", "Rust protection, seam sealer, cavity wax"}},
		{Name: "Bodywork", Tasks: []string{"Repair or replace the panels, and note where each came from", "Hang the doors, hood and trunk lid, and set the gaps before any paint", "Filler, primer and block sanding", "Seam sealer and sound deadening"}},
		{Name: "Paint", Tasks: []string{"Measure the old paint before sanding it off", "Settle the color: code, mix and a test panel", "Protection: 2K paint needs an air-fed mask", "Primer, color and clear: product, batch, ratio, coats, time between them", "Write down the temperature and the humidity", "Sand and polish", "Keep paint for later repairs, and note where it is"}},
		{Name: "Engine", Tasks: []string{"Mark every part with its place: cylinder, journal, direction", "Clean it and check for cracks", "Measure the bores, journals, rings and valves", "Machine work: bore, hone, deck, crankshaft, cylinder head", "Assemble: clearances, torque, order, assembly lube", "First start: oil pressure and temperature", "Run it in, then change the oil and check the torque"}},
		{Name: "Fuel, ignition and exhaust", Tasks: []string{"Clean and seal the tank, renew the hoses", "Overhaul the carburetors or the injection", "Fuel pump: pressure and leaks", "Distributor, points or module, coil, leads and plugs", "Set the timing", "Exhaust: fit, hangers and leaks"}},
		{Name: "Cooling and lubrication", Tasks: []string{"Radiator: flush, test under pressure, recore if needed", "Water pump, thermostat and hoses", "Oil pump, cooler and filter", "Fill up and bleed: type, amount, date"}},
		{Name: "Clutch, gearbox and final drive", Tasks: []string{"Clutch disc, cover and release bearing", "Gearbox: bearings, synchros, seals, end float", "Driveshaft and joints", "Final drive: backlash, contact pattern, preload", "New oil: type and amount"}},
		{Name: "Suspension, steering and wheels", Tasks: []string{"Bushings, ball joints, shocks and springs", "Steering box or rack: play and preload", "Wheel bearings", "Tighten rubber bushings at ride height", "Wheels and tires: size, date code, balance", "Alignment, before and after"}},
		{Name: "Brakes", Tasks: []string{"Master cylinder, wheel cylinders and calipers: bore size, kit or new", "Discs, drums, pads and shoes: thickness, minimum, runout", "New pipes and hoses", "Old linings can hold asbestos: wet, never blown out", "Bleed: fluid, order, date", "Parking brake", "Test standing still, then at walking pace"}},
		{Name: "Electrics and instruments", Tasks: []string{"Map the harness before it comes out: colors, pins, route, grounds", "Repair the harness or make a new one", "Fuses and relays: place, amps, what for", "Starter, generator or alternator, regulator, battery", "Instruments, radio, clock: each its own repair, linked to this car", "Every light, horn and wiper"}},
		{Name: "Chrome, trim, glass and rubber", Tasks: []string{"Photograph and list the parts before they go to the plater", "Straighten and polish the trim, and note where the clips go", "Glass: codes, scratches, seals", "New rubber: where it came from", "Emblems: place, with measurements"}},
		{Name: "Interior", Tasks: []string{"Keep the old covers as patterns, and a sample of each material", "Seats: frame, springs, foam, covers", "Headliner, carpets and door panels", "Dashboard, steering wheel and knobs", "Seat belts and their anchors"}},
		{Name: "Reassembly", Tasks: []string{"Work back through the bags, and tick off each one", "Tighten the important bolts to their torque, and write down the values", "All fluids: type and amount", "Explain every part that is left over"}},
		{Name: "Testing and sorting out", Tasks: []string{"Go through the checks before the first drive", "First drive: short, slow and close to home", "Watch the temperature, oil pressure and charging", "Tighten and bleed again after the first miles", "Work off the list of findings"}},
		{Name: "Papers and history file", Tasks: []string{"Inspection, registration, historic status and insurance", "History file: receipts, paint formula, specialists, photos before and after", "Plan the first service: distance and date"}},
	}},
	{ID: "motorcycle-restoration", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Name: "Motorcycle restoration", Description: "From the papers to the road, one job for each stage. Leave out what this motorcycle does not need.", Jobs: []templateJob{
		{Name: "Goal and planning", Tasks: []string{"Decide what it will be: preserved, conserved, restored, repaired or modified, and why", "Check the title and the registration papers", "Set a budget for each job, with a reserve", "Find the service manual, the parts catalog and the wiring diagram", "Make room: a bench or lift, shelves, bags and labels"}},
		{Name: "Identity and originality", Tasks: []string{"Photograph and write down the frame and engine numbers", "Compare them with the papers", "Check casting numbers and date codes", "Find out which parts belong to this year and model", "Collect its history: owners, receipts, old photos", "Ask the maker's archive or the owners' club for its record"}},
		{Name: "First inspection", Tasks: []string{"Photos of every side and every detail, before anything moves", "Compression and leak-down test", "Try every light, switch and instrument, and write down what works", "Look inside the tank", "Check the forks, steering head, swingarm and wheels for play", "List what is missing, wrong or not original"}},
		{Name: "Strip-down", Tasks: []string{"Photograph cable, wire and hose routes", "Bag and label: what it is, where it came from, left or right, how many bolts", "Write down the size and length of the bolts", "Decide for each part: reuse, refurbish, replace, or missing", "Keep the original parts that will not go back on", "Note where every box is kept"}},
		{Name: "Frame, steering head and swingarm", Tasks: []string{"Check that the frame is straight", "Look for cracks and old welds", "Blasting, then paint or powder coating: mask the numbers, threads and bearing seats", "Steering head bearings", "Swingarm: play, bushings, straightness"}},
		{Name: "Tank, fenders and bodywork", Tasks: []string{"Tank: empty it, flush it and make it safe before any heat", "Remove the rust inside, line it if needed, test for leaks", "Dents and filler", "Side covers, fairing and fenders: cracks and mounts"}},
		{Name: "Paint and decals", Tasks: []string{"Measure and photograph the stripes and decals", "Settle the color: code, mix and a test panel", "Protection: 2K paint needs an air-fed mask", "Primer, color, decals and clear: product, batch, coats, time between them", "Keep paint for later repairs, and note where it is"}},
		{Name: "Engine", Tasks: []string{"Mark every part with its place and direction", "Measure the bores, pistons, rings and crankshaft", "Cylinder head: valves, guides, seats, springs", "Cam chain, tensioner and guides", "Set the valve clearance, and write down the shims", "Assemble: clearances, torque, order", "First start and running in, then change the oil"}},
		{Name: "Fuel, ignition and exhaust", Tasks: []string{"Fuel tap, filter and hoses", "Overhaul the carburetors: jets, needle, float height", "Synchronize the carburetors", "Points or CDI, coils, caps and plugs", "Set the timing", "Exhaust and mufflers: dents, leaks, gaskets"}},
		{Name: "Cooling and lubrication", Tasks: []string{"Oil pump, filter and lines", "Radiator, pump and thermostat, if it has them", "Fill up: type, amount, date"}},
		{Name: "Clutch, gearbox and final drive", Tasks: []string{"Clutch plates and springs: thickness and length", "Gearbox: shafts, forks, drum", "Chain and sprockets, or belt, or shaft", "New oil: type and amount"}},
		{Name: "Forks, shocks and wheels", Tasks: []string{"Forks: tubes straight, new seals, oil amount and level", "Rear shocks", "Wheel bearings", "Spokes: tension, and runout of the rims", "Tires: size, date code, direction, balance"}},
		{Name: "Brakes", Tasks: []string{"Master cylinder and calipers: bore size, kit or new", "Discs and pads, or drums and shoes: thickness, minimum, runout", "New hoses or cables", "Old linings can hold asbestos: wet, never blown out", "Bleed: fluid, date", "Test standing still, then at walking pace"}},
		{Name: "Electrics and instruments", Tasks: []string{"Map the harness before it comes out: colors, pins, route, grounds", "Repair the harness or make a new one", "Alternator, regulator, rectifier and battery", "Instruments and CDI: each its own repair, linked to this motorcycle", "Every light, the horn and the switches"}},
		{Name: "Chrome, polishing and fasteners", Tasks: []string{"Photograph and list the parts before they go to the plater", "Polish the covers and the rims", "Plate or replace the bolts, and keep the original heads where they show", "New rubber parts"}},
		{Name: "Seat, grips and footpegs", Tasks: []string{"Keep the old cover as a pattern", "Seat: base, foam, cover, strap", "Grips, footpegs and levers"}},
		{Name: "Reassembly", Tasks: []string{"Work back through the bags, and tick off each one", "Tighten the important bolts to their torque, and write down the values", "Cables: route, play, full lock left and right", "All fluids: type and amount", "Explain every part that is left over"}},
		{Name: "Testing and sorting out", Tasks: []string{"Go through the checks before the first ride", "First ride: short, slow and close to home", "Watch the temperature, oil and charging", "Tighten again after the first miles", "Work off the list of findings"}},
		{Name: "Papers and history file", Tasks: []string{"Inspection, registration, historic status and insurance", "History file: receipts, paint formula, specialists, photos before and after", "Plan the first service: distance and date"}},
	}},
	{ID: "vehicle-wake-up", Field: fieldVehicle, Kinds: theWork, Name: "Back on the road after years of standing", Description: "A barn find or a long sleep: make it safe first, then start it, then drive it.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos before it is washed or moved", "Numbers and papers", "Look for nests, rust, missing parts and old repairs", "Write down what the odometer shows"}},
		{Name: "Engine, before the first start", Tasks: []string{"Plugs out, a little oil in the cylinders, let it soak", "Turn it by hand: two full turns", "New oil and filter", "Turn it on the starter without plugs until there is oil pressure", "Coolant, hoses and belts"}},
		{Name: "Fuel", Tasks: []string{"Drain the old fuel, and look inside the tank", "New hoses and filter", "Clean the carburetors, or test the injection", "First start from a small clean tank"}},
		{Name: "Brakes", Tasks: []string{"Wheels off: cylinders, calipers, linings", "New hoses, new fluid", "Free the parking brake or the cables"}},
		{Name: "Electrics", Tasks: []string{"New battery, clean grounds", "Look for melted or chewed wires before connecting it", "Fuses of the right rating", "Charging, lights, horn"}},
		{Name: "Tires, steering and suspension", Tasks: []string{"Tires: age before tread", "Bearings, joints and bushings", "Seals and oil leaks"}},
		{Name: "First miles", Tasks: []string{"Go through the checks before the first drive or ride", "Short, slow and close to home", "Check the oil, the coolant and every bolt you touched", "Work off the list of findings"}},
	}},
	{ID: "engine-rebuild", Field: fieldVehicle, Kinds: theWork, Name: "Engine rebuild", Description: "On the stand or on the bench, measured at every step.", Jobs: []templateJob{
		{Name: "Before it comes out", Tasks: []string{"Compression, leak-down and oil pressure", "Noises, smoke and leaks", "Photos of the hoses, wires and linkages"}},
		{Name: "Take it apart", Tasks: []string{"Mark every part with its place: cylinder, journal, direction", "Keep bearings, pushrods and lifters in order", "Look at the wear, and take photos"}},
		{Name: "Clean and measure", Tasks: []string{"Clean the block, the head and the oilways", "Check for cracks", "Measure the bores, pistons, journals, rings and valve springs", "Decide what is machined and what is replaced"}},
		{Name: "Machine shop", Tasks: []string{"Bore and hone, to the pistons in hand", "Crankshaft: grind and polish", "Head: seats, guides, surface", "Balance", "Write down the sizes before and after"}},
		{Name: "Bottom end", Tasks: []string{"Main bearings: clearance and torque", "Thrust clearance of the crankshaft", "Ring gaps, per cylinder", "Rods: clearance and torque", "Oil pump and pickup"}},
		{Name: "Top end and timing", Tasks: []string{"Head gasket and head bolts, in their order", "Cam timing", "Piston to valve clearance", "Valve clearance"}},
		{Name: "First start and running in", Tasks: []string{"Prime the oil system", "Oil pressure, temperature, leaks", "Change the oil and the filter after the first miles", "Torque and valve clearance again"}},
	}},
	{ID: "body-and-paint", Field: fieldVehicle, Kinds: theWork, Name: "Bodywork and paint", Description: "From bare metal to the last polish.", Jobs: []templateJob{
		{Name: "As found", Tasks: []string{"Photos in daylight, every panel", "Paint thickness, per panel", "Panel gaps", "Map the rust, dents and old filler"}},
		{Name: "Strip and repair the metal", Tasks: []string{"Trim, glass and rubber off, bagged and labeled", "Strip the paint", "Cut out the rust, weld in new metal", "Keep the heat down, and check the shape as you go"}},
		{Name: "Fit and shape", Tasks: []string{"Everything hung, and the gaps set", "Filler, as thin as it can be", "Primer and block sanding"}},
		{Name: "Color", Tasks: []string{"Paint code and mix", "Test panel, seen in daylight", "Clean booth, air-fed mask for 2K paint", "Coats, times, temperature and humidity"}},
		{Name: "Finish", Tasks: []string{"Sand and polish: the grits used", "Measure the thickness again", "Cavity wax and underseal", "Trim, glass and rubber back on"}},
	}},
	{ID: "brake-overhaul", Field: fieldVehicle, Kinds: theWork, Name: "Brake overhaul", Description: "One circuit after the other. Nothing leaves before it stops.", Jobs: []templateJob{
		{Name: "Look and measure", Tasks: []string{"Discs, drums, pads and shoes: thickness and wear", "Leaks, swollen hoses, rusty pipes", "Old linings can hold asbestos: wet, never blown out"}},
		{Name: "Hydraulics or cables", Tasks: []string{"Master cylinder: bore, seals", "Calipers or wheel cylinders: pistons, seals", "New hoses, and pipes where needed", "Cables and linkages: free and greased"}},
		{Name: "Discs, drums and linings", Tasks: []string{"Machine or replace, above the minimum", "Pads or shoes, in pairs", "Runout"}},
		{Name: "Bleed and set", Tasks: []string{"New fluid: type and date", "Bleed in the order the manual gives", "Parking brake, or the free play of the lever and the pedal"}},
		{Name: "Test", Tasks: []string{"Hold the pedal or lever for a minute: it must not sink", "Look for leaks under pressure", "Walking pace, then from higher speed", "Check again after the first miles"}},
	}},
	{ID: "vehicle-fault", Field: fieldVehicle, Kinds: theWork, Name: "Find and repair a fault", Description: "It runs badly, leaks, rattles or does not start.", Jobs: []templateJob{
		{Name: "The complaint", Tasks: []string{"Write down the symptom in the owner's words", "When: cold or hot, which speed, which gear, which weather", "See, hear or feel it yourself", "What was done to it lately"}},
		{Name: "Find the cause", Tasks: []string{"The simple things first: fuel, spark, air, battery, grounds", "Measure, and compare with the manual", "Change one thing at a time", "Name the cause"}},
		{Name: "Repair", Tasks: []string{"Order the parts", "Replace or repair", "Look at what sits next to it while it is open"}},
		{Name: "Test", Tasks: []string{"Under the same conditions as the complaint", "Check for leaks and loose parts after the drive"}},
	}},
}
