"""
What the demo garage holds (see ../seed_demo_garage.py): a car taken through
every stage of a restoration, a motorcycle in the middle of one, and the car's
radio, an electronics repair of its own. All of it is made up; the workshop
says so. Days count from the day the item came in.
"""

from types import SimpleNamespace as _N

NAME = "Ox Garage"
ABOUT = (
    "A demo garage: one car taken through every stage of a restoration, from the barn to the road, one motorcycle on the lift, "
    "and a car radio on the bench.\n\nThe story and its values are made up, to show what a09f keeps. Do not take them over for your own car."
)
CURRENCY = "EUR"
# On each item too: its page is found without the workshop's.
MADE_UP = "\n\nDemo: a made-up story. Photos, where there are any, show other people's vehicles; do not take the values over for your own."

# category, field, name, price, description
SERVICES = [
    ("restoration", "vehicle", "Restoration, stage by stage", "Estimate per stage", "Cars and motorcycles from the sixties to the eighties. Each stage has its own estimate and its own logbook entries."),
    ("bodywork", "vehicle", "Rust repair and welding", "From €65 an hour", "Heater channels, floors, arches. Photos before, during and after every repair."),
    ("engine", "vehicle", "Carburetor overhaul and synchronizing", "From €180", "Cleaned, measured, new seals, and synchronized on the running engine."),
    ("repair", "electronics", "Car radio repair", "From €60", "Period radios repaired as they were, with a check on the bench before they go back into the dash."),
]

# field, name, brand, model, year, notes
TOOLS = [
    ("vehicle", "MIG welder", "", "", None, "0.6 mm wire for body sheet, 0.8 mm for the frame head."),
    ("vehicle", "Torque wrench, 20 to 200 N·m", "", "", None, "Checked against a reference once a year."),
    ("vehicle", "Paint thickness gauge", "", "", None, "Steel and aluminum."),
    ("vehicle", "Compression tester", "", "", None, "With adapters for 14 mm and 12 mm plugs."),
    ("vehicle", "Strobe light", "", "", None, "For the ignition timing."),
    ("vehicle", "Vacuum gauges, set of four", "", "", None, "For synchronizing carburetors."),
    ("vehicle", "Engine stand", "", "", None, ""),
    ("vehicle", "Dial gauge with magnetic stand", "", "", None, ""),
    ("both", "Multimeter", "Fluke", "117", 2019, "Bench and garage."),
    ("electronics", "Soldering station", "Weller", "WE 1010", 2021, ""),
]

# field, name, part number, unit, spec, place, least to keep, bought, shop, cost in cents
PARTS = [
    ("vehicle", "Brake fluid, DOT 4", "", "L", "New bottle every year", "Cabinet 2", 1, 5, "Parts counter", 4500),
    ("vehicle", "Engine oil, 15W-40 mineral", "", "L", "", "Cabinet 2", 5, 20, "Parts counter", 9800),
    ("vehicle", "Cavity wax", "", "L", "Thin, creeps into seams", "Cabinet 2", 1, 6, "Body shop supplier", 11400),
    ("vehicle", "Fuel hose, braided, 5 mm", "", "m", "For fuel with ethanol", "Drawer 4", 2, 8, "Parts counter", 3600),
    ("vehicle", "Spark plug", "W 8 AC", "pcs", "14 mm, short reach", "Drawer 1", 4, 12, "Parts counter", 2900),
    ("vehicle", "Spark plug", "D8EA", "pcs", "12 mm", "Drawer 1", 4, 8, "Motorcycle parts", 3100),
    ("vehicle", "Nut, M8, zinc plated", "", "pcs", "Class 8", "Drawer 3", 50, 200, "Fastener shop", 1400),
    ("vehicle", "Sheet steel, 1.0 mm", "", "m", "500 mm wide", "Rack, top", 1, 6, "Metal dealer", 7200),
    ("both", "Contact cleaner", "", "mL", "Dries without a film", "Cabinet 1", 100, 800, "Parts counter", 2400),
    ("vehicle", "Rear brake light switch", "", "pcs", "With spring", "", None, 0, "", 0),
]


def entry(day, job, title, body, **more):
    """One logbook entry. more: status, minutes, km, milestone, finish (the job), parts, tools, used (from stock)."""
    return _N(**{**dict(day=day, job=job, title=title, body=body, status=None, minutes=None, km=None, milestone=False, finish=False, parts=(), tools=(), used=()), **more})


def part(name, place="", removed="", origin=None, number="", quantity=1, unit="pcs"):
    return (name, place, removed, origin, number, quantity, unit)


