package httpapi

// Ready sheets of readings for vehicles. There are no limits in them: they
// differ from engine to engine and come from its manual. Units can be changed
// in the sheet (thousandths of an inch for mm, lb·ft for N·m).
//
// Together the engine sheets hold what an engine build sheet asks for: each
// is for one moment of the build, with its own day and its own tool.

const (
	groupEngine  = "Engine"
	groupRunning = "Fuel, ignition and electrics"
	groupChassis = "Chassis, wheels and brakes"
	groupBody    = "Body and paint"
)

var (
	perCylinder = []string{"Cylinder 1", "Cylinder 2", "Cylinder 3", "Cylinder 4"}
	perWheel    = []string{"Front left", "Front right", "Rear left", "Rear right"}
)

var vehicleReadings = []readingTemplate{
	// ---- engine
	{ID: "compression", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Compression and leak-down", Description: "Warm engine, all plugs out, throttle open. Cylinders close to each other matter more than the number.",
		Per: "Cylinder", Places: perCylinder, Rows: []templateReading{
			{Label: "Compression, dry", Unit: "bar"}, {Label: "Compression, with a little oil", Unit: "bar"}, {Label: "Leak-down", Unit: "%"}}},
	{ID: "oil-pressure", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Oil pressure", Description: "With a gauge screwed in, not the one on the dashboard.", Rows: []templateReading{
		{Label: "Cold, at idle", Unit: "bar"}, {Label: "Hot, at idle", Unit: "bar"}, {Label: "Hot, at 2,000 rpm", Unit: "bar"}, {Label: "Hot, at 4,000 rpm", Unit: "bar"}, {Label: "Oil temperature when hot", Unit: "°C"}}},
	{ID: "engine-cylinders", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: cylinders and pistons", Description: "The bore across and along the crankshaft, at the top and at the bottom, tells its wear, taper and roundness.",
		Per: "Cylinder", Places: perCylinder, Rows: []templateReading{
			{Label: "Bore at the top, across", Unit: "mm"}, {Label: "Bore at the top, along", Unit: "mm"}, {Label: "Bore at the bottom, across", Unit: "mm"}, {Label: "Bore at the bottom, along", Unit: "mm"},
			{Label: "Piston diameter", Unit: "mm"}, {Label: "Piston to bore clearance", Unit: "mm"}, {Label: "Deck height", Unit: "mm"}, {Label: "Head gasket, compressed thickness", Unit: "mm"},
			{Label: "Piston dome or dish volume", Unit: "cc"}, {Label: "Combustion chamber volume", Unit: "cc"}}},
	{ID: "engine-main-bearings", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: main bearings", Description: "Measured with the caps at their torque.",
		Per: "Main journal", Places: []string{"Main 1", "Main 2", "Main 3", "Main 4", "Main 5"}, Rows: []templateReading{
			{Label: "Bearing inside diameter", Unit: "mm"}, {Label: "Journal diameter", Unit: "mm"}, {Label: "Clearance", Unit: "mm"}, {Label: "Cap torque", Unit: "N·m"}}},
	{ID: "engine-rod-bearings", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: rod bearings", Description: "Measured with the caps at their torque.",
		Per: "Rod journal", Places: []string{"Rod 1", "Rod 2", "Rod 3", "Rod 4"}, Rows: []templateReading{
			{Label: "Bearing inside diameter", Unit: "mm"}, {Label: "Journal diameter", Unit: "mm"}, {Label: "Clearance", Unit: "mm"}, {Label: "Side clearance", Unit: "mm"}, {Label: "Stroke", Unit: "mm"}, {Label: "Cap torque", Unit: "N·m"}}},
	{ID: "engine-crankshaft", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: crankshaft", Description: "With the thrust bearing in place.", Rows: []templateReading{
		{Label: "Thrust clearance (end float)", Unit: "mm"}, {Label: "Runout at the middle journal", Unit: "mm"}, {Label: "Flywheel runout", Unit: "mm"}}},
	{ID: "engine-rings", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: piston rings", Description: "Gaps with the ring square in its own cylinder.",
		Per: "Cylinder", Places: perCylinder, Rows: []templateReading{
			{Label: "Top ring, end gap", Unit: "mm"}, {Label: "Top ring, side clearance", Unit: "mm"}, {Label: "Second ring, end gap", Unit: "mm"}, {Label: "Second ring, side clearance", Unit: "mm"},
			{Label: "Oil ring, end gap", Unit: "mm"}, {Label: "Oil ring, side clearance", Unit: "mm"}}},
	{ID: "engine-rods", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: connecting rods", Description: "The small end and its pin, and how the bolts were tightened.",
		Per: "Rod", Places: []string{"Rod 1", "Rod 2", "Rod 3", "Rod 4"}, Rows: []templateReading{
			{Label: "Pin diameter", Unit: "mm"}, {Label: "Small end bore", Unit: "mm"}, {Label: "Pin clearance in the rod", Unit: "mm"}, {Label: "Pin clearance in the piston", Unit: "mm"}, {Label: "Weight", Unit: "g"}, {Label: "Rod bolt torque", Unit: "N·m"}, {Label: "Rod bolt stretch", Unit: "mm"}}},
	{ID: "engine-valve-springs", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: valves and springs", Description: "One group for the intake valves and one for the exhaust valves, or name every valve.",
		Per: "Valve", Places: []string{"Intake", "Exhaust"}, Rows: []templateReading{
			{Label: "Stem to guide clearance", Unit: "mm"}, {Label: "Spring installed height", Unit: "mm"}, {Label: "Shim under the spring", Unit: "mm"}, {Label: "Spring force, valve closed", Unit: "N"}, {Label: "Spring force, valve open", Unit: "N"},
			{Label: "Height at coil bind", Unit: "mm"}, {Label: "Piston to valve clearance", Unit: "mm"}}},
	{ID: "engine-camshaft", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: camshaft", Description: "Write its grind number, and the lift the duration is given at, in the note.",
		Per: "Lobe", Places: []string{"Intake", "Exhaust"}, Rows: []templateReading{
			{Label: "Duration", Unit: "°"}, {Label: "Lobe center", Unit: "°"}, {Label: "Valve lift, as the card says", Unit: "mm"}, {Label: "Valve lift, measured", Unit: "mm"}}},
	{ID: "engine-closing", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Engine build: closing up", Description: "The last numbers before the first start.", Rows: []templateReading{
		{Label: "Valve clearance, intake", Unit: "mm"}, {Label: "Valve clearance, exhaust", Unit: "mm"}, {Label: "Cylinder head bolts, final torque", Unit: "N·m"}, {Label: "Compression ratio, as built", Unit: ":1"}, {Label: "Ignition timing, static", Unit: "°"}}},
	{ID: "valve-clearance", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Valve clearance and shims", Description: "Cold engine. Before: the clearance found and the shim that was in; after: what it is now.",
		Per: "Valve", Places: []string{"Cylinder 1 intake", "Cylinder 1 exhaust", "Cylinder 2 intake", "Cylinder 2 exhaust"}, Rows: []templateReading{
			{Label: "Clearance", Unit: "mm"}, {Label: "Shim", Unit: "mm"}}},
	{ID: "cooling", Field: fieldVehicle, Kinds: theWork, Group: groupEngine, Name: "Cooling system", Description: "Pressure tested cold, then watched while it warms up.", Rows: []templateReading{
		{Label: "Radiator cap opens at", Unit: "bar"}, {Label: "Pressure lost in ten minutes", Unit: "bar"}, {Label: "Thermostat starts to open at", Unit: "°C"}, {Label: "Fan switches on at", Unit: "°C"}, {Label: "Temperature while driving", Unit: "°C"}}},
	// ---- fuel, ignition and electrics
	{ID: "carburetor", Field: fieldVehicle, Kinds: theWork, Group: groupRunning, Name: "Carburetors", Description: "What was in it, and what is in it now.",
		Per: "Carburetor", Places: []string{"Carburetor 1", "Carburetor 2"}, Rows: []templateReading{
			{Label: "Main jet"}, {Label: "Idle or pilot jet"}, {Label: "Air jet"}, {Label: "Needle"}, {Label: "Needle clip, groove from the top"}, {Label: "Float height", Unit: "mm"}, {Label: "Mixture screw, turns out"}, {Label: "Vacuum at idle, synchronized", Unit: "mbar"}}},
	{ID: "fuel-injection", Field: fieldVehicle, Kinds: theWork, Group: groupRunning, Name: "Fuel injection", Description: "Flow and spray of each injector at the same pressure and time. The control unit and its map go in the note.",
		Per: "Injector", Places: []string{"Injector 1", "Injector 2", "Injector 3", "Injector 4"}, Rows: []templateReading{
			{Label: "Fuel pressure", Unit: "bar"}, {Label: "Flow", Unit: "cc/min"}, {Label: "Coil resistance", Unit: "Ω"}}},
	{ID: "ignition", Field: fieldVehicle, Kinds: theWork, Group: groupRunning, Name: "Ignition", Description: "Points or electronic.", Rows: []templateReading{
		{Label: "Points gap", Unit: "mm"}, {Label: "Dwell angle", Unit: "°"}, {Label: "Timing at idle, before top dead center", Unit: "°"}, {Label: "Timing at full advance, before top dead center", Unit: "°"}, {Label: "Spark plug gap", Unit: "mm"},
		{Label: "Coil, primary resistance", Unit: "Ω"}, {Label: "Coil, secondary resistance", Unit: "kΩ"}, {Label: "Plug lead and cap resistance", Unit: "kΩ"}}},
	{ID: "starting-charging", Field: fieldVehicle, Kinds: theWork, Group: groupRunning, Name: "Starting and charging", Description: "Say in the note whether it is a 6 V or a 12 V system, and which pole is ground.", Rows: []templateReading{
		{Label: "Battery at rest", Unit: "V"}, {Label: "Battery while starting", Unit: "V"}, {Label: "Starter current", Unit: "A"}, {Label: "Charging at idle", Unit: "V"}, {Label: "Charging at 2,500 rpm, lights on", Unit: "V"}, {Label: "Charging current", Unit: "A"},
		{Label: "Voltage drop on the ground side", Unit: "V"}, {Label: "Current with everything off", Unit: "mA"}}},
	// ---- chassis, wheels and brakes
	{ID: "disc-brakes", Field: fieldVehicle, Kinds: theWork, Group: groupChassis, Name: "Brakes: discs and pads", Description: "The smallest thickness allowed is cast or stamped on the disc: set it as the limit.",
		Per: "Brake", Places: []string{"Front left", "Front right"}, Rows: []templateReading{
			{Label: "Disc thickness", Unit: "mm"}, {Label: "Disc runout", Unit: "mm"}, {Label: "Pad thickness, inner", Unit: "mm"}, {Label: "Pad thickness, outer", Unit: "mm"}, {Label: "Caliper piston diameter", Unit: "mm"}}},
	{ID: "drum-brakes", Field: fieldVehicle, Kinds: theWork, Group: groupChassis, Name: "Brakes: drums and shoes", Description: "The largest diameter allowed is cast or stamped on the drum: set it as the limit.",
		Per: "Brake", Places: []string{"Rear left", "Rear right"}, Rows: []templateReading{
			{Label: "Drum inside diameter", Unit: "mm"}, {Label: "Drum out of round", Unit: "mm"}, {Label: "Lining thickness, front shoe", Unit: "mm"}, {Label: "Lining thickness, rear shoe", Unit: "mm"}, {Label: "Wheel cylinder bore", Unit: "mm"}}},
	{ID: "wheel-alignment", Field: fieldVehicle, Kinds: theWork, Vehicles: cars, Group: groupChassis, Name: "Wheel alignment", Description: "Loaded as it is driven, tires at their pressure, on a level floor.",
		Per: "Wheel", Places: perWheel, Rows: []templateReading{
			{Label: "Camber", Unit: "°"}, {Label: "Caster", Unit: "°"}, {Label: "Toe", Unit: "mm"}, {Label: "Ride height", Unit: "mm"}}},
	{ID: "springs", Field: fieldVehicle, Kinds: theWork, Vehicles: cars, Group: groupChassis, Name: "Springs and wheel bearings", Description: "Left and right should be close.",
		Per: "Wheel", Places: perWheel, Rows: []templateReading{
			{Label: "Spring free length", Unit: "mm"}, {Label: "Wheel bearing play", Unit: "mm"}, {Label: "Wheel runout, sideways", Unit: "mm"}}},
	{ID: "motorcycle-forks", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Group: groupChassis, Name: "Forks", Description: "Both legs the same.",
		Per: "Leg", Places: []string{"Left", "Right"}, Rows: []templateReading{
			{Label: "Tube runout", Unit: "mm"}, {Label: "Spring free length", Unit: "mm"}, {Label: "Oil amount", Unit: "ml"}, {Label: "Oil level from the top, compressed, no spring", Unit: "mm"}}},
	{ID: "motorcycle-wheels", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Group: groupChassis, Name: "Wheels", Description: "On the axle or on a truing stand.",
		Per: "Wheel", Places: []string{"Front", "Rear"}, Rows: []templateReading{
			{Label: "Rim runout, up and down", Unit: "mm"}, {Label: "Rim runout, sideways", Unit: "mm"}, {Label: "Axle runout", Unit: "mm"}, {Label: "Offset from the center of the hub", Unit: "mm"}, {Label: "Balance weight", Unit: "g"}}},
	{ID: "motorcycle-chain", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Group: groupChassis, Name: "Chain and sprockets", Description: "At the tightest point of the chain. Its size and links go in the note.", Rows: []templateReading{
		{Label: "Chain slack", Unit: "mm"}, {Label: "Length over 20 pitches", Unit: "mm"}, {Label: "Front sprocket", Unit: "teeth"}, {Label: "Rear sprocket", Unit: "teeth"}, {Label: "Swingarm side play", Unit: "mm"}}},
	{ID: "clutch", Field: fieldVehicle, Kinds: theWork, Group: groupChassis, Name: "Clutch", Description: "A motorcycle's plates: measure each, and write down the thinnest.", Rows: []templateReading{
		{Label: "Friction disc or plates, thickness", Unit: "mm"}, {Label: "Steel plates, warp", Unit: "mm"}, {Label: "Springs, free length", Unit: "mm"}, {Label: "Free play at the pedal or lever", Unit: "mm"}}},
	{ID: "gearbox-final-drive", Field: fieldVehicle, Kinds: theWork, Group: groupChassis, Name: "Gearbox and final drive", Description: "Take a photo of the contact pattern for the logbook.", Rows: []templateReading{
		{Label: "Input shaft end float", Unit: "mm"}, {Label: "Output shaft end float", Unit: "mm"}, {Label: "Layshaft end float", Unit: "mm"}, {Label: "Final drive ratio", Unit: ":1"}, {Label: "Crown wheel backlash", Unit: "mm"}, {Label: "Pinion bearing preload", Unit: "N·m"}, {Label: "Pinion shim", Unit: "mm"}}},
	{ID: "torque", Field: fieldVehicle, Kinds: theWork, Group: groupChassis, Name: "Torque", Description: "What was tightened, to what, by whom: the value the manual asks for goes in the limits.",
		Per: "Where", Places: []string{"Wheel nuts", "Brake calipers", "Steering", "Suspension"}, Rows: []templateReading{
			{Label: "Tightened to", Unit: "N·m"}}},
	// ---- body and paint
	{ID: "panel-gaps", Field: fieldVehicle, Kinds: theWork, Vehicles: cars, Group: groupBody, Name: "Panel gaps", Description: "Before taking it apart, and again before the paint. Measure each gap at both ends.",
		Per: "Gap", Places: []string{"Hood, left", "Hood, right", "Driver's door, front", "Driver's door, rear", "Passenger's door, front", "Passenger's door, rear", "Trunk lid, left", "Trunk lid, right"}, Rows: []templateReading{
			{Label: "At the top or front", Unit: "mm"}, {Label: "At the bottom or rear", Unit: "mm"}, {Label: "Height difference", Unit: "mm"}}},
	{ID: "chassis-dimensions", Field: fieldVehicle, Kinds: theWork, Group: groupBody, Name: "Chassis and frame dimensions", Description: "Between the points of the factory drawing: name them, and set the limits it gives.",
		Per: "Between", Places: []string{"Left diagonal", "Right diagonal", "Wheelbase, left", "Wheelbase, right"}, Rows: []templateReading{
			{Label: "Distance", Unit: "mm"}}},
	{ID: "paint-thickness", Field: fieldVehicle, Kinds: theWork, Group: groupBody, Name: "Paint thickness", Description: "Factory paint is even over the whole car; much more on one panel is a repair or filler.",
		Per: "Panel", Places: []string{"Hood", "Roof", "Trunk lid", "Front left fender", "Front right fender", "Left door", "Right door", "Rear left fender", "Rear right fender"}, Rows: []templateReading{
			{Label: "Thinnest", Unit: "µm"}, {Label: "Thickest", Unit: "µm"}}},
	{ID: "fuel-tank", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Group: groupBody, Name: "Fuel tank", Description: "Before and after cleaning or lining it.", Rows: []templateReading{
		{Label: "Test pressure", Unit: "bar"}, {Label: "Pressure lost in ten minutes", Unit: "bar"}, {Label: "Sheet thickness at the thinnest point", Unit: "mm"}, {Label: "Volume", Unit: "l"}}},
	// ---- tools
	{ID: "torque-wrench-check", Field: fieldVehicle, Kinds: []string{"tool"}, Name: "Torque wrench against a reference", Description: "What it reads, or clicks at, when the reference shows each value. Set the limits from its accuracy.",
		Per: "Set to", Places: []string{"20 N·m", "60 N·m", "100 N·m"}, Rows: []templateReading{{Label: "Reference shows", Unit: "N·m"}}},
	{ID: "micrometer-check", Field: fieldVehicle, Kinds: []string{"tool"}, Name: "Micrometer or caliper against gauge blocks", Description: "At 20 °C, clean faces, the same feel every time.",
		Per: "Block", Places: []string{"0 mm", "5 mm", "10 mm", "25 mm"}, Rows: []templateReading{{Label: "Reading", Unit: "mm"}}},
}
