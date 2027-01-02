#!/usr/bin/env python3
"""
Fill a workshop's inventory with realistic demo data: a hobbyist's vintage
electronics bench, about a year of activity. Development databases only.

    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --remove
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --owners
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --log
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --parts-used
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --documents
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --tools-used
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --projects
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --parts-needed
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --services
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --outcomes
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --parts
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --jobs
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --readings

- six services the workshop offers (restoration, repairs, calibration, valve
  testing), with the demo repairs done under them;
- how each finished repair ended, with its symptom, cause and fix;
- the parts' uses linked to the devices they went into (and to the logbook
  entry nearest in time, which then lists them);
- what each part is (unit, type number, equivalents, where it is kept, the
  least to keep), and what every entry took out and fitted, and where; shown to
  visitors;
- jobs with tasks on four bigger repairs, their entries with the time they
  took, and what was paid for them besides parts (a budget on two);
- what was measured on them before and after, and their checklists, finished and open;
- document links (search pages for manuals and datasheets, never made-up files);
- maker parts and six Arduino-style projects (build status, logbooks with
  wiring and serial output as code, parts and tools used, bills of materials
  that leave something on the shopping list);
- the tools used in logbook entries, by what each entry says (a scope for a
  soak test, the valve tester for valves...);
- a logbook per device (one dated entry per repair step up to its status,
  plus notes) and maintenance notes on some tools;
- 32 devices (being repaired or restored, with a status and notes); about
  two in three belong to someone else (owner, address, contact: invented,
  with reserved example phone numbers and example.org addresses), the rest
  are the workshop's own collection;
- photos on some logbook entries come separately too (seed-photos
  -log-manifest) and are removed before --log or --remove;
  22 tools and instruments, 68 parts with a consistent stock history;
- dates spread over the last 11 months (the workshop's creation date is moved
  back to the start, so the history makes sense);
- everything is created by the workshop's owner; no extra members. Photos are
  added separately (services/api/cmd/seed-photos) and removed before --remove.

Demo rows carry an invisible mark (their created_at microseconds are 424242),
so --remove deletes exactly what this script added and nothing on screen says
"demo". Reads DATABASE_URL from .env.
"""

import argparse
import os
import random
import re
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

import psycopg

ROOT = Path(__file__).resolve().parent.parent
MARK_US = 424242  # microseconds of every demo created_at: invisible, but findable

DEVICES = [
    # name, brand, model, year, status, notes
    ("Valve radio", "Grundig", "5040 W/3D", 1957, "done", "Hum on all bands, FM weak.\n\nRecapped the power supply (C12, C13), replaced the EZ80 rectifier and the ECC85 in the FM tuner. Aligned IF at 10.7 MHz. Plays beautifully now."),
    ("Table radio", "Telefunken", "Opus 7", 1958, "in_repair", "Came from a flea market, no sound. Output transformer primary open. Rewound transformer ordered; meanwhile replacing the paper caps."),
    ("Valve radio", "Philips", "BX998A", 1956, "done", "Dial cord snapped, scale lamp out. New cord, new 6.3 V lamps, contact cleaner on the band switch."),
    ("Radio-gramophone", "Nordmende", "Fidelio", 1959, "diagnosing", "Radio works, the turntable motor hums but does not turn. Probably dried grease in the idler."),
    ("Portable radio", "Braun", "T 1000", 1963, "testing", "World receiver. Replaced all electrolytics and two germanium transistors in the IF. Running a 48-hour soak test."),
    ("Stereo receiver", "Marantz", "2270", 1972, "done", "Left channel distorted. Bad 2SC1000 in the driver stage, replaced with matched pair. Lamps changed to warm-white LEDs. Bias and offset set."),
    ("Stereo receiver", "Sansui", "AU-717", 1978, "in_repair", "Protection relay clicks in and out. Cleaning the relay contacts and checking the DC offset on both channels."),
    ("Integrated amplifier", "Pioneer", "SA-9500", 1975, "received", "Customer says it smelled of burning. Not powered on yet: will bring it up slowly on the variac."),
    ("Integrated amplifier", "Technics", "SU-V8", 1980, "done", "Volume pot crackling, one channel drops out. New pot, cleaned switches, replaced the 4 output coupling caps."),
    ("Valve amplifier", "Leak", "Stereo 20", 1959, "testing", "Full recap, new EL84 quad (matched), checked the output transformers. Listening tests this week."),
    ("Valve amplifier", "Quad", "II", 1955, "diagnosing", "One of a pair. Low output, KT66 glows unevenly. Testing valves first."),
    ("Preamplifier", "McIntosh", "C28", 1972, "received", "Arrived with a broken front panel lamp and scratchy tone controls."),
    ("Reel-to-reel recorder", "Revox", "A77", 1971, "in_repair", "Tape tension wrong on rewind. Cleaning the brake bands and adjusting; new pinch roller ordered."),
    ("Reel-to-reel recorder", "Akai", "GX-635D", 1978, "done", "Auto-reverse not switching. Replaced the sensing lamp and cleaned the heads and guides."),
    ("Cassette deck", "Nakamichi", "Dragon", 1982, "diagnosing", "Azimuth tracking motor stuck. Possibly the gear; needs a closer look."),
    ("Cassette deck", "Sony", "TC-K777ES", 1987, "done", "New belts, cleaned and demagnetised the heads, speed adjusted to 3150 Hz test tape."),
    ("Turntable", "Technics", "SL-1200 MK2", 1979, "done", "Pitch unstable. Cleaned the pitch slider, recalibrated, new tonearm cable."),
    ("Turntable", "Thorens", "TD 160", 1973, "testing", "New belt and suspension springs, re-levelled the sub-chassis."),
    ("Oscilloscope", "Tektronix", "465", 1972, "in_repair", "Trace drifts and the B sweep is missing. Replacing the high-voltage multiplier caps first."),
    ("Oscilloscope", "Hameg", "HM 203-6", 1985, "done", "No trace. Bad 12 V regulator on the power supply board; replaced and recalibrated."),
    ("Signal generator", "Hewlett-Packard", "8640B", 1975, "diagnosing", "Output level unstable above 100 MHz. Possibly the RF attenuator."),
    ("Bench multimeter", "Fluke", "8840A", 1983, "done", "Display segments missing. Re-seated the display connector and replaced the backup battery."),
    ("Shortwave receiver", "Collins", "R-390A", 1967, "in_repair", "Slow restoration of an ex-military receiver. Module by module: IF deck done, RF deck next."),
    ("Communications receiver", "Grundig", "Satellit 2000", 1975, "done", "No shortwave reception. Band switch contacts oxidised; cleaned and re-lubricated."),
    ("Television", "Philips", "TX 1410", 1955, "received", "Early black-and-white set, for display. Will check the CRT emission before anything else."),
    ("Speaker pair", "Klipsch", "Heresy", 1977, "done", "Tweeter in one cabinet open. Re-coned and new crossover caps in both."),
    ("Headphone amplifier", "Stax", "SRD-7", 1978, "testing", "Energiser for electrostatic headphones. Bias supply rebuilt, checking for noise."),
    ("Synthesizer", "Roland", "Juno-60", 1982, "in_repair", "Two voices out of tune, battery leaked onto the board. Cleaning corrosion and replacing the battery holder."),
    ("Drum machine", "Roland", "TR-606", 1981, "done", "Accent not working. Bad electrolytic in the accent circuit."),
    ("Guitar amplifier", "Fender", "Princeton Reverb", 1966, "testing", "Cap job, new filter caps, new reverb tank. Bias checked."),
    ("Calculator", "Hewlett-Packard", "HP-35", 1972, "done", "Battery pack leaked. Cleaned the contacts and built a new pack."),
    ("Pocket radio", "Sony", "TR-610", 1958, "diagnosing", "Very weak. Probably the electrolytics, maybe the ferrite antenna coil."),
]

TOOLS = [
    ("Oscilloscope", "Tektronix", "2465B", 1988, "Main scope for audio and RF work. Calibrated last spring."),
    ("Digital oscilloscope", "Rigol", "DS1054Z", 2018, "For capturing glitches and FFT on audio amplifiers."),
    ("Multimeter", "Fluke", "87V", 2016, "Everyday meter. True RMS."),
    ("Multimeter", "Fluke", "17B+", 2020, "Second meter, kept on the soldering bench."),
    ("Soldering station", "Hakko", "FX-888D", 2019, "Fine tips for boards, chisel for chassis work."),
    ("Soldering station", "Weller", "WE1010", 2021, "For heavy tag strips and turret boards."),
    ("Desoldering gun", "Hakko", "FR-301", 2020, "Through-hole parts without damaging old pads."),
    ("Hot air station", "Quick", "861DW", 2022, "Surface-mount rework."),
    ("Variac", "Zenith", "TDGC2-1KVA", 2015, "Bringing up old equipment slowly. Always used with the dim-bulb tester."),
    ("Isolation transformer", "Block", "STE 500", 2017, "Safety first when working on live chassis."),
    ("Dim-bulb tester", "", "", 2016, "Home-made: 60 W and 100 W lamps in series with the mains."),
    ("Bench power supply", "Rigol", "DP832", 2019, "Three outputs, for solid-state gear."),
    ("High-voltage power supply", "", "", 2018, "Home-made 0-400 V, for testing valve circuits."),
    ("Valve tester", "Hickok", "600A", 1958, "Mutual conductance tester. Slow but reliable."),
    ("LCR meter", "DER EE", "DE-5000", 2017, "Checking capacitors and inductors in circuit."),
    ("ESR meter", "Peak", "ESR70", 2018, "Finds tired electrolytics in seconds."),
    ("Component analyser", "Peak", "DCA75", 2019, "Identifies transistors and pinouts."),
    ("Signal generator", "Siglent", "SDG1032X", 2021, "Audio and IF alignment."),
    ("Frequency counter", "Hewlett-Packard", "5384A", 1983, "For dial calibration."),
    ("Distortion analyser", "Hewlett-Packard", "339A", 1979, "THD measurements on amplifiers."),
    ("Capacitor leakage tester", "Sencore", "LC53", 1983, "Tests capacitors at working voltage."),
    ("Magnifier lamp", "Daylight", "Slimline 3", 2020, "For reading tiny markings."),
]