BEETLE = _N(
    key="beetle", kind="device", field="vehicle", name="Volkswagen Beetle 1303", brand="Volkswagen", model="Beetle", year=1973,
    vehicle_type="car", unit="km", generation="1303", engine_code="AD", ended=40, lasts=760, status="done", outcome="fixed",
    service="Restoration, stage by stage", budget=1_650_000,
    notes="Stood outside for nine years and was sold as a project. The goal: a car to drive, in the color it left the factory in, with everything kept that could be kept." + MADE_UP,
    symptom="Did not start, and rusted through along both sills and the floor.",
    cause="Nine years outside on a slope: water ran into the heater channels and stayed there.",
    fix="New heater channels, floor pans and frame head; engine, brakes and wiring overhauled; painted in its own orange.",
    identity=dict(plate="DEMO 1303", vin="133 2 DEMO 0001", engine_no="AD DEMO 0002", gearbox_no="AT DEMO 0003", body_no="", other="Paint code on the sticker under the hood"),
    documents=[
        ("Workshop manuals for the Beetle (search at the Internet Archive)", "https://archive.org/search?query=volkswagen+beetle+workshop+manual"),
        ("Volkswagen Beetle: history and versions", "https://en.wikipedia.org/wiki/Volkswagen_Beetle"),
    ],
    # name, tasks; every one is done
    jobs=[
        ("Goal and planning", ["Decide what it will be, and why", "Check the title and the registration papers", "Set a budget for each job, with a reserve"]),
        ("Identity and originality", ["Write down the chassis, engine and gearbox numbers", "Compare them with the papers", "Ask the maker's archive for the build record"]),
        ("First inspection", ["Photos all around, before anything moves", "Measure the panel gaps", "Map the rust and the old filler", "Compression and leak-down test"]),
        ("Strip-down", ["Photograph every part in place", "Bag and label", "Lift the body off the floor pan"]),
        ("Shell and structure", ["Brace the shell before cutting", "Frame head", "Heater channels, left and right", "Floor pans", "Cavity wax"]),
        ("Bodywork", ["Hang the doors, hood and engine lid, and set the gaps", "Filler, primer and block sanding"]),
        ("Paint", ["Settle the color with a test panel", "Primer, color and clear", "Keep paint for later repairs"]),
        ("Engine", ["Measure the crankcase, crankshaft and cylinders", "Machine work", "Assemble", "First start"]),
        ("Fuel, ignition and exhaust", ["Clean and seal the tank", "Overhaul the carburetor", "Set the timing"]),
        ("Cooling and lubrication", ["All the cooling tin, and the flaps", "Oil cooler and its seals"]),
        ("Clutch, gearbox and final drive", ["Clutch and release bearing", "Gearbox seals and oil"]),
        ("Suspension, steering and wheels", ["Struts and control arms", "Steering box", "Tires", "Alignment"]),
        ("Brakes", ["All hydraulic parts", "Pipes and hoses", "Bleed"]),
        ("Electrics and instruments", ["Map the harness", "Repair the harness", "Radio: a repair of its own"]),
        ("Chrome, trim, glass and rubber", ["Bumpers to the plater", "Windshield and rubbers"]),
        ("Interior", ["Seats", "Headliner", "Carpets"]),
        ("Reassembly", ["Work back through the bags", "Explain every part that is left over"]),
        ("Testing and sorting out", ["Checks before the first drive", "First drive", "Look over everything after the first 500 km"]),
        ("Papers and history file", ["Inspection and registration", "History file"]),
    ],
    entries=[
        entry(0, 0, "It comes home on a trailer", "The engine turns by hand but does not start. Nine years outside, the papers are there, and nobody has tried to repair it: no fresh filler, no surprises under new paint. #beetle #barnfind",
              status="received", minutes=150, km=128400, milestone=True),
        entry(2, 0, "What it will be", "**Restored, not rebuilt.** Everything that can be kept is kept. It gets back the orange it left the factory in, and it is going to be driven.\n\n- €16,500 in all, €3,000 of it kept back\n- One job after the other, and no new one before the last is written up\n- The shell first: if it cannot be saved, the rest is pointless",
              minutes=90, finish=True),
        entry(5, 1, "Numbers and papers", "The chassis number on the tunnel under the rear seat matches the papers. The engine is not the one it left with, but the same type from the same years.\n\nAsked the maker's museum for the build record.", minutes=60),
        entry(30, 1, "The build record is here", "Built in the spring of 1973, delivered in orange with black seats and no extras. So the purple came later, and the orange under the dash is the real one. #beetle", finish=True, minutes=20),
        entry(7, 2, "As found: where the rust is", "Went over every panel with the paint gauge and a small hammer, and marked what we found on the outline.\n\n- Both heater channels rusted through\n- Left floor pan open at the front\n- Frame head soft on the left\n- An old patch under 6 mm of filler at the right rear\n\n#rust", status="diagnosing", minutes=210, tools=["Paint thickness gauge"]),
        entry(8, 2, "Compression before anything comes off", "Turned the engine with an external battery. Cylinder 3 is clearly down, and a little oil in the bore brings it back up: rings, not valves.", minutes=75, finish=True, tools=["Compression tester"]),
        entry(14, 3, "Bumpers, lights and fenders off", "Every bolt soaked for two days and heated where it did not move. Two of the twenty fender bolts broke. Bags 1 to 6.", status="in_repair", minutes=420),
        entry(21, 3, "Engine out", "Four nuts, the cables, the fuel line, and it rolls out on the jack. Seventeen photos of the cables and hoses before the first one came off. Bags 7 to 9.", minutes=240),
        entry(33, 3, "Body off the floor pan", "Five people and a lot of counting. The body went up as one piece and now stands on a frame made for it. Bags 10 to 14. From here on everything can be reached. #beetle", minutes=480, milestone=True, finish=True),
        entry(52, 4, "Frame head replaced", "Measured the distance between the axle mounts four times before cutting: 0.5 mm off after welding, which is less than the tape can really tell.\n\nOld frame head kept as a pattern. #welding", minutes=960, tools=["MIG welder"],
              parts=[part("Frame head", "Floor pan, front", "Rusted through at the left", "reproduction")]),
        entry(74, 4, "Left heater channel", "The shell was braced across the door openings first: without the channel nothing holds the front and the rear together. Cut in three parts, each one welded in before the next was cut out.", minutes=1260, tools=["MIG welder"],
              parts=[part("Heater channel, left", "Left sill", "Original, rusted through", "reproduction"), part("Repair panel, inner sill", "Left sill, front", "", "reproduction")]),
        entry(96, 4, "Right heater channel", "Faster than the left one, now that we know the order. The old patch at the right rear is gone too, with the 6 mm of filler on it.", minutes=1020, tools=["MIG welder"],
              parts=[part("Heater channel, right", "Right sill", "Original, rusted through", "reproduction"), part("Rear quarter, lower part", "Right rear", "Patch and filler", "nos")]),
        entry(118, 4, "Floor pans", "Left one new, right one patched: only the battery corner was gone. The right one keeps its factory stampings that way.", minutes=780, tools=["MIG welder"],
              parts=[part("Floor pan half, left", "Left", "Rusted open at the front", "reproduction")], used=[("Sheet steel, 1.0 mm", 1, "Battery corner, right")]),
        entry(131, 4, "Trial fit, then the last weld", "Body back on the pan with all its bolts, doors hung, gaps looked at, and only then the last seams closed. What was welded is marked on the outline. #welding", minutes=540, milestone=True, tools=["MIG welder"]),
        entry(139, 4, "Wax in every cavity", "Seam sealer first, two days to dry, then wax into the channels, the pillars and the frame head until it came out of the drain holes. Holes cleared again the next day.", minutes=300, finish=True, used=[("Cavity wax", 3, "Channels, pillars, frame head")]),
        entry(162, 5, "Gaps set", "Doors first, to the fixed rear quarter; then the front fenders to the doors. The hinges needed two shims on the left and none on the right, as they came off (bag 5).", minutes=600,
              parts=[part("Fender, rear right", "Right rear", "Dented, filled twice", "reproduction"), part("Running board, pair", "Left and right", "Rusted", "reproduction", quantity=2)]),
        entry(188, 5, "Blocked, and blocked again", "Three rounds of primer and long-board sanding. Filler only on the roof and the left door, never more than 1 mm.", minutes=1140, finish=True),
        entry(201, 6, "The color", "Sprayed three test panels and laid them next to the paint under the dashboard: outside, in the morning and at noon. The second one is it. The mix is in the history file.", minutes=120),
        entry(214, 6, "Orange again", "Booth rented for a day. 21 °C, 48% humidity.\n\n| Coat | Coats | Between them |\n|---|---|---|\n| Epoxy primer | 1 | 60 min |\n| Color | 3 | 15 min |\n| Clear, two-component | 2 | 20 min |\n\nWith an air-fed mask: the hardener is nothing to breathe. Half a liter of color kept, cabinet 2. #paint #beetle", minutes=660, milestone=True, finish=True),
        entry(226, 7, "Engine apart", "Every part marked with its cylinder and direction. The end float of the crankshaft was 0.21 mm: worn, but the case is sound. Cylinder 3 has a broken top ring.", minutes=360, tools=["Engine stand", "Dial gauge with magnetic stand"]),
        entry(262, 7, "Back from the machine shop", "Crankshaft polished and still standard size, case cleaned and checked for cracks, both heads with new guides and seats cut.", minutes=60),
        entry(276, 7, "Closed up", "New cylinders and pistons. Three shims behind the flywheel bring the end float to 0.10 mm. Every nut at its torque, in the order of the manual, and the numbers in Readings.", minutes=720, tools=["Engine stand", "Torque wrench, 20 to 200 N·m", "Dial gauge with magnetic stand"],
              parts=[part("Cylinder and piston set", "Cylinders 1 to 4", "Broken top ring on 3", "new", "85.5 mm"), part("Main bearing set", "Crankcase", "Worn", "new"), part("Seal behind the flywheel", "Crankshaft", "Hard, leaking", "new")]),
        entry(318, 7, "It runs", "On the stand, with a fire extinguisher next to it. Oil pressure within four seconds on the starter, then it caught on the second try. Twenty minutes at 2,000 rpm, oil out, new oil in. #beetle", minutes=300, milestone=True, finish=True, used=[("Engine oil, 15W-40 mineral", 5, "Running in, two fills")]),
        entry(289, 8, "Tank, carburetor, distributor", "Tank boiled out and lined. Carburetor apart, cleaned, new seals, throttle shaft without play. New points, cap and leads.", minutes=540,
              parts=[part("Carburetor gasket kit", "34 PICT-3", "Hard and shrunk", "new"), part("Points and condenser", "Distributor", "Burnt", "new"), part("Ignition lead set", "", "Cracked", "new")],
              used=[("Spark plug W 8 AC", 4, "Cylinders 1 to 4"), ("Fuel hose, braided, 5 mm", 2, "Tank to pump to carburetor")]),
        entry(319, 8, "Timing set", "With the strobe on the running engine, after an hour of warming up and cooling down. The idle is steady at 850 rpm.", minutes=60, finish=True, tools=["Strobe light", "Multimeter"]),
        entry(296, 9, "All the tin is back", "Someone had left out the two small pieces under the cylinders and the thermostat with its flaps. An air-cooled engine needs them: without the flaps it never warms up evenly, without the tin it gets too hot.", minutes=240, finish=True,
              parts=[part("Thermostat", "Under the right cylinders", "Was missing", "used"), part("Deflector plate, lower, pair", "Under the cylinders", "Were missing", "used", quantity=2), part("Oil cooler seals", "Oil cooler", "Hard", "new", quantity=2)]),
        entry(304, 10, "Clutch and gearbox", "The gearbox was quiet before, so it stays closed: new seals, new oil, and the magnet on the drain plug had only fine dust on it.", minutes=300, finish=True,
              parts=[part("Clutch kit", "Flywheel", "Worn to the rivets", "new", "200 mm"), part("Main shaft seal", "Gearbox", "Leaking", "new")]),
        entry(338, 11, "Front axle and steering", "Struts, control arm bushings and ball joints new. The steering box had play in the middle only: adjusted, and now it is gone without getting tight at the ends.", minutes=660, tools=["Torque wrench, 20 to 200 N·m"],
              parts=[part("Strut insert, pair", "Front", "No damping left", "new", quantity=2), part("Ball joint, pair", "Front", "Play", "new", quantity=2), part("Control arm bushing set", "Front", "Cracked", "new")]),
        entry(352, 11, "Wheels and tires", "The old tires had a good tread and a date code from 2006. New ones in the original size, 155 R 15, and the rims painted silver as they were.", minutes=180, finish=True,
              parts=[part("Tire", "All four and the spare", "Date code 2006", "new", "155 R 15", 5)]),
        entry(349, 12, "New brakes, all of them", "Nothing in there was worth saving. The drums are round and within their limit, so they were only cleaned: wet, because old linings can hold asbestos.", minutes=840,
              parts=[part("Master cylinder, two circuits", "Behind the pedals", "Seized", "new"), part("Wheel cylinder", "All four wheels", "Seized or leaking", "new", quantity=4), part("Brake shoe set", "Front and rear", "Soaked with fluid", "new", quantity=2), part("Brake pipe set, copper nickel", "", "Rusted", "new"), part("Brake hose", "", "Cracked", "new", quantity=4)]),
        entry(356, 12, "Bled", "Right rear, left rear, right front, left front, two rounds. The pedal is firm and does not sink in a minute.", minutes=90, finish=True, used=[("Brake fluid, DOT 4", 1, "Whole system")]),
        entry(372, 13, "Harness back in", "Forty-six wires labeled before it came out made this a quiet weekend. Three sections replaced where someone had twisted wires together, same colors, same thickness, crimped and not soldered. New ground strap from gearbox to body.", minutes=780, tools=["Multimeter"],
              used=[("Contact cleaner", 150, "Fuse box and every plug")]),
        entry(388, 13, "Everything lights up", "All lights, wipers, horn and the fuel gauge work. It charges at 13.9 V with the lights on. The radio is on the bench as a repair of its own, linked to this car. #carradio", minutes=150, finish=True, tools=["Multimeter"]),
        entry(128, 14, "Bumpers to the plater", "Two bumpers, the headlight rings and the window trim, each photographed from both sides. Ten weeks, they say.", minutes=60),
        entry(206, 14, "The chrome is back", "Eleven weeks, and worth it. One headlight ring was too thin to plate again and was replaced.", minutes=40, parts=[part("Headlight ring", "Right", "Too thin to plate again", "used")]),
        entry(444, 14, "Glass and rubber", "The windshield is the original one: its date code fits the car. New rubber, a string around the edge, and the two of us had it in on the third try.", minutes=360, finish=True,
              parts=[part("Window rubber set", "All windows", "Hard and cracked", "reproduction"), part("Door seal", "Left and right", "Flat", "reproduction", quantity=2)]),
        entry(431, 15, "Seats and headliner", "The upholsterer took the old covers as a pattern and kept the frames and springs. The headliner went in before the windows, which is the only order that works: ask how we know.", minutes=420, finish=True,
              parts=[part("Seat cover set, black", "Front and rear", "Torn", "reproduction"), part("Headliner", "", "Hanging down", "reproduction"), part("Carpet set", "", "Rotten", "reproduction")]),
        entry(470, 16, "Body and pan together for good", "New seal between body and pan, all bolts at their torque, and the engine back in the same evening. #beetle", minutes=900, milestone=True, used=[("Nut, M8, zinc plated", 24, "Fenders and running boards")]),
        entry(520, 16, "The bags are empty", "Fourteen bags, and every one is back on the car, but for the tow bar, which stays off: it was added later and tore the rear panel. Nothing is left over that we cannot explain.", minutes=1500, finish=True),
        entry(531, 17, "First drive", "Around the block, then around the village. Brakes straight, steering light, no smell of fuel. Home after 4 km with a grin. #beetle", status="testing", minutes=90, km=128404, milestone=True),
        entry(566, 17, "After the first 500 km", "- Front brakes adjusted again: it pulled to the left\n- One valve cover wept: new gasket\n- Everything tightened again, nothing had moved much\n- Plugs light brown on all four", minutes=210, km=128911, finish=True),
        entry(588, 18, "Inspected and registered", "Passed at the first try. The inspector looked longest at the welds, and then asked for the photos.", minutes=180, km=129020),
        entry(759, 18, "Done", "A summer of driving, nothing that needed more than a screwdriver. The history file has the receipts, the paint mix and the photos of every repair.", status="done", minutes=120, km=131250, milestone=True, finish=True),
    ],
    # number, name, origin, side, bolts, fasteners, stored, verdict, note, job, day off, day on ("" left off: why)
    bags=[
        (1, "Front bumper and brackets", "Front end", "front", 8, "M8×25", "Shelf 1", "refurbish", "To the plater", 3, 14, 498),
        (2, "Rear bumper and brackets", "Rear end", "rear", 8, "M8×25", "Shelf 1", "refurbish", "To the plater", 3, 14, 498),
        (3, "Headlights", "Front fenders", "", 6, "M5×16", "Box A", "reuse", "Reflectors are still good", 3, 14, 505),
        (4, "Front fenders", "Body", "front", 20, "M8×20 with large washers", "Loft", "refurbish", "Two bolts broke, threads cut again", 3, 14, 486),
        (5, "Door hinges, left", "A pillar", "left", 6, "M8 countersunk, 2 shims", "Box A", "reuse", "The two shims go behind the upper hinge", 3, 15, 162),
        (6, "Tail lights", "Rear fenders", "rear", 6, "M5×20", "Box A", "reuse", "New seals", 3, 15, 505),
        (7, "Engine mounting nuts", "Gearbox flange", "rear", 4, "M10", "Box B", "replace", "", 3, 21, 470),
        (8, "Cooling tin", "Around the engine", "rear", 31, "M6×10, slotted", "Box C", "refurbish", "Two lower pieces missing", 3, 21, 296),
        (9, "Accelerator and clutch cables", "Tunnel", "", 2, "", "Box B", "replace", "", 3, 21, 474),
        (10, "Body bolts", "Floor pan, all around", "", 32, "M8×30 and M10×40", "Box D", "replace", "Long ones at the rear cross member", 3, 33, 470),
        (11, "Seat rails", "Floor pan", "", 8, "M8×16", "Box D", "reuse", "", 3, 33, 512),
        (12, "Steering column", "Dashboard", "left", 4, "M8, shear bolts", "Shelf 2", "reuse", "New shear bolts needed", 3, 33, 478),
        (13, "Pedal cluster", "Tunnel, front", "left", 3, "M10×35", "Shelf 2", "refurbish", "Worn bushing at the clutch pedal", 3, 33, 476),
        (14, "Tow bar", "Rear frame horns", "rear", 6, "M12×40", "Loft", "", "Not from the factory", 3, 33, "Added later, and it tore the rear panel"),
    ],
    # shop, contact, work, sent day, promised day, back day, job, cost in cents, [(name, quantity, bag number)]
    sent=[
        ("Chrome plater", "", "Strip, copper, nickel and chrome", 128, 198, 206, 14, 148_000, [("Front bumper", 1, 1), ("Rear bumper", 1, 2), ("Headlight rings", 2, None), ("Window trim", 6, None)]),
        ("Machine shop", "", "Crankcase cleaned and checked, crankshaft polished, heads with new guides and seats", 228, 256, 262, 7, 92_000, [("Crankcase", 1, None), ("Crankshaft", 1, None), ("Cylinder heads", 2, None)]),
        ("Upholsterer", "", "New covers after the old ones, springs repaired", 360, 410, 425, 15, 118_000, [("Front seats", 2, None), ("Rear bench", 1, None)]),
    ],
    # kind, what, from, day, cents, job
    costs=[
        ("item", "The car, with its papers", "", 0, 210_000, 0), ("shipping", "Trailer for a day", "Trailer rental", 0, 6_500, 0),
        ("part", "Heater channels, frame head, floor pan", "Body panel supplier", 45, 118_000, 4), ("material", "Welding wire and gas", "Metal dealer", 50, 14_500, 4),
        ("part", "Rear fender and running boards", "Body panel supplier", 150, 39_000, 5), ("material", "Epoxy, color, clear, hardener", "Paint supplier", 205, 86_000, 6), ("tool_hire", "Paint booth, one day", "Paint shop", 214, 32_000, 6),
        ("part", "Cylinders, pistons, bearings, seals", "Engine parts supplier", 240, 74_000, 7), ("part", "Carburetor kit, ignition parts", "Parts counter", 285, 16_800, 8), ("part", "Clutch kit and seals", "Parts counter", 300, 21_000, 10),
        ("part", "Struts, ball joints, bushings", "Parts counter", 330, 38_500, 11), ("part", "Five tires", "Tire dealer", 352, 46_000, 11), ("part", "All brake parts", "Parts counter", 340, 51_200, 12),
        ("part", "Window rubbers, seals", "Rubber supplier", 395, 24_500, 14), ("part", "Headliner and carpets", "Upholstery supplier", 420, 28_000, 15), ("other", "Inspection and registration", "", 588, 18_500, 18),
    ],
    # component, mark, year, how one can tell, bag number
    originality=[
        ("Body shell", "restored", 1973, "Chassis number on the tunnel, factory stampings in the right floor pan", None),
        ("Heater channels and frame head", "nb", None, "Welded in during this restoration, marked on the outline", None),
        ("Floor pan, left half", "nb", None, "Reproduction, without the factory stamping", None),
        ("Front fenders", "restored", 1973, "Maker's mark on the inside edge", 4),
        ("Rear right fender", "nb", None, "Reproduction", None),
        ("Engine", "modified", 1973, "The same type from the same years, but not the number in the build record", None),
        ("Windshield", "original", 1973, "Date code in the corner", None),
        ("Paint", "nb", None, "The factory color, matched to the paint under the dashboard", None),
        ("Seat frames and springs", "original", 1973, "", None),
        ("Seat covers", "nb", None, "Made after the old ones", None),
        ("Plates at the jacking points", "cs", None, "Never there before: the sill had been crushed by a jack", None),
    ],
    # name, job, note, day before, day after, tool, [(place, label, unit, min, max, before, after, note)]
    readings=[
        ("Compression", 2, "Before: on an external battery, cold engine. After: warm, plugs out, throttle open.", 8, 566, "Compression tester", [
            (f"Cylinder {n}", "Compression, dry", "bar", None, None, b, a, note) for n, b, a, note in ((1, "6.9", "9.1", ""), (2, "7.1", "9.2", ""), (3, "3.8", "9.0", "8.2 with a little oil: rings"), (4, "6.8", "9.1", ""))]),
        ("Paint thickness", 2, "Much more on one panel is filler.", 7, 226, "Paint thickness gauge", [
            (p, "Thickest", "µm", None, None, b, a, note) for p, b, a, note in (("Hood", "210", "190", ""), ("Roof", "180", "205", ""), ("Left door", "340", "230", ""), ("Right door", "260", "195", ""), ("Rear right fender", "> 2,000", "185", "Filler, 6 mm in the worst spot; panel replaced"), ("Rear left fender", "240", "190", ""))]),
        ("Panel gaps", 5, "Measured at both ends, before it came apart and before the paint.", 7, 162, "", [
            ("Driver's door, front", "At the top", "mm", 3, 6, "3.5", "4.5", ""), ("Driver's door, front", "At the bottom", "mm", 3, 6, "8.0", "4.5", "The sill had sunk"), ("Driver's door, rear", "At the top", "mm", 3, 6, "5.0", "4.0", ""),
            ("Passenger's door, front", "At the top", "mm", 3, 6, "4.0", "4.5", ""), ("Passenger's door, front", "At the bottom", "mm", 3, 6, "6.5", "5.0", ""), ("Hood, left", "Front", "mm", 3, 6, "4.0", "4.5", ""), ("Hood, right", "Front", "mm", 3, 6, "5.5", "4.5", "")]),
        ("Engine build: crankshaft", 7, "With the gasket and the seal plate in place.", 226, 276, "Dial gauge with magnetic stand", [
            ("", "Thrust clearance (end float)", "mm", 0.07, 0.13, "0.21", "0.10", "Three shims"), ("", "Runout at the middle journal", "mm", None, 0.02, "0.01", "0.01", "")]),
        ("Engine build: closing up", 7, "Cold engine.", None, 276, "", [
            ("", "Valve clearance, intake", "mm", None, None, "", "0.15", ""), ("", "Valve clearance, exhaust", "mm", None, None, "", "0.15", "")]),
        ("Starting and charging", 13, "12 V, negative to ground.", None, 388, "Multimeter", [
            ("", "Battery at rest", "V", 12.4, None, "", "12.7", ""), ("", "Battery while starting", "V", 9.6, None, "", "10.8", ""), ("", "Charging at 2,500 rpm, lights on", "V", 13.5, 14.5, "", "13.9", ""), ("", "Voltage drop on the ground side", "V", None, 0.2, "", "0.08", "New strap from gearbox to body"), ("", "Current with everything off", "mA", None, 30, "", "4", "")]),
        ("Wheel alignment", 11, "As it is driven, full tank, tires at their pressure.", 531, 566, "", [
            ("Front left", "Camber", "°", None, None, "1.6", "1.0", ""), ("Front right", "Camber", "°", None, None, "0.7", "1.0", ""), ("Front", "Toe", "mm", None, None, "5.5", "2.0", "")]),
    ],
    # name, job, day finished (None: open), [(section, [(text, result, value, note)])]
    checklists=[
        ("What works, before taking it apart", 2, 7, [
            ("Lights", [("Low and high beam", "fail", "", "Right one out"), ("Brake lights", "fail", "", "Switch seized"), ("Turn signals and hazard lights", "pass", "", "")]),
            ("Instruments", [("Speedometer and odometer", "pass", "", "With a drill on the cable"), ("Fuel gauge", "fail", "", "Needle does not move")]),
            ("Motors and switches", [("Wipers, every speed, and washer", "pass", "", "One speed slow"), ("Horn", "pass", "", ""), ("Radio and antenna", "fail", "", "Dead, a repair of its own")]),
            ("Mechanical", [("Starts cold", "fail", "", "Turns, no fuel"), ("Brakes and parking brake", "fail", "", "Pedal goes to the floor"), ("Steering without play", "fail", "", "30 mm at the rim")]),
        ]),
        ("Before the first drive", 17, 530, [
            ("Brakes", [("Pedal firm, does not sink in a minute", "pass", "", ""), ("No leaks under pressure", "pass", "", ""), ("Parking brake holds on a slope", "pass", "", ""), ("Stops straight at walking pace", "pass", "", "")]),
            ("Steering and suspension", [("Ball joints and tie rods tight, cotter pins in", "pass", "", ""), ("Full lock left and right touches nothing", "pass", "", "")]),
            ("Wheels and tires", [("Wheel bolts at their torque", "pass", "130 N·m", ""), ("Tires not too old, right pressure", "pass", "", "")]),
            ("Lights and sight", [("Low and high beam, aimed", "pass", "", ""), ("Brake lights and turn signals", "pass", "", ""), ("Wipers and washer", "fail", "", "Washer hose was off; fixed on the spot")]),
            ("Engine and drivetrain", [("No leaks: oil, fuel", "pass", "", ""), ("Throttle returns by itself", "pass", "", ""), ("Oil pressure and charging", "pass", "13.9 V", "")]),
            ("To be allowed", [("Insured and registered, or off the public road", "pass", "", "Temporary plates"), ("Someone knows where you are", "pass", "", "")]),
        ]),
    ],
    needs=[], help="",
)

