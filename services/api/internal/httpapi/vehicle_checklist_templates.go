package httpapi

// Ready checklists for vehicles, in the order the work goes.

var vehicleChecklists = []checklistTemplate{
	{ID: "vehicle-intake", Field: fieldVehicle, Kinds: theWork, Name: "Received", Description: "What came in, and in which state, before it goes on the lift.", Sections: []templateCheck{
		{Section: "With it", Items: []string{"Keys, all of them", "Registration papers seen", "Manuals, receipts and history", "Loose parts, boxes and spares listed", "Tools, jack and spare wheel"}},
		{Section: "Identity", Items: []string{"Chassis or frame number matches the papers", "Engine number written down", "Odometer written down", "Plates photographed, for the workshop only"}},
		{Section: "Outside", Items: []string{"Photos of every side", "Dents, scratches and rust shown to the owner", "Glass and lights whole", "Nothing missing"}},
		{Section: "State", Items: []string{"Starts, or does not", "Brakes hold", "Leaks: oil, coolant, fuel, brake fluid", "Fuel level written down", "Battery disconnected or on a charger"}},
	}},
	{ID: "car-works", Field: fieldVehicle, Kinds: theWork, Vehicles: cars, Name: "What works, before taking it apart", Description: "So you know later which faults were there before you started.", Sections: []templateCheck{
		{Section: "Lights", Items: []string{"Low and high beam", "Parking and tail lights", "Brake lights", "Turn signals and hazard lights", "Reverse, fog and plate lights", "Interior and instrument lights"}},
		{Section: "Instruments", Items: []string{"Speedometer and odometer", "Tachometer", "Fuel gauge", "Temperature and oil pressure", "Warning lights", "Clock"}},
		{Section: "Motors and switches", Items: []string{"Wipers, every speed, and washer", "Heater fan and controls", "Horn", "Windows", "Locks and door switches", "Radio and antenna", "Rear window heater"}},
		{Section: "Mechanical", Items: []string{"Starts cold", "Idles", "Every gear, and reverse", "Clutch", "Brakes and parking brake", "Steering without play", "Charging"}},
	}},
	{ID: "motorcycle-works", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Name: "What works, before taking it apart", Description: "So you know later which faults were there before you started.", Sections: []templateCheck{
		{Section: "Lights and switches", Items: []string{"Low and high beam", "Tail light and plate light", "Brake light, from the lever and the pedal", "Turn signals", "Horn", "Kill switch and ignition lock", "Neutral, oil and high beam lights"}},
		{Section: "Instruments", Items: []string{"Speedometer and odometer", "Tachometer", "Instrument lights"}},
		{Section: "Mechanical", Items: []string{"Starts cold: kick and electric", "Idles", "Every gear, and neutral", "Clutch", "Front and rear brake", "Forks without play or leaks", "Steering turns freely from lock to lock", "Charging"}},
	}},
	{ID: "first-start", Field: fieldVehicle, Kinds: theWork, Name: "Before the first start", Description: "After a rebuild, or after years of standing.", Sections: []templateCheck{
		{Section: "Engine", Items: []string{"Turns two full turns by hand", "Oil filled, right type and level", "New filter", "Oil pressure built up on the starter, without plugs", "Coolant filled and bled", "Cam and ignition timing checked", "Throttle closes by itself"}},
		{Section: "Fuel and exhaust", Items: []string{"Fuel lines tight under pressure", "No fuel smell", "Exhaust fitted, and led outside"}},
		{Section: "Electrics", Items: []string{"Battery charged, polarity right", "Grounds fitted: engine and body or frame", "No wire near the exhaust or a belt"}},
		{Section: "Safety", Items: []string{"Fire extinguisher within reach", "Wheels blocked, in neutral", "Nothing and nobody near belts and fan", "Someone ready to switch it off"}},
		{Section: "Running", Items: []string{"Oil pressure within seconds", "No knocking", "No leaks", "Temperature comes up and stays", "Charging"}},
	}},
	{ID: "car-first-drive", Field: fieldVehicle, Kinds: theWork, Vehicles: cars, Name: "Before the first drive", Description: "Every one of these, every time the car has been apart.", Sections: []templateCheck{
		{Section: "Brakes", Items: []string{"Pedal firm, does not sink in a minute", "No leaks under pressure", "Fluid at its level", "Parking brake holds on a slope", "Stops straight at walking pace"}},
		{Section: "Steering and suspension", Items: []string{"Ball joints and tie rods tight, cotter pins in", "No play in the steering wheel", "Bushings tightened at ride height", "Full lock left and right touches nothing"}},
		{Section: "Wheels and tires", Items: []string{"Wheel nuts at their torque", "Tires not too old, right pressure", "Wheel bearings without play"}},
		{Section: "Lights and sight", Items: []string{"Low and high beam, aimed", "Brake lights and turn signals", "Wipers and washer", "Mirrors", "Horn"}},
		{Section: "Engine and drivetrain", Items: []string{"No leaks: oil, coolant, fuel", "Throttle returns by itself", "Oil pressure and charging", "Gearbox and axle filled"}},
		{Section: "Body", Items: []string{"Hood and doors latch", "Seats and belts bolted down", "No tools left behind"}},
		{Section: "To be allowed", Items: []string{"Insured and registered, or off the public road", "Someone knows where you are"}},
	}},
	{ID: "motorcycle-first-ride", Field: fieldVehicle, Kinds: theWork, Vehicles: motorcycles, Name: "Before the first ride", Description: "Every one of these, every time the motorcycle has been apart.", Sections: []templateCheck{
		{Section: "Brakes", Items: []string{"Front lever firm, does not reach the grip", "Rear pedal", "No leaks, fluid at its level", "Wheels turn freely when released", "Stops at walking pace"}},
		{Section: "Steering and chassis", Items: []string{"Steering head without play, turns freely", "Axles tight, pinch bolts and cotter pins in", "Forks even on both sides", "Cables do not pull at full lock", "Stand springs up by itself"}},
		{Section: "Wheels and tires", Items: []string{"Tires not too old, right pressure and direction", "Spokes tight", "Wheel bearings without play"}},
		{Section: "Engine and drive", Items: []string{"No leaks: oil, fuel", "Throttle snaps shut, also at full lock", "Clutch lever has free play", "Chain tension at its tightest point", "Oil level"}},
		{Section: "Lights", Items: []string{"Headlight aimed", "Brake light from both brakes", "Turn signals and horn", "Kill switch stops the engine"}},
		{Section: "To be allowed", Items: []string{"Insured and registered, or off the public road", "Helmet, gloves and jacket", "Someone knows where you are"}},
	}},
	{ID: "first-miles", Field: fieldVehicle, Kinds: theWork, Name: "After the first miles", Description: "After about 100 miles or 150 km: what settles shows now.", Sections: []templateCheck{
		{Section: "Tighten again", Items: []string{"Wheel nuts or axle nuts", "Suspension and steering", "Cylinder head, if the gasket asks for it", "Exhaust and manifolds", "Engine and gearbox mounts"}},
		{Section: "Look", Items: []string{"Leaks: oil, coolant, fuel, brake fluid", "Chafed wires and hoses", "Tires: no marks from rubbing", "Spark plugs: color"}},
		{Section: "Set and renew", Items: []string{"Oil and filter, after running in", "Brakes: bleed again", "Valve clearance", "Ignition timing and idle", "Chain or belts"}},
	}},
	{ID: "vehicle-handover", Field: fieldVehicle, Kinds: theWork, Name: "Hand-over", Description: "When the owner comes to collect it.", Sections: []templateCheck{
		{Section: "Ready", Items: []string{"Driven or ridden after the last work", "Wheel nuts at their torque", "All fluids at their level", "Clean inside and outside", "Everything that came with it is back"}},
		{Section: "With the owner", Items: []string{"Walked around it together", "Explained what was done, and what was not", "Old parts shown or given back", "Running in: speed, distance, first oil change", "When to come back to have bolts tightened", "Papers, keys and history file handed over"}},
	}},
}