PARTS = [
    # name, starting stock, unit price-ish reorders, used for
    ("Electrolytic capacitor 47µF 400V", 20), ("Electrolytic capacitor 100µF 450V", 12), ("Electrolytic capacitor 22µF 450V", 15),
    ("Electrolytic capacitor 1000µF 25V", 30), ("Electrolytic capacitor 470µF 63V", 25), ("Electrolytic capacitor 4.7µF 63V", 40),
    ("Electrolytic capacitor 10µF 50V", 50), ("Can capacitor 50+50µF 450V", 4), ("Film capacitor 0.022µF 630V", 40),
    ("Film capacitor 0.047µF 630V", 40), ("Film capacitor 0.1µF 630V", 30), ("Film capacitor 0.01µF 1000V", 20),
    ("Mica capacitor 100pF", 25), ("Ceramic capacitor 0.01µF 1kV", 30), ("X2 capacitor 0.1µF 275V", 10),
    ("Valve ECC83 / 12AX7", 8), ("Valve ECC82 / 12AU7", 6), ("Valve ECC81 / 12AT7", 4), ("Valve EL84 / 6BQ5", 8),
    ("Valve EL34 / 6CA7", 4), ("Valve EZ80", 3), ("Valve EZ81", 2), ("Valve EF86", 4), ("Valve ECL82", 3),
    ("Valve ECH81", 2), ("Valve EABC80", 2), ("Valve EM84 (magic eye)", 1), ("Valve 6V6GT", 4), ("Valve 5U4GB", 2),
    ("Transistor BC547", 100), ("Transistor BC557", 100), ("Transistor 2SC1815", 50), ("Transistor 2SA1015", 50),
    ("Transistor 2N3055", 6), ("Transistor MJ15003", 4), ("Transistor 2SC5200", 4), ("Transistor 2SA1943", 4),
    ("Germanium transistor OC44", 3), ("Germanium transistor AC128", 4), ("Op-amp NE5532", 10), ("Op-amp TL072", 15),
    ("Regulator LM317T", 10), ("Regulator 7812", 10), ("Timer NE555", 10), ("Diode 1N4007", 200), ("Diode 1N4148", 200),
    ("Bridge rectifier 4A 600V", 6), ("Zener diode 12V 1W", 20), ("Fuse 1A slow-blow 5x20", 30), ("Fuse 2A slow-blow 5x20", 30),
    ("Fuse 315mA slow-blow 5x20", 20), ("Dial lamp 6.3V 0.3A", 20), ("Dial lamp 8V 50mA (wedge)", 15), ("Neon lamp NE-2", 10),
    ("Drive belt 2.5mm square, assorted", 1), ("Dial cord, nylon 0.6mm", 20), ("Potentiometer 1M log", 6),
    ("Potentiometer 50k log, dual", 4), ("Trimmer 10k", 20), ("Relay 12V DPDT", 6), ("Resistor kit 1/4W", 2),
    ("Resistor 1/2W, carbon film, assorted", 300), ("Wirewound resistor 5W 10Ω", 10), ("Valve socket B9A (noval)", 10),
    ("Valve socket octal", 6), ("Thermal paste", 3), ("Contact cleaner, DeoxIT D5", 2), ("Solder 60/40 0.7mm", 3),
]

# The physical units of some tools (others have one working unit):
# model -> [(label, condition, note)]
# Who the devices belong to: invented people. Phone numbers come from ranges
# reserved for fiction (UK 07700 900xxx, US 555-01xx), emails use example.org,
# street names are made up. Every third demo device has none (the workshop's own).
OWNERS = [
    ("Margaret Holloway", "+44 7700 900412", "7 Valve Lane\nHarrogate HG1 4QX\nUnited Kingdom"),
    ("Daniel Okafor", "daniel.okafor@example.org", "22 Rectifier Road\nManchester M14 6BZ\nUnited Kingdom"),
    ("Ingrid Larsen", "+44 7700 900877", "Flat 3, 41 Capacitor Court\nYork YO10 3JD\nUnited Kingdom"),
    ("Tom Whitaker", "+1 555 0142", "1180 Ohm Street\nPortland, OR 97214\nUSA"),
    ("Priya Natarajan", "priya.n@example.org", "56 Cathode Crescent\nLeicester LE2 1TS\nUnited Kingdom"),
    ("Henk de Vries", "henk.devries@example.net", "Spoelstraat 18\n3512 AB Utrecht\nNetherlands"),
    ("Linda Morales", "+1 555 0187", "402 Filament Avenue\nAustin, TX 78704\nUSA"),
    ("George Papadakis", "+44 7700 900233", "9 Triode Terrace\nBristol BS6 5RW\nUnited Kingdom"),
    ("Sophie Tremblay", "sophie.tremblay@example.com", "77 rue du Condensateur\nMontréal QC H2T 1S6\nCanada"),
    ("Walter Brennan", "+44 7700 900958", "Rose Cottage, Antenna Lane\nHebden Bridge HX7 8AB\nUnited Kingdom"),
    ("Akira Sato", "akira.sato@example.org", "3-14 Denki-dori\nKyoto 604-8001\nJapan"),
    ("Fiona MacLeod", "+44 7700 900316", "15 Dial Cord Drive\nInverness IV2 3PX\nUnited Kingdom"),
    ("Marco Bianchi", "marco.bianchi@example.net", "Via delle Valvole 27\n40125 Bologna\nItaly"),
    ("Ruth Calder", "+44 7700 900123", "12 Mill Lane\nHebden Bridge HX7 8AD\nUnited Kingdom"),
    ("Kwame Mensah", "+1 555 0119", "88 Tuner Street\nChicago, IL 60622\nUSA"),
    ("Elena Popescu", "elena.popescu@example.org", "Strada Rezistorului 5\n400001 Cluj-Napoca\nRomania"),
    ("Brian Doyle", "+44 7700 900745", "31 Speaker Row\nCork T12 X2Y4\nIreland"),
    ("Hannah Weiss", "hannah.weiss@example.com", "Röhrenweg 9\n10115 Berlin\nGermany"),
    ("Samuel Adeyemi", "+44 7700 900581", "4 Bandswitch Close\nCardiff CF24 4AA\nUnited Kingdom"),
    ("Carol Jennings", "+1 555 0163", "2205 Loudspeaker Lane\nDenver, CO 80205\nUSA"),
    ("Nils Ekström", "nils.ekstrom@example.org", "Transistorgatan 12\n411 04 Göteborg\nSweden"),
    ("Grace Liu", "+44 7700 900690", "60 Signal Street\nCambridge CB1 2LG\nUnited Kingdom"),
]

# Logbook: each demo device walks through the repair statuses up to its own,
# one dated entry per step (plus a few notes along the way); some tools get
# maintenance notes.
LOG_STEPS = {
    "received": ["Came in today. {fault}", "Arrived well packed. Reported fault: {fault}", "Unpacked and photographed. {fault}"],
    "diagnosing": ["On the variac with a lamp limiter: draws {w} W at 230 V, no smoke.",
                   "Main supply rail measures {v} V, should be about {v2} V.",
                   "ESR meter on the main filter caps: all three well out of spec.",
                   "Found a dry joint on the output stage, and a cracked resistor near the rectifier."],
    "in_repair": ["Recapped the power supply.", "Replaced the rectifier and two coupling capacitors.",
                  "Cleaned the band switch and the volume pot with contact cleaner.", "Restrung the dial cord.",
                  "Reflowed the joints on the tuner board.", "New mains cable with strain relief; fuse holder fitted."],
    "testing": ["Soak test: four hours on, no drift.", "Ran it on the bench for an evening; no faults.",
                "Listening test at full volume: clean, no hum.", "Checked the bias after an hour warm; within spec."],
    "done": ["Finished. Ready for collection.", "Handed back; the owner was delighted.", "Done and back on the shelf."],
}
LOG_NOTES = ["Ordered parts; waiting for the delivery.", "Took photos of the wiring before removing anything.",
             "Schematic found; matches the chassis apart from a later revision of the power supply.",
             "Measured all resistors in circuit; two drifted high, noted for replacement."]
TOOL_LOG = ["Calibrated against the reference; within spec.", "Replaced the fuse; tested fine afterwards.",
            "Cleaned the switches and the front panel.", "New tip fitted.", "Firmware updated to the latest release.",
            "Checked the probes; one ground lead replaced."]
# Only for valve gear (before about 1968) and radios.
VALVE_DIAGNOSING = ["Valve tester: the {valve} is weak, the rest test fine.", "HT rail measures {v} V, should be about {v2} V."]
RADIO_TESTING = ["Aligned the IF at 455 kHz and 10.7 MHz. Good on all bands."]
STATUS_ORDER = ["received", "diagnosing", "in_repair", "testing", "done"]

TOOL_UNITS = {
    "87V": [("Bench", "working", ""), ("Field bag", "working", "Kept in the tool bag for house calls.")],
    "17B+": [("", "partly_working", "Continuity beeper dead; everything else fine.")],
    "FX-888D": [("Bench 1", "working", ""), ("Bench 2", "working", "Fine conical tip fitted.")],
    "600A": [("", "needs_calibration", "Gm readings about 10% low against known-good valves.")],
    "339A": [("", "broken", "Oscillator will not null: the lamp in the bridge is probably gone.")],
    "LC53": [("", "in_repair", "Display flickers; recapping the power supply.")],
    "DE-5000": [("", "working", ""), ("Spare", "working", "")],
    "WE1010": [("", "working", "")],
    "2465B": [("", "working", "Calibrated in March.")],
    "DS1054Z": [("", "working", ""), ("Old one", "retired", "Replaced; kept for spare parts.")],
    "5384A": [("", "needs_calibration", "Timebase drifts by 3 ppm; needs a fresh calibration.")],
    "SDG1032X": [("", "partly_working", "Channel 2 output weak above 10 MHz.")],
}

# Calibrations of those units, by "model" or "model/label", the oldest first:
# (days ago, days until the next one, done by, held against, certificate, found, adjusted, note)
TOOL_CALIBRATIONS = {
    "87V/Bench": [(760, 365, "Ourselves", "10 V reference and 0.01% resistors", "", "within", False, ""),
                  (390, 365, "Ourselves", "10 V reference and 0.01% resistors", "", "outside", True, "Ohms range read 0.4% high; adjusted at 500 Ω."),
                  (35, 365, "Ourselves", "10 V reference and 0.01% resistors", "", "within", False, "")],
    "87V/Field bag": [(410, 365, "Ourselves", "the bench 87V", "", "within", False, "")],
    "2465B": [(300, 365, "Northern Calibration Lab", "traceable standards", "NCL-24817", "within", False, "Vertical gain and timebase, all ranges."),],
    "DE-5000": [(345, 365, "Ourselves", "100 nF and 10 mH references, 1%", "", "within", False, "Spare lent out at the time.")],
    "5384A": [(1100, 730, "Northern Calibration Lab", "10 MHz rubidium reference", "NCL-19102", "outside", True, "Timebase 2 ppm low; trimmed.")],
}

# The workshop's services, and the demo repairs done under each (by "brand model").
SERVICES = [
    ("restoration", "Valve radio restoration", "From $150",
     "Full restoration of valve and early transistor radios: recap, valve check, alignment, dial cord and lamps, "
     "cabinet cleaning. Grundig, Telefunken, Philips, Nordmende, Braun and more.\n\nAbout four weeks. A full "
     "logbook with photos of every step comes with the set.",
     ["Grundig 5040 W/3D", "Telefunken Opus 7", "Philips BX998A", "Nordmende Fidelio", "Braun T 1000",
      "Collins R-390A", "Grundig Satellit 2000", "Sony TR-610", "Philips TX 1410"]),
    ("repair", "Hi-fi amplifier and receiver repair", "From $90",
     "Receivers, integrated amplifiers and valve amps from the 50s to the 80s: protection faults, distortion, "
     "crackling controls, bias and offset. Brought up slowly on a variac, soak-tested for 48 hours before it goes back.",
     ["Marantz 2270", "Sansui AU-717", "Pioneer SA-9500", "Technics SU-V8", "Leak Stereo 20", "Quad II",
      "McIntosh C28", "Stax SRD-7", "Fender Princeton Reverb", "Klipsch Heresy"]),
    ("repair", "Tape deck and turntable service", "From $70",
     "Belts, idlers, pinch rollers, head cleaning and demagnetising, speed and azimuth set with test tapes. "
     "Reel-to-reel, cassette and turntables.",
     ["Revox A77", "Akai GX-635D", "Nakamichi Dragon", "Sony TC-K777ES", "Technics SL-1200 MK2", "Thorens TD 160"]),
    ("calibration", "Test equipment repair and calibration", "From $60",
     "Oscilloscopes, signal generators and bench multimeters: repaired, then checked against our references "
     "(Fluke 5500A calibrator, GPS-disciplined 10 MHz). A report with the readings before and after comes with it.",
     ["Tektronix 465", "Hameg HM 203-6", "Hewlett-Packard 8640B", "Fluke 8840A", "Hewlett-Packard HP-35"]),
    ("repair", "Synth and drum machine repair", "Ask for a quote",
     "Analogue synths and drum machines: battery leaks, voice cards, tuning and calibration, noisy sliders.",
     ["Roland Juno-60", "Roland TR-606"]),
    ("testing", "Valve testing and matching", "$3 per valve",
     "Send us your valves: each one is tested for emission, gas and shorts on a Funke W19, and output valves are "
     "matched in pairs or quads. Results on a printed sheet.",
     []),
]