HONDA = _N(
    key="honda", kind="device", field="vehicle", name="Honda CB750 Four", brand="Honda", model="CB750 Four", year=1973,
    vehicle_type="motorcycle", unit="km", generation="K2", engine_code="CB750E", ended=3, lasts=230, status="waiting_parts", outcome=None,
    service="Carburetor overhaul and synchronizing", budget=480_000,
    notes="Original paint and chrome, and both are good: this one is kept as it is. What it needs is under the surface: seals, carburetors, electrics, and its instruments." + MADE_UP,
    symptom="Runs on three cylinders below 2,500 rpm, leaks oil, and the speedometer needle swings.", cause="", fix="",
    identity=dict(plate="DEMO 750", vin="CB750 DEMO 0004", engine_no="CB750E DEMO 0005", gearbox_no="", body_no="", other=""),
    documents=[
        ("Service manuals for the CB750 (search at the Internet Archive)", "https://archive.org/search?query=honda+cb750+service+manual"),
        ("Honda CB750: history and versions", "https://en.wikipedia.org/wiki/Honda_CB750"),
    ],
    # name, tasks, status, how many are done
    jobs=[
        ("Goal and planning", ["Decide what it will be, and why", "Set a budget"], "done", 2),
        ("Identity and originality", ["Write down the frame and engine numbers", "Find out which parts belong to this year"], "done", 2),
        ("First inspection", ["Photos of every side", "Compression test", "Look inside the tank"], "done", 3),
        ("Engine", ["Top end seals", "Cam chain and tensioner", "Valve clearance"], "done", 3),
        ("Fuel, ignition and exhaust", ["Overhaul the carburetors", "Synchronize them", "Points, coils, caps and plugs", "Cylinder 3 at idle"], "in_progress", 3),
        ("Paint and decals", [], "not_needed", 0),
        ("Forks, shocks and wheels", ["New fork seals and oil", "Spokes and bearings", "Tires"], "done", 3),
        ("Brakes", ["Front caliper", "New hose", "Rear shoes", "Brake light switch at the rear"], "in_progress", 3),
        ("Electrics and instruments", ["Clean every plug and ground", "Charging", "Speedometer and tachometer"], "waiting", 2),
        ("Testing and sorting out", ["Checks before the first ride", "First ride"], "todo", 0),
    ],
    entries=[
        entry(0, 0, "Kept, not restored", "The paint is the one it left the factory with, and so is the chrome. New paint would take away what makes it worth keeping. So: clean, measure, repair, and leave the surface alone. #honda #cb750", status="received", minutes=60, km=41870, milestone=True, finish=True),
        entry(1, 1, "Numbers", "Frame and engine numbers fit the year and each other. The seat is a later one; everything else belongs to it.", minutes=45, finish=True),
        entry(3, 2, "As found", "All four pipes are there, and they are the early ones. Oil at the cylinder head, the front caliper drags, the needle of the speedometer swings by 20 km/h. What we found is marked on the outline. #cb750", status="diagnosing", minutes=150),
        entry(4, 2, "Compression is good on all four", "So the bottom end stays closed. The oil comes from the head cover and the tachometer drive, not from the gasket.", minutes=60, finish=True, tools=["Compression tester"]),
        entry(28, 3, "Head cover off, seals, cam chain", "Every rubber plug under the cover was as hard as glass. New ones, new tensioner blade, and the chain still has a good half of its range left.", status="in_repair", minutes=480, tools=["Torque wrench, 20 to 200 N·m"],
              parts=[part("Head cover gasket and plug set", "Cylinder head", "Hard, leaking", "new"), part("Cam chain tensioner blade", "Cylinders", "Grooved", "nos"), part("Tachometer drive seal", "Head cover", "Leaking", "new")]),
        entry(35, 3, "Valves set", "Cold engine, before breakfast. Three of the eight were too tight. Values in Readings.", minutes=90, finish=True),
        entry(52, 4, "Carburetors apart", "Green varnish in all four, and the idle jet of number 3 was closed completely. Cleaned twice, jets checked with pin gauges, floats set to the same height. #carburetors", minutes=420,
              parts=[part("Carburetor seal kit", "Carburetors 1 to 4", "Shrunk", "new", quantity=4), part("Float needle and seat", "Carburetor 3", "Worn", "new")], used=[("Contact cleaner", 200, "Idle circuits")]),
        entry(58, 4, "Synchronized", "All four within 3 mbar at idle. New plugs, and points set for both pairs.", minutes=120, tools=["Vacuum gauges, set of four", "Strobe light"], used=[("Spark plug D8EA", 4, "Cylinders 1 to 4")]),
        entry(64, 4, "Cylinder 3 is still cold at idle", "Above 2,500 rpm it joins in. Carburetor 3 swapped with 2: the fault stays at cylinder 3, so it is not the carburetor. Coil swapped: the same. Asked on a09f. #cb750", status="diagnosing", minutes=150, tools=["Multimeter"]),
        entry(96, 6, "Forks", "New seals, 220 ml a leg, both tubes straight to 0.05 mm.", status="in_repair", minutes=240, parts=[part("Fork seal", "Both legs", "Leaking", "new", quantity=2)]),
        entry(110, 6, "Spokes, bearings, tires", "Four loose spokes at the rear. New tires, the old ones were from 2009.", minutes=300, finish=True, parts=[part("Wheel bearing set", "Front and rear", "Rough", "new"), part("Tire set", "Front and rear", "Date code 2009", "new")]),
        entry(131, 7, "Front caliper", "The piston had rust at the edge of the seal and did not go back. New piston and seal, the arm greased, new hose. Bled until the lever was hard.", minutes=210,
              parts=[part("Caliper piston and seal", "Front", "Rusted, stuck", "new"), part("Brake hose, front", "", "From 1973", "reproduction")], used=[("Brake fluid, DOT 4", 0.5, "Front brake")]),
        entry(150, 8, "Every plug cleaned", "Opened, cleaned and closed again one after the other, and the ground under the tank sanded bright. Charging went from 12.9 to 14.1 V.", minutes=270, tools=["Multimeter"], used=[("Contact cleaner", 100, "All plugs")]),
        entry(188, None, "Engine and tank, cleaned only", "Soap, a soft brush and an afternoon. The cases were never painted, the tank never was either: that is the gold from 1973. #honda #cb750", minutes=360, milestone=True),
        entry(214, 8, "Instruments sent away", "Both go to a specialist: new bearings for the speedometer, the faces stay as they are, and the odometer keeps what it shows, 41,870 km.", status="waiting_parts", minutes=30),
        entry(228, 7, "Brake light switch at the rear", "Broken inside. It is on the shopping list, and until it comes only the front lever works the light.", minutes=30),
    ],
    bags=[
        (1, "Side covers", "Frame", "", 0, "", "Shelf 4", "reuse", "Original paint: wrapped in felt", 2, 3, None),
        (2, "Speedometer and tachometer", "Fork bridge", "front", 4, "M6 cap nuts, rubber washers", "Box H", "refurbish", "", 8, 214, None),
        (3, "Tank and its rubbers", "Frame", "", 1, "M8×30", "Shelf 4", "reuse", "Empty, open and dry", 4, 52, 188),
        (4, "Seat", "Frame", "", 2, "Hinge pins", "Loft", "reuse", "A later one", 2, 3, None),
        (5, "Rear brake light switch", "Right side of the frame", "right", 1, "M10 nut and spring", "Box H", "replace", "Broken inside", 7, 228, None),
    ],
    sent=[("Instrument specialist", "", "New bearings for both, glass cleaned, faces kept as they are", 214, 320, None, 8, None, [("Speedometer", 1, 2), ("Tachometer", 1, None)])],
    costs=[
        ("part", "Seals, tensioner blade", "Motorcycle parts", 20, 14_900, 3), ("part", "Carburetor kits", "Motorcycle parts", 45, 12_400, 4), ("part", "Fork seals, bearings", "Motorcycle parts", 90, 9_800, 6),
        ("part", "Tires", "Tire dealer", 108, 21_500, 6), ("part", "Caliper piston, hose", "Motorcycle parts", 125, 8_700, 7),
    ],
    originality=[
        ("Paint of the tank and side covers", "original", 1973, "No edges under the emblems, the same thickness all over", 1),
        ("Exhaust, four pipes", "original", 1973, "Numbers stamped on the mufflers", None),
        ("Seat", "modified", None, "A later one; the original is being looked for", 4),
        ("Brake hose, front", "nb", None, "Reproduction", None),
        ("Engine cases", "original", 1973, "Never painted", None),
    ],
    readings=[
        ("Compression", 2, "Warm engine, all plugs out, throttle open.", 4, None, "Compression tester", [(f"Cylinder {n}", "Compression, dry", "bar", None, None, v, "", "") for n, v in ((1, "11.2"), (2, "11.0"), (3, "10.9"), (4, "11.3"))]),
        ("Valve clearance", 3, "Cold engine. Before and after setting them.", 35, 35, "", [
            (f"Cylinder {n} {which}", "Clearance", "mm", None, None, b, a, "") for n, which, b, a in (
                (1, "intake", "0.05", "0.05"), (1, "exhaust", "0.05", "0.08"), (2, "intake", "0.02", "0.05"), (2, "exhaust", "0.08", "0.08"), (3, "intake", "0.05", "0.05"), (3, "exhaust", "0.04", "0.08"), (4, "intake", "0.06", "0.05"), (4, "exhaust", "0.08", "0.08"))]),
        ("Carburetors", 4, "All four the same.", 52, 58, "Vacuum gauges, set of four", [
            (f"Carburetor {n}", label, unit, None, None, b, a, note) for n, rows in ((1, ("24.5", "26.0", "188", "204", "")), (2, ("26.0", "26.0", "192", "205", "")), (3, ("27.5", "26.0", "160", "203", "Idle jet was closed")), (4, ("25.0", "26.0", "195", "206", "")))
            for label, unit, b, a, note in (("Float height", "mm", rows[0], rows[1], ""), ("Vacuum at idle, synchronized", "mbar", rows[2], rows[3], rows[4]))]),
        ("Starting and charging", 8, "12 V, negative to ground.", 4, 150, "Multimeter", [
            ("", "Battery at rest", "V", 12.4, None, "12.5", "12.7", ""), ("", "Charging at 5,000 rpm, lights on", "V", 13.5, 14.8, "12.9", "14.1", "Plugs and grounds cleaned"), ("", "Voltage drop on the ground side", "V", None, 0.2, "0.7", "0.05", "")]),
    ],
    checklists=[
        ("Before the first ride", 9, None, [
            ("Brakes", [("Front lever firm, does not reach the grip", "pass", "", ""), ("Rear pedal", "pass", "", ""), ("No leaks, fluid at its level", "pass", "", "")]),
            ("Wheels and tires", [("Tires not too old, right pressure and direction", "pass", "", ""), ("Spokes tight", "pass", "", "")]),
            ("Engine and drive", [("No leaks: oil, fuel", "", "", ""), ("Throttle snaps shut, also at full lock", "", "", ""), ("Chain tension at its tightest point", "", "", "")]),
            ("Lights", [("Headlight aimed", "", "", ""), ("Brake light from both brakes", "fail", "", "Rear switch broken, on the shopping list"), ("Kill switch stops the engine", "", "", "")]),
        ]),
    ],
    # part from stock, how many, what for
    needs=[("Rear brake light switch", 1, "The old one is broken inside")],
    help="Cylinder 3 stays cold at idle and joins in above 2,500 rpm. Compression is good, the valves are set, and the fault stays there when I swap the carburetors or the coils. Where would you look next?",
)

