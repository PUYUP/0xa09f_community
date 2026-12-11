#!/usr/bin/env python3
"""
Fill a workshop's inventory with realistic demo data: a hobbyist's vintage
electronics bench, about a year of activity. Development databases only.

    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --remove
    uv run --with "psycopg[binary]" scripts/seed_demo_workshop.py 0xa09f-lab-hsyx --owners

- 32 devices (being repaired or restored, with a status and notes); about
  two in three belong to someone else (owner, address, contact: invented,
  with reserved example phone numbers and example.org addresses), the rest
  are the workshop's own collection;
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
    ("Drive belt 2.5mm square, assorted", 1), ("Dial cord, nylon 0.6mm (metres)", 20), ("Potentiometer 1M log", 6),
    ("Potentiometer 50k log, dual", 4), ("Trimmer 10k", 20), ("Relay 12V DPDT", 6), ("Resistor kit 1/4W (sets)", 2),
    ("Resistor 1/2W, carbon film, assorted", 300), ("Wirewound resistor 5W 10Ω", 10), ("Valve socket B9A (noval)", 10),
    ("Valve socket octal", 6), ("Thermal paste (tubes)", 3), ("Contact cleaner, DeoxIT D5", 2), ("Solder 60/40 0.7mm (reels)", 3),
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


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("slug")
    ap.add_argument("--remove", action="store_true", help="delete the demo data this script added")
    ap.add_argument("--units", action="store_true", help="(re)set the units of the demo tools only")
    ap.add_argument("--owners", action="store_true", help="(re)set the owners of the demo devices only")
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
        if args.remove:
            photos = db.execute("SELECT count(*) FROM asset_photos WHERE asset_id = ANY(%s)", [existing]).fetchone()[0]
            if photos:
                sys.exit(f"The demo items have {photos} photos. Remove them first, with their files:\n"
                         f"  cd services/api && API_DEBUG=true go run ./cmd/seed-photos -remove -workshop {args.slug}")
            db.execute("DELETE FROM assets WHERE id = ANY(%s)", [existing])
            print(f"Removed {len(existing)} demo items from {args.slug}.")
            return
        if args.units:
            n = seed_units(db, existing)
            print(f"Set {n} units on the demo tools of {args.slug}.")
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
                """INSERT INTO assets (workshop_id, kind, name, brand, model, year, serial, notes, status, quantity,
                                        created_by, created_at, updated_at)
                   VALUES (%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s) RETURNING id""",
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

        seed_units(db, [r[0] for r in db.execute("SELECT id FROM assets WHERE workshop_id = %s AND kind = 'tool'", [workshop_id]).fetchall()])
        seed_owners(db, [r[0] for r in db.execute(demo, {"w": workshop_id, "mark": MARK_US}).fetchall()])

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
        print(f"Seeded {args.slug}: {len(DEVICES)} devices {statuses}, {len(TOOLS)} tools, "
              f"{len(PARTS)} parts ({out_of_stock} out of stock, {movements} stock movements).")


if __name__ == "__main__":
    main()