def seed_services(db, workshop_id) -> tuple[int, int]:
    """(Re)make the demo services and put the demo repairs under them."""
    db.execute("""DELETE FROM workshop_services WHERE workshop_id = %s
                  AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s""", [workshop_id, MARK_US])
    devices = {f"{b} {m}": aid for aid, b, m in db.execute(
        """SELECT id, brand, model FROM assets WHERE workshop_id = %s AND kind = 'device'
           AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s""", [workshop_id, MARK_US]).fetchall()}
    started = db.execute("SELECT min(created_at) FROM assets WHERE id = ANY(%s)", [list(devices.values())]).fetchone()[0]
    at = (started or db.execute("SELECT now()").fetchone()[0]) - timedelta(days=2)
    linked = 0
    for position, (category, name, price, description, repairs) in enumerate(SERVICES, start=1):
        sid = db.execute(
            """INSERT INTO workshop_services (workshop_id, category, name, description, price, position, created_at, updated_at)
               VALUES (%s,%s,%s,%s,%s,%s,%s,%s) RETURNING id""",
            [workshop_id, category, name, description, price, position, at.replace(microsecond=MARK_US), at],
        ).fetchone()[0]
        ids = [devices[d] for d in repairs if d in devices]
        if ids:
            db.execute("UPDATE assets SET service_id = %s WHERE id = ANY(%s)", [sid, ids])
            linked += len(ids)
    return len(SERVICES), linked


USE_REASONS = ["Used in the {d}", "Two for the {d}", "Recap of the {d}", "Tested and fitted in the {d}", "Spare for the {d}"]


def database_url() -> str:
    url = os.environ.get("DATABASE_URL")
    if not url:
        for line in (ROOT / ".env").read_text().splitlines():
            if line.startswith("DATABASE_URL="):
                url = line.split("=", 1)[1].strip().strip('"')
    if not url:
        sys.exit("DATABASE_URL is not set (and not in .env).")
    return url.split("?", 1)[0]  # psycopg does not take search_path in the URL


def seed_units(db, asset_ids) -> int:
    """Give the demo tools among asset_ids their physical units (TOOL_UNITS)."""
    tools = db.execute("SELECT id, model, created_at FROM assets WHERE id = ANY(%s) AND kind = 'tool'", [asset_ids]).fetchall()
    total = 0
    for tool_id, model, created in tools:
        db.execute("DELETE FROM asset_units WHERE asset_id = %s", [tool_id])
        units = TOOL_UNITS.get(model, [("", "working", "")])
        for pos, (label, condition, note) in enumerate(units, start=1):
            serial = f"{abs(hash((model, pos))) % 900000 + 100000}"
            db.execute(
                """INSERT INTO asset_units (asset_id, label, serial, condition, condition_note, position, created_at, updated_at)
                   VALUES (%s,%s,%s,%s,%s,%s,%s,%s)""",
                [tool_id, label, serial, condition, note, pos, created, created],
            )
            total += 1
    return total


def seed_calibrations(db, asset_ids, owner) -> int:
    """(Re)set the calibrations of the demo tools (TOOL_CALIBRATIONS). Units first (seed_units)."""
    db.execute("DELETE FROM unit_calibrations WHERE asset_id = ANY(%s)", [asset_ids])
    made = 0
    for key, rows in TOOL_CALIBRATIONS.items():
        model, _, label = key.partition("/")
        unit = db.execute("""SELECT u.id, u.asset_id FROM asset_units u JOIN assets a ON a.id = u.asset_id
                             WHERE a.id = ANY(%s) AND a.model = %s AND u.label = %s ORDER BY u.position LIMIT 1""", [asset_ids, model, label]).fetchone()
        if not unit:
            continue
        for ago, good, by, reference, certificate, found, adjusted, note in rows:
            # Already told (reminded_at): the demo sends nobody notifications.
            db.execute("""INSERT INTO unit_calibrations (asset_id, unit_id, calibrated_on, due_on, done_by, reference, certificate, found, adjusted, note, created_by, reminded_at)
                          VALUES (%s, %s, current_date - %s::int, current_date - %s::int + %s::int, %s, %s, %s, %s, %s, %s, %s, now())""",
                       [unit[1], unit[0], ago, ago, good, by, reference, certificate, found, adjusted, note, owner])
            made += 1
    return made


# How the finished demo repairs ended: outcome, what is left, symptom, cause, fix (by "brand model").
REPAIR_OUTCOMES = {
    "Grundig 5040 W/3D": ("fixed", "", "Hum on all bands, FM weak.", "C12 and C13 in the supply dried out; EZ80 and ECC85 worn.", "Recapped the supply, new EZ80 and ECC85, IF aligned at 10.7 MHz."),
    "Philips BX998A": ("fixed", "", "The pointer does not move, scale dark.", "Dial cord snapped, both lamps open.", "New cord, two 6.3 V lamps, band switch cleaned."),
    "Marantz 2270": ("fixed", "", "Left channel distorted.", "A bad 2SC1000 in the driver stage.", "Matched pair of 2SC1000 fitted, bias and offset set."),
    "Technics SU-V8": ("fixed", "", "Crackling volume, one channel drops out.", "Worn volume pot, oxidised switches.", "New pot, switches cleaned, four output coupling caps replaced."),
    "Akai GX-635D": ("fixed", "", "Auto-reverse does not switch.", "The sensing lamp was open.", "New sensing lamp, heads and guides cleaned."),
    "Sony TC-K777ES": ("fixed", "", "Wow, and playback too slow.", "Belts gone soft.", "New belts, heads demagnetised, speed set with a 3150 Hz tape."),
    "Technics SL-1200 MK2": ("partly_fixed", "The pitch still jumps a little at -6 %: a new slider is the real cure.", "Pitch unstable.", "Dirt and wear in the pitch slider.", "Slider cleaned and recalibrated, new tonearm cable."),
    "Hameg HM 203-6": ("fixed", "", "No trace.", "The 12 V regulator on the supply board.", "Regulator replaced, recalibrated."),
    "Fluke 8840A": ("fixed", "", "Display segments missing.", "Oxidised display connector.", "Connector re-seated, backup battery replaced."),
    "Grundig Satellit 2000": ("fixed", "", "No shortwave reception.", "Oxidised band switch contacts.", "Contacts cleaned and lubricated."),
    "Klipsch Heresy": ("fixed", "", "One cabinet sounds dull.", "Open tweeter.", "Tweeter re-coned, new crossover caps in both cabinets."),
    "Roland TR-606": ("fixed", "", "Accent does nothing.", "A bad electrolytic in the accent circuit.", "Capacitor replaced."),
    "Hewlett-Packard HP-35": ("fixed", "", "Dead, green crust on the contacts.", "The battery pack had leaked.", "Contacts cleaned, new pack built."),
}


def seed_outcomes(db, asset_ids) -> int:
    """(Re)set how the finished demo repairs ended."""
    made = 0
    for model, (outcome, reason, symptom, cause, fix) in REPAIR_OUTCOMES.items():
        made += db.execute("""UPDATE assets SET outcome = %s, outcome_reason = %s, symptom = %s, cause = %s, fix = %s
                              WHERE id = ANY(%s) AND kind = 'device' AND status = 'done' AND brand || ' ' || model = %s""",
                           [outcome, reason, symptom, cause, fix, asset_ids, model]).rowcount
    return made


# brand + model: (budget, jobs: (name, status, tasks done, tasks), costs: (kind, what for, paid to, amount, job)).
# Amounts in hundredths; the repair's logbook entries go to its jobs in order, each with the time it took.
REPAIR_JOBS = {
    "Marantz 2270": (40_000, [
        ("As found", "done", 3, ["Photos of every board", "First power-up on the dim-bulb tester", "Measure the DC offset and bias"]),
        ("Driver stage, left channel", "done", 3, ["Find the noisy transistor", "Match a pair of 2SC1000", "Replace both"]),
        ("Lamps and dial", "done", 2, ["Warm-white LEDs", "Clean the dial glass"]),
        ("Bias, offset and soak test", "done", 2, ["Set the bias and the offset", "48-hour soak test"]),
    ], [("item", "The receiver, from an estate sale", "", 22_000, None), ("material", "Contact cleaner and thermal paste", "Conrad", 2_350, None),
        ("outside_work", "Faceplate lettering restored", "Panel & Print", 6_500, "Lamps and dial")]),
    "Sansui AU-717": (25_000, [
        ("As found", "done", 2, ["Photos of every side", "DC offset on both channels"]),
        ("Protection circuit and relay", "in_progress", 1, ["Clean the relay contacts", "Replace the relay", "Check the trip voltage"]),
        ("Power amplifier boards", "todo", 0, ["Measure the bias resistors", "Replace the electrolytics"]),
        ("Cabinet", "not_needed", 0, []),
    ], [("material", "Isopropyl alcohol, 1 L", "Chemist", 900, None), ("shipping", "Relay from Japan, import charge", "Customs", 1_250, "Protection circuit and relay")]),
    "Collins R-390A": (None, [
        ("IF deck", "done", 4, ["Take it out", "Replace the paper capacitors", "Test the mechanical filters", "Align at 455 kHz"]),
        ("RF deck", "in_progress", 2, ["Take it out", "Clean the gear train", "Oil the bearings", "Align the slug racks"]),
        ("Audio deck", "waiting", 0, ["Replace the electrolytic cans", "Check the output transformer"]),
        ("Power supply", "todo", 0, ["Replace the 26Z5W rectifiers", "Measure the ripple"]),
        ("Front panel", "todo", 0, ["Strip and repaint", "Engraving filled in white"]),
    ], [("item", "The receiver, without its cabinet", "", 45_000, None), ("tool_hire", "Sweep generator, one week", "Test Gear Rental", 7_000, "IF deck"),
        ("money_back", "Sold the spare audio deck", "", 6_000, None)]),
    "Roland Juno-60": (30_000, [
        ("Battery leak", "in_progress", 2, ["Take the old battery out", "Neutralise and clean the board", "Repair the eaten tracks", "New battery holder"]),
        ("Voices out of tune", "todo", 0, ["Find the two voices", "Test the 80017A chips", "Calibrate the filters"]),
        ("Keys and sliders", "todo", 0, ["Clean the key contacts", "Clean every slider"]),
    ], [("material", "White vinegar, swabs and lacquer", "", 750, "Battery leak")]),
}