RADIO = _N(
    key="radio", kind="device", field="electronics", name="Blaupunkt Frankfurt car radio", brand="Blaupunkt", model="Frankfurt", year=1973,
    vehicle_type=None, unit=None, generation="", engine_code="", ended=370, lasts=40, status="done", outcome="fixed",
    service="Car radio repair", budget=None,
    notes="The radio that came with the Beetle. It goes back into the dash as it was, without a modern board inside." + MADE_UP,
    symptom="Dead: no light, no sound, and it blows its fuse.", cause="Output transistor shorted, and the big capacitor behind it dried out.",
    fix="Output pair and all electrolytic capacitors replaced, push buttons cleaned and greased.",
    identity=None, documents=[("Blaupunkt Frankfurt at the Radiomuseum (search)", "https://www.radiomuseum.org/dsp_searchmodel.cfm")],
    jobs=[],
    entries=[
        entry(0, None, "Out of the dash", "Two nuts behind the knobs, the antenna and one plug. It blows its fuse on the bench supply at once: 4 A at 2 V. #carradio", status="received", minutes=40, tools=["Multimeter"]),
        entry(3, None, "Output stage shorted", "One of the two output transistors is a piece of wire. The big capacitor behind it has 40 µF left of 470.", status="diagnosing", minutes=75, tools=["Multimeter"]),
        entry(17, None, "New output pair, new capacitors", "A matched pair of the same type, with new mica washers and paste. All the electrolytic capacitors while it was open: most of them read half of what they should.", status="in_repair", minutes=150, tools=["Soldering station"],
              parts=[part("AD161/AD162 transistor pair", "Output stage", "One shorted", "nos"), part("Electrolytic capacitor set", "Main board", "Dried out", "new")]),
        entry(30, None, "Six hours on the bench", "13.8 V, 0.4 A at a normal volume, and the station stays where it is. FM from wall to wall, AM as quiet as one can expect in this house.", status="testing", minutes=60, tools=["Multimeter"]),
        entry(39, None, "Back into the car", "It plays in the Beetle, through the old speaker in the dash. #carradio", status="done", minutes=45, milestone=True),
    ],
    bags=[], sent=[], costs=[("part", "Transistor pair", "Electronics dealer", 10, 1_850, None)], originality=[],
    readings=[("On the bench supply", None, "13.8 V, 4 Ω load, normal volume.", 3, 30, "Multimeter", [
        ("", "Current at normal volume", "A", None, 1, "", "0.4", "Blew its fuse before"), ("", "Idle voltage at the middle point", "V", 6, 8, "0.3", "7.1", "")])],
    checklists=[], needs=[], help="",
)

ITEMS = [BEETLE, RADIO, HONDA]
PIECES = [("radio", "beetle")]  # an item that is a part of a vehicle