def seed_jobs(db, workshop_id, asset_ids, owner, rng) -> tuple[int, int]:
    """(Re)split REPAIR_JOBS into jobs, with the time their entries took and what was paid: (jobs, costs)."""
    currency = db.execute("UPDATE workshops SET currency = coalesce(currency, 'USD') WHERE id = %s RETURNING currency", [workshop_id]).fetchone()[0]
    made = paid = 0
    for model, (budget, jobs, costs) in REPAIR_JOBS.items():
        row = db.execute("SELECT id, created_at FROM assets WHERE id = ANY(%s) AND kind = 'device' AND brand || ' ' || model = %s", [asset_ids, model]).fetchone()
        if not row:
            continue
        asset_id, created = row
        db.execute("DELETE FROM item_costs WHERE asset_id = %s", [asset_id])
        db.execute("DELETE FROM item_jobs WHERE asset_id = %s", [asset_id])
        db.execute("UPDATE assets SET budget = %s, budget_currency = %s WHERE id = %s", [budget, currency if budget else None, asset_id])
        # Only the demo's own entries: what somebody wrote on a demo item stays as they wrote it.
        # The entries of checklists are seed_readings' own.
        entries = db.execute("""SELECT id, body FROM asset_log_entries WHERE asset_id = %s
                                AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s
                                AND id NOT IN (SELECT log_entry_id FROM checklists WHERE log_entry_id IS NOT NULL)
                                ORDER BY worked_at, id""", [asset_id, MARK_US]).fetchall()
        ids, worked = {}, [j for j in jobs if j[1] in ("done", "in_progress", "waiting")]
        for at, (name, status, ticked, tasks) in enumerate(jobs, 1):
            job = db.execute("INSERT INTO item_jobs (asset_id, name, status, position, done_at) VALUES (%s,%s,%s,%s, CASE WHEN %s THEN now() END) RETURNING id",
                             [asset_id, name, status, at, status == "done"]).fetchone()[0]
            ids[name] = job
            for n, text in enumerate(tasks, 1):
                db.execute("INSERT INTO item_job_tasks (job_id, text, position, done_at) VALUES (%s,%s,%s, CASE WHEN %s THEN now() END)", [job, text, n, n <= ticked])
            made += 1
        for i, (entry, body) in enumerate(entries):
            name = worked[min(i * len(worked) // max(len(entries), 1), len(worked) - 1)][0]
            if body.startswith("Soak test"):
                name = next((j[0] for j in worked if "soak test" in j[0]), name)
            short = body.startswith(("Came in", "Ordered parts"))
            db.execute("UPDATE asset_log_entries SET job_id = %s, minutes = %s WHERE id = %s",
                       [ids[name], rng.choice([10, 15, 20] if short else [25, 40, 45, 60, 75, 90, 120, 150, 180]), entry])
        # A job that is done was finished by its last entry.
        for name, status, *_ in worked:
            if status == "done":
                db.execute("UPDATE item_jobs j SET done_at = coalesce((SELECT max(worked_at) FROM asset_log_entries WHERE job_id = j.id), now()) WHERE id = %s", [ids[name]])
                db.execute("""UPDATE asset_log_entries SET finished_job = true WHERE id = (
                              SELECT id FROM asset_log_entries WHERE job_id = %s ORDER BY worked_at DESC, id DESC LIMIT 1)""", [ids[name]])
        for kind, what, vendor, amount, name in costs:
            day = (created + timedelta(days=rng.randint(0, 20))).date()
            db.execute("""INSERT INTO item_costs (asset_id, job_id, kind, description, vendor, paid_on, amount, currency, created_by)
                          VALUES (%s,%s,%s,%s,%s, least(%s, current_date),%s,%s,%s)""", [asset_id, ids.get(name), kind, what, vendor, day, amount, currency, owner])
            paid += 1
    return made, paid


# What was measured: (name, job, note, [(place, label, unit, min, max, before, after, note)]).
REPAIR_READINGS = {
    "Marantz 2270": [
        ("Amplifier, per channel", "Bias, offset and soak test", "Warmed up for 30 minutes, volume at zero.", [
            ("Left", "DC offset at the output", "mV", -50, 50, "112", "6", ""), ("Left", "Idle current", "mA", 20, 30, "9", "25", "Both driver transistors replaced first"),
            ("Left", "Output power into 8 Ω", "W", 70, None, "58", "78", ""),
            ("Right", "DC offset at the output", "mV", -50, 50, "18", "4", ""), ("Right", "Idle current", "mA", 20, 30, "31", "25", ""),
            ("Right", "Output power into 8 Ω", "W", 70, None, "76", "79", "")]),
        ("Supply rails", "As found", "", [
            ("+35 V", "Voltage", "V", 33, 37, "34.6", "34.8", ""), ("+35 V", "Ripple, peak to peak", "mV", None, 50, "180", "22", "Filter capacitors replaced"),
            ("-35 V", "Voltage", "V", -37, -33, "-34.1", "-34.7", ""), ("-35 V", "Ripple, peak to peak", "mV", None, 50, "210", "24", "")]),
    ],
    "Sansui AU-717": [
        ("Protection circuit", "Protection circuit and relay", "", [
            ("", "DC offset, left", "mV", -50, 50, "23", "", ""), ("", "DC offset, right", "mV", -50, 50, "-14", "", ""),
            ("", "Trip voltage", "V", 1, 3, "0.4", "", "Trips far too early"), ("", "Relay contact resistance", "Ω", None, 0.1, "2.8", "", "")]),
    ],
    "Collins R-390A": [
        ("Mechanical filters", "IF deck", "Loss at 455 kHz, through the whole deck.", [
            ("2 kHz", "Loss", "dB", None, 12, "9", "9", ""), ("4 kHz", "Loss", "dB", None, 12, "10", "8", ""),
            ("8 kHz", "Loss", "dB", None, 12, "31", "11", "Blocking capacitor had killed the input coil; filter replaced"), ("16 kHz", "Loss", "dB", None, 12, "8", "8", "")]),
    ],
}
# Checklists: (name, job, finished, [(section, [(text, result, value, note)])]).
REPAIR_CHECKLISTS = {
    "Marantz 2270": [("Final test, audio", "Bias, offset and soak test", True, [
        ("Sound", [("Both channels, same level", "pass", "", ""), ("No hum or hiss at normal volume", "pass", "", ""), ("No crackle from the volume, balance and tone controls", "pass", "", ""), ("Headphone output", "pass", "", "")]),
        ("Inputs", [("Phono", "pass", "", ""), ("Tuner FM", "pass", "", ""), ("Tuner AM", "fail", "", "Weak: the ferrite rod is cracked. Customer does not use AM"), ("Tape and monitor", "pass", "", "")]),
        ("Protection and heat", [("Protection relay clicks in", "pass", "4 s", ""), ("DC offset within limits", "pass", "6 mV", ""), ("Two hours at normal volume without getting too hot", "pass", "41 °C", "")]),
    ])],
    "Sansui AU-717": [("Safe to power up", "As found", False, [
        ("Power off", [("Cord and plug undamaged", "pass", "", ""), ("Fuse present, with the right rating", "fail", "10 A", "Should be 5 A"), ("Nothing loose, burnt or leaking inside", "pass", "", ""), ("No short on the supply rails", "pass", "", "")]),
        ("First power", [("Current limited: dim bulb tester, variac or bench supply", "", "", ""), ("Speakers and expensive loads disconnected", "", "", ""), ("No smoke, smell or noise", "", "", ""), ("Rails come up and stay", "", "", "")]),
    ])],
}


def seed_readings(db, asset_ids, owner) -> tuple[int, int]:
    """(Re)set what was measured on the bigger demo repairs, and their checklists: (sheets, checklists). Jobs first (seed_jobs)."""
    meter = db.execute("SELECT id FROM assets WHERE id = ANY(%s) AND kind = 'tool' AND brand = 'Fluke' ORDER BY id LIMIT 1", [asset_ids]).fetchone()
    sheets = checklists = 0
    for model in {**REPAIR_READINGS, **REPAIR_CHECKLISTS}:
        row = db.execute("SELECT id, created_at, updated_at FROM assets WHERE id = ANY(%s) AND kind = 'device' AND brand || ' ' || model = %s", [asset_ids, model]).fetchone()
        if not row:
            continue
        asset_id, created, updated = row
        jobs = dict(db.execute("SELECT name, id FROM item_jobs WHERE asset_id = %s", [asset_id]).fetchall())
        db.execute("DELETE FROM reading_sheets WHERE asset_id = %s", [asset_id])
        db.execute("DELETE FROM asset_log_entries WHERE id IN (SELECT log_entry_id FROM checklists WHERE asset_id = %s)", [asset_id])
        db.execute("DELETE FROM checklists WHERE asset_id = %s", [asset_id])
        for name, job, note, rows in REPAIR_READINGS.get(model, []):
            after = any(r[6] for r in rows)
            sheet = db.execute("""INSERT INTO reading_sheets (asset_id, job_id, tool_id, name, note, before_on, after_on, created_by)
                                  VALUES (%s,%s,%s,%s,%s,%s,%s,%s) RETURNING id""",
                               [asset_id, jobs.get(job), meter and meter[0], name, note, (created + timedelta(days=1)).date(), updated.date() if after else None, owner]).fetchone()[0]
            for at, r in enumerate(rows):
                db.execute("INSERT INTO reading_rows (sheet_id, position, place, label, unit, min, max, before, after, note) VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)", [sheet, at, *r])
            sheets += 1
        for name, job, finished, sections in REPAIR_CHECKLISTS.get(model, []):
            listed = db.execute("INSERT INTO checklists (asset_id, job_id, name, created_by) VALUES (%s,%s,%s,%s) RETURNING id", [asset_id, jobs.get(job), name, owner]).fetchone()[0]
            items = [(section, *i) for section, its in sections for i in its]
            for at, i in enumerate(items):
                db.execute("INSERT INTO checklist_items (checklist_id, position, section, text, result, value, note) VALUES (%s,%s,%s,%s,%s,%s,%s)", [listed, at, *i])
            checklists += 1
            if not finished:
                continue
            # As the API writes it (checklistEntry): what failed first, then everything.
            line = lambda i, where: f"- {'✓' if i[2] == 'pass' else '✗'} {i[0] + ': ' if where else ''}{i[1]}{f' ({i[3]})' if i[3] else ''}{'. ' + i[4] if i[4] else ''}"
            failed = [i for i in items if i[2] == "fail"]
            blocks = ["**Failed**\n" + "\n".join(line(i, True) for i in failed)] if failed else []
            blocks += [f"**{section}**\n" + "\n".join(line((section, *i), False) for i in its if i[1] != "fail") for section, its in sections]
            counts = f"{len(items) - len(failed)} passed" + (f", {len(failed)} failed" if failed else "")
            entry = db.execute("""INSERT INTO asset_log_entries (asset_id, title, body, created_by, created_at, updated_at, worked_at, job_id, minutes)
                                  VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s) RETURNING id""",
                               [asset_id, f"{name}: {counts}", "\n\n".join(blocks), owner, updated.replace(microsecond=MARK_US), updated, updated, jobs.get(job), 150]).fetchone()[0]
            db.execute("UPDATE checklists SET finished_at = %s, finished_by = %s, log_entry_id = %s WHERE id = %s", [updated, owner, entry, listed])
    return sheets, checklists


def seed_owners(db, asset_ids) -> int:
    """Give two in three demo devices among asset_ids an owner (OWNERS); clear the rest."""
    ids = [r[0] for r in db.execute("SELECT id FROM assets WHERE id = ANY(%s) AND kind = 'device' ORDER BY created_at, id", [asset_ids]).fetchall()]
    people = iter(OWNERS)
    given = 0
    for i, asset_id in enumerate(ids):
        name, contact, address = ("", "", "") if i % 3 == 2 else next(people, ("", "", ""))
        db.execute("UPDATE assets SET owner_name = %s, owner_contact = %s, owner_address = %s WHERE id = %s",
                   [name, contact, address, asset_id])
        given += bool(name)
    return given


def seed_log(db, asset_ids, owner, now, rng) -> int:
    """(Re)write the logbook of the demo devices and tools among asset_ids."""
    db.execute("DELETE FROM asset_log_entries WHERE asset_id = ANY(%s)", [asset_ids])
    rows = db.execute("""SELECT id, kind, status, notes, owner_name, created_at, updated_at, coalesce(year, 0), name FROM assets
                         WHERE id = ANY(%s) AND kind IN ('device', 'tool') ORDER BY id""", [asset_ids]).fetchall()
    total = 0

    def add(asset_id, at, body, status=None):
        nonlocal total
        db.execute("""INSERT INTO asset_log_entries (asset_id, body, status, created_by, created_at, updated_at)
                      VALUES (%s,%s,%s,%s,%s,%s)""", [asset_id, body, status, owner, at.replace(microsecond=MARK_US), at])
        total += 1

    latest = now - timedelta(minutes=30)  # never in the future
    for asset_id, kind, status, notes, owner_name, created, updated, year, name in rows:
        if kind == "tool":
            for _ in range(rng.choice([0, 0, 1, 2])):
                add(asset_id, min(created + (now - created) * rng.uniform(0.1, 0.95), latest), rng.choice(TOOL_LOG))
            continue
        steps = STATUS_ORDER[: STATUS_ORDER.index(status) + 1]
        # The last entry is the item's last change (its updated_at).
        end = min(max(updated, created + timedelta(hours=len(steps))), latest)
        pool = {k: list(v) for k, v in LOG_STEPS.items()}
        if 0 < year < 1968:
            pool["diagnosing"] += VALVE_DIAGNOSING
        if "radio" in name.lower() or "receiver" in (notes or "").lower() or "tuner" in name.lower():
            pool["testing"] += RADIO_TESTING
        fault = (notes.split("\n")[0].split(". ")[0].rstrip(".") + ".") if notes else "No sound."
        notes_left = rng.sample(LOG_NOTES, len(LOG_NOTES))  # each note once per item
        last = len(steps) - 1
        times = [created + timedelta(minutes=20)] + [created + (end - created) * (i / max(last, 1)) for i in range(1, len(steps))]
        if last == 0:
            times = [end]
        # An open job may have notes after its current step; the last of them is then the last change.
        tail = min(rng.choice([0, 1, 1, 2]), len(notes_left)) if status != "done" and last > 0 else 0
        tail_notes = [notes_left.pop() for _ in range(tail)]
        if tail:
            times[last] = times[last - 1] + (end - times[last - 1]) * 0.5
        for i, step in enumerate(steps):
            text = rng.choice(pool[step])
            if step == "done":
                text = "Done and back on the shelf." if not owner_name else rng.choice(["Finished. Ready for collection.", "Handed back; the owner was delighted."])
            add(asset_id, times[i], text.format(fault=fault, w=rng.choice([38, 45, 62, 80]), v=rng.choice([180, 205, 310]),
                                                v2=rng.choice([250, 280, 350]), valve=rng.choice(["EL84", "ECC83", "EZ80", "ECH81", "6V6"])), step)
            if i < last and step in ("diagnosing", "in_repair"):  # notes while working on it
                for _ in range(min(rng.choice([0, 1, 1, 2]), len(notes_left))):
                    add(asset_id, times[i] + (times[i + 1] - times[i]) * rng.uniform(0.2, 0.8), notes_left.pop())
        for k in range(tail):  # after the current step, the last one at `end`
            add(asset_id, end if k == tail - 1 else times[last] + (end - times[last]) * rng.uniform(0.2, 0.8), tail_notes[k])
    return total


def seed_parts_used(db, asset_ids, rng) -> int:
    """Link the demo parts' uses ("Two for the Telefunken Opus 7") to that device. A use from
    before the device came in goes to a device that was in the workshop by then (reason rewritten)."""
    devices = db.execute("SELECT id, name, created_at FROM assets WHERE id = ANY(%s) AND kind = 'device' ORDER BY length(name) DESC",
                         [asset_ids]).fetchall()
    moves = db.execute("""SELECT id, reason, created_at, -delta FROM stock_movements
                          WHERE asset_id = ANY(%s) AND delta < 0""", [asset_ids]).fetchall()
    linked = 0
    for move_id, reason, at, qty in moves:
        if reason.startswith("Two for the ") and qty != 2:  # the words must match the number
            reason = "Used in the " + reason.removeprefix("Two for the ")
        # "Klipsch Heresy (speaker pair)" is "Klipsch Heresy" in the reasons.
        named = next((d for d in devices if d[1].split(" (")[0] in reason), None)
        if not named:
            db.execute("UPDATE stock_movements SET device_id = NULL, reason = %s WHERE id = %s", [reason, move_id])
            continue
        device_id, name, came_in = named
        name = name.split(" (")[0]
        if came_in > at:
            earlier = [d for d in devices if d[2] <= at]
            if not earlier:
                db.execute("UPDATE stock_movements SET device_id = NULL, reason = 'Used on the bench' WHERE id = %s", [move_id])
                continue
            device_id, new_name, _ = rng.choice(earlier)
            reason = reason.replace(name, new_name)
        # The logbook entry of that device closest in time (within two weeks) lists the parts.
        entry = db.execute("""SELECT id FROM asset_log_entries WHERE asset_id = %s
                              AND abs(extract(epoch FROM created_at - %s)) < 14 * 86400
                              ORDER BY abs(extract(epoch FROM created_at - %s)) LIMIT 1""", [device_id, at, at]).fetchone()
        db.execute("UPDATE stock_movements SET device_id = %s, reason = %s, log_entry_id = %s WHERE id = %s",
                   [device_id, reason, entry[0] if entry else None, move_id])
        linked += 1
    return linked


# What the demo parts are, by what their name starts with (the first that fits):
# unit, where they are kept, the least to keep, where they come from.
PART_KINDS = [
    ("Dial cord", "m", "Drawer 7", 5, "new"), ("Resistor kit", "set", "Shelf B", None, "new"), ("Thermal paste", "tube", "Shelf A", 1, "new"),
    ("Solder", "roll", "Shelf A", 1, "new"), ("Contact cleaner", "can", "Shelf A", 1, "new"), ("Valve socket", "pcs", "Drawer 6", 4, "new"),
    ("Valve ", "pcs", "Valve cabinet", 1, "nos"), ("Germanium", "pcs", "Drawer 3", 2, "nos"), ("Transistor", "pcs", "Drawer 3", 4, "new"),
    ("Op-amp", "pcs", "Drawer 4", 4, "new"), ("Regulator", "pcs", "Drawer 4", 2, "new"), ("Timer", "pcs", "Drawer 4", 2, "new"),
    ("Diode", "pcs", "Drawer 4", 20, "new"), ("Zener", "pcs", "Drawer 4", 5, "new"), ("Bridge rectifier", "pcs", "Drawer 4", 2, "new"),
    ("Fuse", "pcs", "Drawer 5", 10, "new"), ("Dial lamp", "pcs", "Drawer 5", 6, "new"), ("Neon lamp", "pcs", "Drawer 5", None, "new"),
    ("Potentiometer", "pcs", "Drawer 6", 2, "new"), ("Trimmer", "pcs", "Drawer 6", None, "new"), ("Relay 12V", "pcs", "Drawer 6", None, "new"),
    ("Drive belt", "pcs", "Drawer 7", 2, "reproduction"), ("Electrolytic", "pcs", "Drawer 1", 6, "new"), ("Can capacitor", "pcs", "Drawer 1", 1, "new"),
    ("Film capacitor", "pcs", "Drawer 2", 10, "new"), ("X2 capacitor", "pcs", "Drawer 2", 4, "new"), ("Mica", "pcs", "Drawer 2", None, "nos"),
    ("Ceramic", "pcs", "Drawer 2", None, "new"), ("Resistor", "pcs", "Drawer 8", 50, "new"), ("Wirewound", "pcs", "Drawer 8", None, "new"),
    ("", "pcs", "Maker box", None, "new"),
]
# Type numbers and equivalents as datasheets and valve handbooks give them.
PART_NUMBERS = {
    "Op-amp NE5532": ("NE5532P", ""), "Op-amp TL072": ("TL072CP", ""), "Regulator LM317T": ("LM317T", ""), "Regulator 7812": ("L7812CV", ""),
    "Timer NE555": ("NE555P", ""), "Diode 1N4007": ("1N4007", ""), "Diode 1N4148": ("1N4148", "1N914"), "Transistor 2N3055": ("2N3055", ""),
    "Transistor MJ15003": ("MJ15003", ""), "Transistor BC547": ("BC547B", "BC550"), "Transistor BC557": ("BC557B", "BC560"),
    "Transistor 2SC1815": ("2SC1815", "KSC1815"), "Transistor 2SA1015": ("2SA1015", "KSA1015"), "Transistor 2SC5200": ("2SC5200", "FJL4315"),
    "Transistor 2SA1943": ("2SA1943", "FJL4215"), "Germanium transistor OC44": ("OC44", ""), "Germanium transistor AC128": ("AC128", ""),
    "Valve ECC83 / 12AX7": ("ECC83", "12AX7, 7025"), "Valve ECC82 / 12AU7": ("ECC82", "12AU7"), "Valve ECC81 / 12AT7": ("ECC81", "12AT7"),
    "Valve EL84 / 6BQ5": ("EL84", "6BQ5"), "Valve EL34 / 6CA7": ("EL34", "6CA7"), "Valve EZ80": ("EZ80", "6V4"), "Valve EZ81": ("EZ81", "6CA4"),
    "Valve EF86": ("EF86", "6267"), "Valve ECL82": ("ECL82", "6BM8"), "Valve ECH81": ("ECH81", "6AJ8"), "Valve EABC80": ("EABC80", "6AK8"),
    "Valve EM84 (magic eye)": ("EM84", "6FG6"), "Valve 6V6GT": ("6V6GT", ""), "Valve 5U4GB": ("5U4GB", "5U4G"),
}
# Where such a part goes ({n}: a number) and what came out there.
PART_SWAPS = [
    ("Electrolytic", "C{n}", "Original electrolytic, high ESR"), ("Can capacitor", "C{n}", "Original can, leaking"), ("Film capacitor", "C{n}", "Paper capacitor, leaky"),
    ("X2 capacitor", "C1, across the mains", "Mains filter capacitor, cracked"), ("Mica", "C{n}", ""), ("Ceramic", "C{n}", "Cracked ceramic"),
    ("Valve socket", "V{v}", "Socket with loose contacts"), ("Valve ", "V{v}", "Weak on the tester"), ("Germanium", "Q{v}", "Noisy"), ("Transistor", "Q{n}", "Shorted"),
    ("Op-amp", "IC{v}", "Noisy"), ("Regulator", "IC{v}", "No output"), ("Timer", "IC{v}", "Dead"), ("Diode", "D{v}", "Shorted"), ("Zener", "D{v}", "Open"),
    ("Bridge rectifier", "BR1", "Original selenium rectifier"), ("Fuse", "F1", "Blown"), ("Dial lamp", "Dial", "Burnt out"), ("Neon lamp", "Front panel", "Flickering"),
    ("Potentiometer", "Volume", "Worn track, scratchy"), ("Trimmer", "VR{v}", "Intermittent"), ("Relay 12V", "RL1", "Burnt contacts"), ("Drive belt", "Capstan", "Belt turned to tar"),
    ("Dial cord", "Tuning", "Snapped cord"), ("Wirewound", "R{n}", "Open"), ("Resistor 1/2W", "R{n}", "Drifted high"),
]


# The stock was used at random; these uses make sense (what the part's name starts with, by
# "brand model"). Any other use is not tied to a repair: no valves in a transistor amplifier.
PARTS_THAT_FIT = {
    "Grundig 5040 W/3D": ("Film capacitor", "Electrolytic capacitor 22µF 450V"),
    "Philips BX998A": ("Electrolytic capacitor 47µF 400V", "Can capacitor"),
    "Nordmende Fidelio": ("Electrolytic capacitor 100µF 450V", "Can capacitor", "Contact cleaner"),
    "Braun T 1000": ("Electrolytic capacitor 1000µF 25V",),
    "Sansui AU-717": ("Wirewound resistor",),
    "Nakamichi Dragon": ("X2 capacitor",),
    "Thorens TD 160": ("Drive belt",),
    "Tektronix 465": ("Electrolytic capacitor 4.7µF",),
    "Collins R-390A": ("Wirewound resistor",),
    "Roland Juno-60": ("Electrolytic capacitor 10µF 50V",),
    "Fender Princeton Reverb": ("Valve socket octal",),
}
# What the finished repairs were cured with, as REPAIR_OUTCOMES tells it; not from the stock:
# (name, part number, how many, unit, place, what came out, origin).
REPAIR_PARTS = {
    "Grundig 5040 W/3D": [("Valve EZ80", "EZ80", 1, "pcs", "Rectifier", "Worn", "nos"), ("Valve ECC85", "ECC85", 1, "pcs", "FM front end", "Worn", "nos"),
                          ("Electrolytic capacitor", "", 2, "pcs", "C12, C13", "Dried out", "new")],
    "Philips BX998A": [("Dial cord", "", 1.5, "m", "Tuning", "Snapped cord", "new"), ("Dial lamp 6.3V", "", 2, "pcs", "Dial", "Open", "new")],
    "Marantz 2270": [("Transistor 2SC1000, matched pair", "2SC1000", 2, "pcs", "Driver stage, left channel", "Original pair, one bad", "nos"),
                     ("Dial lamps, warm-white LED", "", 1, "set", "Dial", "Original lamps", "new")],
    "Technics SU-V8": [("Volume potentiometer", "", 1, "pcs", "Volume", "Worn track, scratchy", "new"), ("Electrolytic capacitor", "", 4, "pcs", "Output coupling", "Originals", "new")],
    "Akai GX-635D": [("Sensing lamp", "", 1, "pcs", "Auto-reverse sensor", "Open", "new")],
    "Sony TC-K777ES": [("Drive belts", "", 1, "set", "Transport", "Gone soft", "new")],
    "Technics SL-1200 MK2": [("Tonearm cable", "", 1, "pcs", "Tonearm", "Original cable", "new")],
    "Hameg HM 203-6": [("Regulator, 12 V", "", 1, "pcs", "Supply board", "No output", "new")],
    "Fluke 8840A": [("Backup battery", "", 1, "pcs", "", "Flat battery", "new")],
    "Klipsch Heresy": [("Tweeter diaphragm", "", 1, "pcs", "Tweeter", "Open voice coil", "new"), ("Crossover capacitors", "", 2, "set", "Both crossovers", "Originals", "new")],
    "Roland TR-606": [("Electrolytic capacitor", "", 1, "pcs", "Accent circuit", "Bad", "new")],
    "Hewlett-Packard HP-35": [("Battery pack", "", 1, "pcs", "Battery compartment", "Leaked pack", "new")],
}


def untie_parts_that_do_not_fit(db, asset_ids) -> int:
    """Uses of stock that make no sense in a demo device (PARTS_THAT_FIT) become uses on the bench."""
    untied = 0
    reasons = [r.format(d="%") for r in USE_REASONS] + ["Last ones used in the %"]  # as the demo words them; nobody else's
    for move, device, part in db.execute("""SELECT m.id, d.brand || ' ' || d.model, p.name FROM stock_movements m
                                            JOIN assets p ON p.id = m.asset_id JOIN assets d ON d.id = m.device_id
                                            WHERE m.asset_id = ANY(%(ids)s) AND m.device_id = ANY(%(ids)s) AND d.kind = 'device'
                                              AND m.delta < 0 AND m.reason LIKE ANY(%(reasons)s)""", {"ids": asset_ids, "reasons": reasons}).fetchall():
        if not part.startswith(PARTS_THAT_FIT.get(device, ("-",))):
            untied += db.execute("UPDATE stock_movements SET device_id = NULL, log_entry_id = NULL, reason = 'Used on the bench' WHERE id = %s", [move]).rowcount
    return untied


def seed_parts(db, workshop_id, asset_ids) -> tuple[int, int]:
    """(Re)set what the demo parts are and the lines of the demo entries' parts (from the stock they used, and REPAIR_PARTS), and show them to visitors."""
    untie_parts_that_do_not_fit(db, asset_ids)
    for old in ("Dial cord, nylon 0.6mm (metres)", "Resistor kit 1/4W (sets)", "Thermal paste (tubes)", "Solder 60/40 0.7mm (reels)"):  # said by the unit now
        db.execute("UPDATE assets SET name = %s WHERE id = ANY(%s) AND kind = 'part' AND name = %s", [old[: old.rindex(" (")], asset_ids, old])
    parts = db.execute("SELECT id, name FROM assets WHERE id = ANY(%s) AND kind = 'part'", [asset_ids]).fetchall()
    for part_id, name in parts:
        _, unit, location, least, origin = next(k for k in PART_KINDS if name.startswith(k[0]))
        number, equivalents = PART_NUMBERS.get(name, ("", ""))
        db.execute("""UPDATE assets SET unit = %s, location = %s, min_stock = %s, origin = %s, part_number = %s, equivalents = %s WHERE id = %s""",
                   [unit, location, least, origin, number, equivalents, part_id])
    # Only the demo's own entries: what somebody wrote on a demo item stays as they wrote it.
    entries = [r[0] for r in db.execute("""SELECT id FROM asset_log_entries WHERE asset_id = ANY(%s)
                                           AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s""", [asset_ids, MARK_US]).fetchall()]
    db.execute("DELETE FROM asset_log_parts WHERE entry_id = ANY(%s)", [entries])
    used = db.execute("""SELECT m.log_entry_id, m.device_id, p.id, p.name, p.part_number, -sum(m.delta), p.unit, p.origin, min(m.id)
                         FROM stock_movements m JOIN assets p ON p.id = m.asset_id
                         WHERE m.device_id = ANY(%s) AND m.log_entry_id = ANY(%s) AND m.delta < 0
                         GROUP BY 1, 2, 3 ORDER BY min(m.id)""", [asset_ids, entries]).fetchall()
    maker = {r[0] for r in db.execute("SELECT id FROM assets WHERE id = ANY(%s) AND kind = 'project'", [asset_ids]).fetchall()}
    for entry, item, part_id, name, number, many, unit, origin, move in used:
        place, removed = "", ""
        if item not in maker:  # a project has nothing to take out
            _, place, removed = next((s for s in PART_SWAPS if name.startswith(s[0])), ("", "", ""))
            first = 1 + move * 7 % 38
            n = ", C".join(str(first + i) for i in range(min(int(many), 4))) if place == "C{n}" else str(first)
            place = place.format(n=n, v=1 + move % 7)
        db.execute("""INSERT INTO asset_log_parts (entry_id, asset_id, part_id, name, part_number, quantity, unit, place, removed, origin)
                      VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""", [entry, item, part_id, name, number, many, unit, place, removed, origin])
    made = len(used)
    for model, lines in REPAIR_PARTS.items():
        entry = db.execute("""SELECT e.id, e.asset_id FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id
                              WHERE e.id = ANY(%s) AND a.status = 'done' AND a.brand || ' ' || a.model = %s AND e.status = 'in_repair' ORDER BY e.worked_at LIMIT 1""",
                           [entries, model]).fetchone()
        for line in lines if entry else []:
            db.execute("""INSERT INTO asset_log_parts (entry_id, asset_id, name, part_number, quantity, unit, place, removed, origin)
                          VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s)""", [*entry, *line])
            made += 1
    db.execute("UPDATE workshops SET show_parts = true WHERE id = %s", [workshop_id])
    return len(parts), made


# Datasheets for the demo parts that have a type number (EM84, AC128, 1N4148,
# NE5532): letters and digits mixed, not a value like 100V.
TYPE_NUMBER = re.compile(r"\b(?=[A-Z0-9-]*\d)(?=[A-Z0-9-]*[A-Z])[A-Z0-9][A-Z0-9-]{2,}\b")


def type_number(name: str) -> str:
    for tok in TYPE_NUMBER.findall(name):
        if not re.fullmatch(r"\d+[VWAF]", tok):
            return tok
    return ""


def seed_documents(db, asset_ids, owner, rng) -> int:
    """(Re)set links to documents on the demo items: search pages that always work
    (no invented addresses, no stand-in PDFs). Manuals are shown to visitors, and so on
    the pages of their models."""
    from urllib.parse import quote_plus
    db.execute("""DELETE FROM media m USING assets a WHERE a.id = ANY(%s) AND m.content_id = a.content_id
                  AND m.role = 'document'""", [asset_ids])
    rows = db.execute("SELECT id, kind, name, brand, model, created_at FROM assets WHERE id = ANY(%s) ORDER BY id", [asset_ids]).fetchall()
    total = 0
    for asset_id, kind, name, brand, model, created in rows:
        links = []
        if kind == "device" and rng.random() < 0.7:
            links.append(("Service manual (Internet Archive search)",
                          f"https://archive.org/search?query={quote_plus(f'{brand} {model} service manual')}"))
        elif kind == "tool" and rng.random() < 0.5:
            links.append(("User manual (Internet Archive search)",
                          f"https://archive.org/search?query={quote_plus(f'{brand} {model} manual')}"))
        elif kind == "part" and type_number(name) and "socket" not in name.lower():
            links.append((f"{type_number(name)} datasheet (alldatasheet.com search)",
                          f"https://www.alldatasheet.com/view.jsp?Searchword={quote_plus(type_number(name))}"))
        for title, url in links:
            at = created + timedelta(hours=rng.uniform(1, 72))
            db.execute("""INSERT INTO media (content_id, role, caption, url, public, created_by, created_at)
                          SELECT content_id, 'document', %s, %s, %s, %s, %s FROM assets WHERE id = %s""",
                       [title, url, kind != "part", owner, at.replace(microsecond=MARK_US), asset_id])
            total += 1
    return total


# Tools used in the demo logbook: what an entry says -> the models of the tools for it.
TOOLS_FOR = [
    ("variac with a lamp limiter", ["TDGC2-1KVA", ""]),  # "" = the home-made dim-bulb tester
    ("supply rail measures", ["87V"]), ("HT rail measures", ["87V"]),
    ("Valve tester", ["600A"]), ("ESR meter", ["ESR70"]),
    ("cracked resistor", ["Slimline 3", "87V"]),
    ("Recapped the power supply", ["FX-888D", "FR-301"]),
    ("Replaced the rectifier", ["WE1010", "LC53"]),
    ("Reflowed the joints", ["FX-888D", "Slimline 3"]),
    ("fuse holder fitted", ["WE1010", "87V"]),
    ("Soak test", ["2465B"]), ("Aligned the IF", ["SDG1032X", "2465B"]),
    ("Listening test at full volume", ["DS1054Z"]), ("Checked the bias", ["87V"]),
    ("Ran it on the bench", ["STE 500"]), ("Measured all resistors", ["17B+"]),
]


def seed_tools_used(db, asset_ids) -> int:
    """(Re)set the tools used in the demo logbook entries (by what each entry says)."""
    db.execute("DELETE FROM asset_log_tools WHERE asset_id = ANY(%s)", [asset_ids])
    tools = {}
    for tid, model, name in db.execute("SELECT id, model, name FROM assets WHERE id = ANY(%s) AND kind = 'tool'", [asset_ids]).fetchall():
        tools[model if model else name] = tid
    tools[""] = tools.get("Dim-bulb tester")
    entries = db.execute("""SELECT e.id, e.asset_id, e.body, e.created_at FROM asset_log_entries e
                            JOIN assets a ON a.id = e.asset_id WHERE e.asset_id = ANY(%s) AND a.kind = 'device'""", [asset_ids]).fetchall()
    total = 0
    for entry_id, asset_id, body, at in entries:
        for text, models in TOOLS_FOR:
            if text in body:
                for m in models:
                    tid = tools.get(m)
                    if tid:
                        db.execute("""INSERT INTO asset_log_tools (entry_id, asset_id, tool_id, created_at)
                                      VALUES (%s,%s,%s,%s) ON CONFLICT DO NOTHING""", [entry_id, asset_id, tid, at])
                        total += 1
    return total


# Maker parts (for the projects), with their starting stock.
MAKER_PARTS = [
    ("ESP32 DevKit v1", 3), ("Arduino Nano (ATmega328P)", 4), ("ESP8266 D1 mini", 2), ("BME280 sensor module", 0),
    ("DHT22 sensor", 2), ("SSD1306 OLED 0.96in (I2C)", 2), ("Relay module 5 V, 1 channel", 3), ("Capacitive soil moisture sensor", 1),
    ("Mini water pump 5 V", 0), ("WS2812B LED strip, 60/m (1 m)", 1), ("DS3231 RTC module", 1), ("INA219 current sensor", 1),
    ("TP4056 Li-ion charger module", 2), ("Breadboard 830 points", 3), ("Jumper wires, 40 pcs", 5), ("Reed switch", 4),
]

# Projects: name, status, notes, logbook [(days after start, status or None, text, parts [(name, n)], tools [model])], BOM [(part, n)].
PROJECTS = [
    ("Weather station", "building", "ESP32 with a BME280 and an OLED, on a Li-ion cell. Posts to the home server every 10 minutes.",
     [(0, "idea", "Started from the old DHT22 sketch. Want pressure too, so a BME280.", [], []),
      (6, "waiting_parts", "Ordered the BME280; the one in the drawer was a BMP280 (no humidity).", [], []),
      (19, "breadboard", "Wiring on the breadboard:\n```\nBME280  SDA -> GPIO21  SCL -> GPIO22\nOLED    SDA -> GPIO21  SCL -> GPIO22 (0x3C)\n```", [("ESP32 DevKit v1", 1), ("SSD1306 OLED 0.96in (I2C)", 1), ("Breadboard 830 points", 1)], ["87V"]),
      (24, None, "First readings over serial:\n```\nT=23.4C  H=48%  P=1012.6hPa\n```\nHumidity is 5% high next to the reference: check `bme.setSampling()`.", [], ["DS1054Z"]),
      (33, "building", "Moving to perfboard. Charger module in; the cell lasts about 9 days so far.", [("TP4056 Li-ion charger module", 1)], ["FX-888D"])],
     [("ESP32 DevKit v1", 1), ("BME280 sensor module", 1), ("SSD1306 OLED 0.96in (I2C)", 1), ("TP4056 Li-ion charger module", 1), ("Jumper wires, 40 pcs", 1)]),
    ("Plant watering timer", "waiting_parts", "Arduino Nano, a capacitive soil sensor and a relay for a small pump. Waters when the soil reads dry.",
     [(0, "idea", "For the balcony tomatoes. Capacitive sensor, the resistive ones corrode.", [], []),
      (3, "breadboard", "Sensor reads about 520 dry, 260 in water. Threshold at 430 for now.", [("Arduino Nano (ATmega328P)", 1), ("Capacitive soil moisture sensor", 1)], ["87V"]),
      (8, "waiting_parts", "Two more sensors and the pumps on order: one per pot.", [], [])],
     [("Arduino Nano (ATmega328P)", 1), ("Capacitive soil moisture sensor", 3), ("Relay module 5 V, 1 channel", 1), ("Mini water pump 5 V", 2)]),
    ("LED matrix clock", "testing", "WS2812B strip folded into a 5 x 12 grid, a DS3231 for the time, a Nano driving it.",
     [(0, "breadboard", "FastLED test pattern runs; 60 LEDs at full white draw 3.1 A, so brightness capped at 40%.", [("Arduino Nano (ATmega328P)", 1), ("WS2812B LED strip, 60/m (1 m)", 1)], ["DP832"]),
      (9, "building", "RTC added. Pins:\n```\nD6   LED data (330 ohm in series)\nA4   DS3231 SDA\nA5   DS3231 SCL\n```", [("DS3231 RTC module", 1)], ["FX-888D"]),
      (21, "testing", "Running on the shelf for a week: 2 s fast after 7 days. Good enough.", [], [])],
     [("Arduino Nano (ATmega328P)", 1), ("WS2812B LED strip, 60/m (1 m)", 1), ("DS3231 RTC module", 1)]),
    ("Bench power meter", "breadboard", "INA219 between the bench supply and the circuit, readings on an OLED: volts, amps, mWh.",
     [(0, "idea", "To see what the Arduino projects really draw.", [], []),
      (5, "breadboard", "Works up to 3.2 A with the 0.1 ohm shunt. Calibrated against the Fluke: within 1%.", [("INA219 current sensor", 1), ("Arduino Nano (ATmega328P)", 1)], ["87V", "DP832"])],
     [("INA219 current sensor", 1), ("Arduino Nano (ATmega328P)", 1), ("SSD1306 OLED 0.96in (I2C)", 1)]),
    ("Garage door sensor", "idea", "A D1 mini and a reed switch: tells the phone whether the garage door is open.",
     [(0, "idea", "Reed switch on the door frame, magnet on the door. MQTT to the home server.", [], [])],
     [("ESP8266 D1 mini", 1), ("Reed switch", 1)]),
    ("Transistor tester kit", "working", "The common ATmega328 component tester kit, built for the bench.",
     [(0, "building", "Kit soldered in an evening. Check the electrolytic orientation twice: the silkscreen is wrong.", [], ["FX-888D"]),
      (2, "working", "Self-test passed; reads a BC547 as NPN, hFE 290. Into a 3D-printed case.", [], [])],
     []),
]


def seed_projects(db, workshop_id, owner, rng) -> int:
    """Add the demo maker parts and projects (with logbooks, parts and tools used, and BOMs), once."""
    now = db.execute("SELECT now()").fetchone()[0]
    marked = lambda t: t.replace(microsecond=MARK_US)
    demo_ids = lambda kind: {name: aid for aid, name in db.execute(
        """SELECT id, name FROM assets WHERE workshop_id = %s AND kind = %s
           AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s""", [workshop_id, kind, MARK_US]).fetchall()}
    if demo_ids("project"):
        return 0
    parts = demo_ids("part")
    for name, qty in MAKER_PARTS:
        if name in parts:
            continue
        created = now - timedelta(days=rng.uniform(150, 200))
        pid = db.execute("""INSERT INTO assets (workshop_id, kind, field, name, quantity, created_by, created_at, updated_at)
                            VALUES (%s,'part','electronics',%s,%s,%s,%s,%s) RETURNING id""", [workshop_id, name, qty, owner, marked(created), created]).fetchone()[0]
        if qty:
            db.execute("INSERT INTO stock_movements (asset_id, delta, reason, created_by, created_at) VALUES (%s,%s,'Starting stock',%s,%s)",
                       [pid, qty, owner, created])
        parts[name] = pid
    tools = {model: tid for tid, model in db.execute(
        "SELECT id, model FROM assets WHERE workshop_id = %s AND kind = 'tool' AND model <> ''", [workshop_id]).fetchall()}
    made = 0
    for name, status, notes, log, bom in PROJECTS:
        span = log[-1][0] if log else 0
        start = now - timedelta(days=span + rng.uniform(3, 40))
        pid = db.execute("""INSERT INTO assets (workshop_id, kind, field, name, notes, status, created_by, created_at, updated_at)
                            VALUES (%s,'project','electronics',%s,%s,%s,%s,%s,%s) RETURNING id""",
                         [workshop_id, name, notes, status, owner, marked(start), start]).fetchone()[0]
        last = start
        for day, st, text, used, tool_models in log:
            at = min(start + timedelta(days=day, hours=rng.uniform(18, 23)), now - timedelta(hours=1))
            eid = db.execute("""INSERT INTO asset_log_entries (asset_id, body, status, created_by, created_at, updated_at)
                                VALUES (%s,%s,%s,%s,%s,%s) RETURNING id""", [pid, text, st, owner, marked(at), at]).fetchone()[0]
            for part_name, n in used:
                db.execute("""INSERT INTO stock_movements (asset_id, delta, reason, device_id, log_entry_id, created_by, created_at)
                              VALUES (%s,%s,%s,%s,%s,%s,%s)""", [parts[part_name], -n, text.split("\n")[0][:200], pid, eid, owner, at])
                db.execute("UPDATE assets SET quantity = quantity - %s WHERE id = %s", [n, parts[part_name]])
            for m in tool_models:
                if m in tools:
                    db.execute("INSERT INTO asset_log_tools (entry_id, asset_id, tool_id, created_at) VALUES (%s,%s,%s,%s) ON CONFLICT DO NOTHING",
                               [eid, pid, tools[m], at])
            last = at
        for part_name, n in bom:
            db.execute("INSERT INTO asset_bom (asset_id, part_id, quantity, created_at) VALUES (%s,%s,%s,%s)", [pid, parts[part_name], n, start])
        db.execute("UPDATE assets SET updated_at = %s WHERE id = %s", [last, pid])
        made += 1
    return made


# Open repairs and the parts they still need (their "Parts needed"): some in
# stock, some short, so the shopping list has repairs on it too.
PARTS_NEEDED = {
    "Collins R-390A": [("Electrolytic capacitor 47µF 400V", 6), ("Can capacitor 50+50µF 450V", 2), ("Valve 6V6GT", 1)],
    "Hewlett-Packard 8640B": [("Electrolytic capacitor 1000µF 25V", 4), ("Regulator LM317T", 2)],
    "McIntosh C28": [("Film capacitor 0.1µF 630V", 10), ("Contact cleaner, DeoxIT D5", 1), ("Dial lamp 8V 50mA (wedge)", 6)],
    "Quad II": [("Valve EL34 / 6CA7", 4), ("Valve EZ80", 1), ("Electrolytic capacitor 22µF 450V", 4), ("X2 capacitor 0.1µF 275V", 1)],
    "Revox A77": [("Drive belt 2.5mm square, assorted", 2), ("Electrolytic capacitor 470µF 63V", 4), ("Transistor 2SC1815", 6)],
    "Sansui AU-717": [("Transistor 2SC5200", 2), ("Transistor 2SA1943", 2), ("Electrolytic capacitor 10µF 50V", 12), ("Fuse 1A slow-blow 5x20", 2)],
    "Telefunken Opus 7": [("Valve ECH81", 1), ("Valve EZ80", 1), ("Dial cord, nylon 0.6mm", 2), ("Ceramic capacitor 0.01µF 1kV", 4)],
    "Tektronix 465": [("Electrolytic capacitor 4.7µF 63V", 8), ("Transistor MJ15003", 1)],
}


def seed_parts_needed(db, workshop_id) -> int:
    """(Re)set the parts needed of the demo devices that are not done yet."""
    now = db.execute("SELECT now()").fetchone()[0]
    rows = db.execute(
        """SELECT id, name, kind, status FROM assets WHERE workshop_id = %s AND kind IN ('device', 'part')
           AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s""", [workshop_id, MARK_US]).fetchall()
    parts = {name: aid for aid, name, kind, _ in rows if kind == "part"}
    devices = {name: (aid, status) for aid, name, kind, status in rows if kind == "device"}
    made = 0
    for name, lines in PARTS_NEEDED.items():
        if name not in devices or devices[name][1] == "done":
            continue
        did = devices[name][0]
        db.execute("DELETE FROM asset_bom WHERE asset_id = %s", [did])
        for part_name, n in lines:
            if part_name in parts:
                db.execute("INSERT INTO asset_bom (asset_id, part_id, quantity, created_at) VALUES (%s,%s,%s,%s)", [did, parts[part_name], n, now])
                made += 1
    return made


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("slug")
    ap.add_argument("--remove", action="store_true", help="delete the demo data this script added")
    ap.add_argument("--units", action="store_true", help="(re)set the units of the demo tools only")
    ap.add_argument("--calibrations", action="store_true", help="(re)set when the demo tools were calibrated only")
    ap.add_argument("--owners", action="store_true", help="(re)set the owners of the demo devices only")
    ap.add_argument("--log", action="store_true", help="(re)write the logbooks of the demo devices and tools only")
    ap.add_argument("--parts-used", action="store_true", help="link the demo parts' uses to their devices only")
    ap.add_argument("--documents", action="store_true", help="(re)set the document links of the demo items only")
    ap.add_argument("--tools-used", action="store_true", help="(re)set the tools used in the demo logbook only")
    ap.add_argument("--projects", action="store_true", help="add the demo maker parts and projects only (once)")
    ap.add_argument("--parts-needed", action="store_true", help="(re)set the parts needed of the demo repairs only")
    ap.add_argument("--services", action="store_true", help="(re)make the demo services, with the demo repairs under them, only")
    ap.add_argument("--outcomes", action="store_true", help="(re)set how the finished demo repairs ended only")
    ap.add_argument("--parts", action="store_true", help="(re)set what the demo parts are and what the demo entries took out and fitted, shown to visitors, only")
    ap.add_argument("--jobs", action="store_true", help="(re)split the bigger demo repairs into jobs, with hours and costs, only")
    ap.add_argument("--readings", action="store_true", help="(re)set what was measured on the bigger demo repairs, and their checklists, only (after --jobs)")
    args = ap.parse_args()

    with psycopg.connect(database_url(), options="-c search_path=app") as db:
        row = db.execute(
            "SELECT w.id, m.user_id FROM workshops w JOIN workshop_members m ON m.workshop_id = w.id AND m.role = 'owner' WHERE w.slug = %s",
            [args.slug],
        ).fetchone()
        if not row:
            sys.exit(f"No workshop with the slug {args.slug!r}.")
        workshop_id, owner = row

        demo = """SELECT id FROM assets WHERE workshop_id = %(w)s
                  AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %(mark)s"""
        existing = [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()]
        log_photos = db.execute("""SELECT count(*) FROM media m JOIN asset_log_entries e ON e.content_id = m.content_id
                                   WHERE e.asset_id = ANY(%s) AND m.role = 'photo'""", [existing]).fetchone()[0]
        if log_photos and (args.remove or args.log):
            sys.exit(f"The demo logbook has {log_photos} photos. Remove them first, with their files:\n"
                     f"  cd services/api && API_DEBUG=true go run ./cmd/seed-photos -remove-log -workshop {args.slug}")
        if args.remove:
            photos = db.execute("""SELECT count(*) FROM media m JOIN assets a ON a.content_id = m.content_id
                                   WHERE a.id = ANY(%s) AND m.role = 'photo'""", [existing]).fetchone()[0]
            if photos:
                sys.exit(f"The demo items have {photos} photos. Remove them first, with their files:\n"
                         f"  cd services/api && API_DEBUG=true go run ./cmd/seed-photos -remove -workshop {args.slug}")
            db.execute("DELETE FROM assets WHERE id = ANY(%s)", [existing])
            db.execute("""DELETE FROM workshop_services WHERE workshop_id = %s
                          AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s""", [workshop_id, MARK_US])
            print(f"Removed {len(existing)} demo items from {args.slug}.")
            return
        if args.services:
            n, linked = seed_services(db, workshop_id)
            print(f"Made {n} demo services in {args.slug}, with {linked} demo repairs under them.")
            return
        if args.outcomes:
            n = seed_outcomes(db, existing)
            print(f"Set how {n} demo repairs of {args.slug} ended.")
            return
        if args.parts:
            n, lines = seed_parts(db, workshop_id, existing)
            print(f"Described {n} demo parts of {args.slug} and {lines} lines of parts in its logbooks; visitors see them.")
            return
        if args.jobs:
            n, costs = seed_jobs(db, workshop_id, existing, owner, random.Random(f"a09f-jobs-{args.slug}"))
            print(f"Made {n} jobs and {costs} costs on the demo repairs of {args.slug}.")
            return
        if args.readings:
            n, lists = seed_readings(db, existing, owner)
            print(f"Made {n} sheets of readings and {lists} checklists on the demo repairs of {args.slug}.")
            return
        if args.units:
            n = seed_units(db, existing)
            seed_calibrations(db, existing, owner)
            print(f"Set {n} units on the demo tools of {args.slug}.")
            return
        if args.calibrations:
            n = seed_calibrations(db, existing, owner)
            print(f"Wrote down {n} calibrations of the demo tools of {args.slug}.")
            return
        if args.parts_needed:
            n = seed_parts_needed(db, workshop_id)
            print(f"Set {n} parts needed on the open demo repairs of {args.slug}.")
            return
        if args.projects:
            n = seed_projects(db, workshop_id, owner, random.Random(f"a09f-projects-{args.slug}"))
            print(f"Added {n} demo projects to {args.slug}." if n else f"{args.slug} already has its demo projects.")
            return
        if args.tools_used:
            n = seed_tools_used(db, existing)
            print(f"Put {n} tools on demo logbook entries of {args.slug}.")
            return
        if args.documents:
            n = seed_documents(db, existing, owner, random.Random(f"a09f-docs-{args.slug}"))
            print(f"Added {n} document links to the demo items of {args.slug}.")
            return
        if args.parts_used:
            n = seed_parts_used(db, existing, random.Random(f"a09f-parts-{args.slug}"))
            print(f"Linked {n} uses of demo parts to their devices in {args.slug}.")
            return
        if args.log:
            now = db.execute("SELECT now()").fetchone()[0]
            n = seed_log(db, existing, owner, now, random.Random(f"a09f-log-{args.slug}"))
            print(f"Wrote {n} logbook entries on the demo items of {args.slug}.")
            return
        if args.owners:
            n = seed_owners(db, existing)
            print(f"Gave {n} demo devices of {args.slug} an owner.")
            return
        if existing:
            sys.exit(f"{args.slug} already has {len(existing)} demo items. Run with --remove first.")

        rng = random.Random(f"a09f-demo-{args.slug}")
        # The database's clock, not this machine's: they can differ (Docker on macOS drifts).
        now = db.execute("SELECT now()").fetchone()[0]
        start = now - timedelta(days=330)

        def when(after: datetime) -> datetime:
            """A random moment between `after` and now (never in the future)."""
            span = max((now - after).total_seconds(), 0)
            return min(after + timedelta(seconds=rng.uniform(0, span)), now)

        def marked(t: datetime) -> datetime:
            return t.replace(microsecond=MARK_US)

        def serial() -> str:
            return rng.choice(["", "", f"{rng.randint(10000, 999999)}", f"B{rng.randint(100000, 999999)}", f"{rng.randint(1000, 9999)}-{rng.randint(100, 999)}"])

        # The workshop has to exist before its first item.
        db.execute("UPDATE workshops SET created_at = LEAST(created_at, %s) WHERE id = %s", [start - timedelta(days=3), workshop_id])

        def add(kind, name, brand, model, year, serial, notes, status, quantity, created, updated):
            return db.execute(
                """INSERT INTO assets (workshop_id, kind, field, name, brand, model, year, serial, notes, status, quantity,
                                        created_by, created_at, updated_at)
                   VALUES (%s,%s,'electronics',%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s) RETURNING id""",
                [workshop_id, kind, name, brand, model, year, serial, notes, status, quantity, owner, marked(created), updated],
            ).fetchone()[0]

        devices = []
        for i, (name, brand, model, year, status, notes) in enumerate(DEVICES):
            created = when(start)
            # Finished jobs were updated a while after they came in; open ones recently.
            updated = when(created) if status == "done" else max(created, now - timedelta(days=rng.uniform(0, 21)))
            add("device", f"{brand} {model}" if name not in ("Speaker pair",) else f"{brand} {model} ({name.lower()})",
                brand, model, year, serial(), notes, status, None, created, updated)
            devices.append(f"{brand} {model}")

        for i, (name, brand, model, year, notes) in enumerate(TOOLS):
            created = when(start)
            add("tool", f"{brand} {model} {name.lower()}".strip() if brand else name, brand, model, year,
                serial(), notes, None, None, created, created)

        tools = [r[0] for r in db.execute("SELECT id FROM assets WHERE workshop_id = %s AND kind = 'tool'", [workshop_id]).fetchall()]
        seed_units(db, tools)
        seed_calibrations(db, tools, owner)
        seed_owners(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()])
        seed_log(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()], owner, now, rng)
        seed_services(db, workshop_id)

        movements = 0
        out_of_stock = 0
        for name, stock in PARTS:
            created = when(start)
            moves = [(created, stock, "First order")]
            qty = stock
            t = created
            for _ in range(rng.randint(1, 6)):
                t = when(t)
                if qty > 0 and rng.random() < 0.75:
                    use = max(1, min(qty, round(stock * rng.uniform(0.05, 0.35))))
                    qty -= use
                    moves.append((t, -use, rng.choice(USE_REASONS).format(d=rng.choice(devices))))
                else:
                    more = max(1, round(stock * rng.uniform(0.3, 1.0)))
                    qty += more
                    moves.append((t, more, "Reordered"))
            if rng.random() < 0.08 and qty > 0:  # a few run out
                t = when(t)
                moves.append((t, -qty, f"Last ones used in the {rng.choice(devices)}"))
                qty = 0
            out_of_stock += qty == 0
            asset = add("part", name, "", "", None, "", "", None, qty, created, moves[-1][0])
            for at, delta, reason in moves:
                db.execute(
                    "INSERT INTO stock_movements (asset_id, delta, reason, created_by, created_at) VALUES (%s,%s,%s,%s,%s)",
                    [asset, delta, reason, owner, at],
                )
                movements += 1

        statuses = {}
        for d in DEVICES:
            statuses[d[4]] = statuses.get(d[4], 0) + 1
        seed_parts_used(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()], rng)
        seed_documents(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()], owner, rng)
        seed_tools_used(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()])
        seed_projects(db, workshop_id, owner, rng)
        seed_parts_needed(db, workshop_id)
        seed_parts(db, workshop_id, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()])
        seed_outcomes(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()])
        seed_jobs(db, workshop_id, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()], owner, rng)
        seed_readings(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()], owner)
        print(f"Seeded {args.slug}: {len(DEVICES)} devices {statuses}, {len(TOOLS)} tools, "
              f"{len(PARTS)} parts ({out_of_stock} out of stock, {movements} stock movements).")


if __name__ == "__main__":
    main()
