#!/usr/bin/env python3
"""
Community demo data around a demo workshop (Teknisia): other hobbyists who
comment, answer help requests and keep benches of their own, so the
discussions, Help wanted / Solved, the Feed, device model pages, working
notes and reputation have something to show.

    uv run --with "psycopg[binary]" scripts/seed_demo_community.py 0xbit
    uv run --with "psycopg[binary]" scripts/seed_demo_community.py 0xbit --remove
    uv run --with "psycopg[binary]" scripts/seed_demo_community.py 0xbit --conversations

Adds:
- six demo people (profiles only, ids from 900001; no email, so no mail and
  no sign-in) and three public workshops of theirs, with repairs of the
  same models as the demo workshop (model pages);
- comments and replies on the demo workshop's logbook entries and
  discussions, likes, answers marked as helped;
- help requests (threads in the discussion): solved by an answer, open with
  an answer, open with none; one on a demo person's bench solved too;
- with --conversations: first private conversations, demo people asking the
  workshop about its services (seed_demo_workshop.py --services), answered
  by its owner (they go with --remove too);
- drafts still being written (Notes with timed lines): the owner's on one
  repair, one of a demo person's;
everything dated over the last weeks. Only the workshop's demo items are
touched (created by scripts/seed_demo_workshop.py: created_at microseconds
424242); nothing real is changed. Rows added here carry their own mark
(created_at microseconds 434343), so --remove deletes exactly them.
Reads DATABASE_URL from .env (or the environment).
"""

import argparse
import os
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path

import psycopg

ROOT = Path(__file__).resolve().parent.parent
WORKSHOP_MARK = 424242  # the demo workshop's own demo rows
MARK = 434343  # what this script adds
FIRST_ID = 900001

PEOPLE = [
    # id, handle, name, bio
    (900001, "marta_valves", "Marta Kowalski", "Valve radios and amplifiers, restored one capacitor at a time. Kraków."),
    (900002, "dave_bench", "Dave Henderson", "Retired TV engineer. Scopes, signal generators and the odd tape deck. Leeds."),
    (900003, "kenji_tapes", "Kenji Mori", "Reel-to-reel and cassette decks. Osaka."),
    (900004, "lucia_makes", "Lucía Ferrer", "Arduino gadgets, synth repairs, too many breadboards. Barcelona."),
    (900005, "olu_fixes", "Olu Adeyemi", "Hi-fi repairs, mostly 70s Japanese receivers. Lagos."),
    (900006, "sven_rf", "Sven Lindqvist", "Shortwave receivers and RF test gear. Gothenburg."),
]
P = {h: i for i, h, _, _ in PEOPLE}

# The demo people's own benches: repairs of models the demo workshop has too.
BENCHES = [
    ("dave_bench", "hendersons-bench", "Henderson's Bench", "Test gear and the odd radio, in a garage in Leeds.", 160, [
        ("Tektronix 465", "Tektronix", "465", 1974, "done", [
            (150, "received", "Bought as faulty: no trace, fan runs."),
            (140, "in_repair", "Low-voltage supply: the -15 V rail was at -9 V. Replaced C1442 and the regulator transistor."),
            (120, "done", "Trace back, calibrated against the reference. Both sweeps fine."),
        ]),
        ("Revox A77", "Revox", "A77", 1970, "in_repair", [
            (60, "received", "From a house clearance. Runs, but slow on the left reel."),
            (25, "in_repair", "New capstan belt. Left spooling motor still weak."),
        ]),
        ("Marantz 2270", "Marantz", "2270", 1972, "testing", [
            (40, "received", "Dial lamps out, crackling on the right channel."),
            (12, "testing", "Cleaned all switches and pots, new lamps. Soak test this week."),
        ]),
    ]),
    ("marta_valves", "marta-valve-corner", "Marta's Valve Corner", "Valve radios and amplifiers from the 50s, restored to play every day.", 200, [
        ("Grundig 5040 W/3D", "Grundig", "5040 W/3D", 1957, "done", [
            (180, "received", "Hum on all bands, the magic eye dim."),
            (170, "in_repair", "Recapped the supply, new EM34."),
            (165, "done", "Plays beautifully on FM. Aligned the IF."),
        ]),
        ("Leak Stereo 20", "Leak", "Stereo 20", 1959, "in_repair", [
            (45, "received", "One channel weak."),
            (20, "in_repair", "Replaced the coupling caps, the EL84s were tired. New quad on order."),
        ]),
        ("Braun T 1000", "Braun", "T 1000", 1963, "diagnosing", [
            (9, "received", "Shortwave bands dead, MW fine."),
            (3, "diagnosing", "Band switch contacts cleaned, still nothing above 6 MHz. Checking the oscillator."),
        ]),
    ]),
    ("kenji_tapes", "tape-room-osaka", "Tape Room Osaka", "Reel-to-reel and cassette decks, belts, heads and alignment.", 220, [
        ("Nakamichi Dragon", "Nakamichi", "Dragon", 1982, "done", [
            (100, "received", "Auto-reverse azimuth not tracking."),
            (90, "in_repair", "Servo board: replaced the motor driver pair and two electrolytics."),
            (85, "done", "NAAC tracks both directions again. Wow & flutter 0.04 %."),
        ]),
        ("Akai GX-635D", "Akai", "GX-635D", 1978, "in_repair", [
            (30, "received", "Auto-reverse not switching."),
            (14, "in_repair", "Sensing lamp replaced; now the reverse solenoid sticks."),
        ]),
        ("Sony TC-K777ES", "Sony", "TC-K777ES", 1987, "testing", [
            (50, "received", "Eats tapes on play."),
            (8, "testing", "New pinch roller and belts, cleaned the heads. Running test tapes."),
        ]),
    ]),
]

# How their finished repairs ended: symptom, cause, fix (by model).
FIXED = {
    "465": ("No trace, the fan runs.", "C1442 shorted and took the -15 V regulator transistor with it.", "Both replaced, calibrated against the reference."),
    "5040 W/3D": ("Hum on all bands, dim magic eye.", "Dried out supply capacitors, tired EM34.", "Supply recapped, new EM34, IF aligned."),
    "Dragon": ("Auto-reverse azimuth does not track.", "The motor driver pair on the servo board.", "Driver pair and two electrolytics replaced."),
}

# Comments on the demo workshop's items: on their latest logbook entry, or
# in their discussion. (item model, where, author, days ago, text, replies,
# helped: the first answer marked as the one that helped by the owner)
COMMENTS = [
    ("2270", "entry", "olu_fixes", 6, "Lovely result. Did you match the 2SC1000s by hFE yourself, or buy a matched pair?",
     [("dave_bench", 5, "Matched pairs from a good seller are fine for the drivers; it is the outputs where matching really matters.")], False),
    ("T 1000", "entry", "sven_rf", 11, "Watch the shortwave bands during the soak test: the T 1000 drifts when warm if the oscillator trimmers are noisy. A drop of contact cleaner on them, then re-peak.",
     [("kenji_tapes", 10, "Same on mine: a cracked trimmer on band 3, found it with a wooden stick while listening.")], True),
    ("Stereo 20", "entry", "marta_valves", 8, "Which EL84s did you go for? The JJ ones run a little hot in the Stereo 20, I set mine to about 36 mA per valve.", [], False),
    ("II", "entry", "marta_valves", 15, "Before buying KT66s, check the 5Z4 and the shared cathode resistor. Uneven glow is often just one tired valve.", [], False),
    ("SL-1200 MK2", "entry", "kenji_tapes", 18, "Which tonearm cable did you use? A low-capacitance one made an audible difference on my MM cartridge.", [], False),
    ("Juno-60", "discussion", "lucia_makes", 7, "Are the voice chips all fine? The 80017A filters are the usual suspect on the Juno-60. I have a spare if you need one.",
     [("dave_bench", 6, "Worth checking the assigner battery too, while it is open.")], False),
    ("TR-606", "entry", "lucia_makes", 4, "Clean job! Did you add the accent mod while it was open?", [], False),
    ("465", "discussion", "sven_rf", 20, "Nice to see another 465 on the bench. The HV multiplier is the classic failure, good first move.", [], False),
]

# Help requests on the demo workshop's items (asked by its owner).
# (item model, asked days ago, note, answers [(author, days ago, text)], solved: (answer index, days ago) or None)
HELP = [
    ("AU-717", 9, "Protection relay clicks in and out after a minute. DC offset at the speaker terminals: L 12 mV, R 85 mV and climbing. Driver boards recapped already. Where should I look next?",
     [("olu_fixes", 6, "Classic AU-717: the differential pair on the right channel (2SA726) drifts as it warms. Freeze-spray them one at a time while watching the offset, then replace with a matched pair."),
      ("dave_bench", 5, "Also re-flow the bias trimmer, the wiper goes intermittent and the protection reads it as offset.")], (0, 3)),
    ("465", 16, "B sweep still missing after replacing the HV multiplier caps. A sweep is fine, the B trigger lamp lights.",
     [("dave_bench", 13, "Check the delay-time pot first: on my 465 it was open at one end and B never started. Then the B sweep gate around Q1470."),
      ("sven_rf", 12, "And the B trigger level switch contacts; a squirt of cleaner fixed mine.")], (0, 10)),
    ("Dragon", 2, "Azimuth tracking motor stuck. The gear looks fine; the motor gets 0 V from the NAAC board. My copy of the schematic is hard to read around the driver.",
     [("kenji_tapes", 1, "On the Dragon the NAAC motor driver is often a failed complementary pair on the servo board. Check the ±9 V rails there first; I can send a clean scan of that page.")], None),
    ("Plant watering timer", 6, "The ESP32 resets every time the pump relay switches. Powered from one 5 V USB supply.",
     [("lucia_makes", 5, "Flyback diode across the relay coil if the module has none, and give the pump its own supply with a common ground. A 470 µF cap at the ESP32's 5 V pin helps too.")], None),
    ("A77", 4, "Rewind tension too high on the left reel even after cleaning the brake bands. Is the brake spring adjustable on the A77, or replaced?", [], None),
]

# Help on a demo person's own bench: Dave's Revox, answered and solved by Kenji.
BENCH_HELP = ("dave_bench", "A77", 20, "Left spooling motor weak in both directions. Resistance of the windings looks normal.",
              [("kenji_tapes", 18, "Check the motor capacitors (the big 2 µF paper ones on the motor plate). They dry out and the motor loses torque.")], (0, 15))

# Working notes still open: (bench owner or None for the demo workshop, model, author or None for its owner, [(minutes ago, text)])
NOTES = [
    (None, "A77", None, [(95, "Started on the rewind brakes again."), (70, "Left brake band glazed, cleaned with IPA."), (38, "Tension on rewind still about 20 % high. Bending the spring bracket slightly.")]),
    ("dave_bench", "2270", "dave_bench", [(180, "Soak test: right channel crackles after 40 minutes."), (150, "Tapping the driver board: it is the right-channel input selector.")]),
]

# Likes from the demo people on the demo workshop's latest entries.
LIKED_MODELS = ["2270", "T 1000", "Stereo 20", "SL-1200 MK2", "TR-606", "Grundig 5040 W/3D", "5040 W/3D", "HP-35", "Heresy", "GX-635D"]


def database_url() -> str:
    url = os.environ.get("DATABASE_URL")
    if not url:
        for line in (ROOT / ".env").read_text().splitlines():
            if line.startswith("DATABASE_URL="):
                url = line.split("=", 1)[1].strip().strip('"')
    if not url:
        sys.exit("DATABASE_URL is not set (and not in .env).")
    return url.split("?", 1)[0]


NOW = datetime.now(timezone.utc)


def at(days=0, minutes=0, hours=0):
    t = NOW - timedelta(days=days, hours=hours, minutes=minutes)
    return t.replace(microsecond=MARK)


MARKED = "extract(microseconds from {col})::bigint % 1000000 = 434343"


# First conversations: demo people asking the demo workshop about its services
# (made by seed_demo_workshop.py --services), all answered by its owner; the
# two that end with the asker's thanks stay unread for the workshop.
# (asker, service name, days ago it started, [(from: "asker"/"owner", hours later, text)])
CONVERSATIONS = [
    ("marta_valves", "Valve radio restoration", 18, [
        ("asker", 0, "Hello! I have a Grundig Majestic 9070 from 1958, untouched since the 70s. It powers up but only hums, "
                     "no stations. Could you take it on for a full restoration? I am in Kraków, so it would come by courier."),
        ("owner", 5, "Hi Marta, yes, gladly. A hum with no reception on those is usually the filter caps and a tired EZ80, "
                     "then the alignment. Allow about four weeks; you get the full logbook with photos as we go."),
        ("asker", 7, "Wonderful. Should I take the valves out for shipping?"),
        ("owner", 9, "Leave them in, but pack the chassis tightly and put a sheet of foam over the valves. Send it whenever you like."),
    ]),
    ("dave_bench", "Test equipment repair and calibration", 12, [
        ("asker", 0, "Hi, do you calibrate Fluke 8840A meters, with a report? Mine reads 0.04% high on the 20 V DC range."),
        ("owner", 3, "Hi Dave, we do. Against the 5500A on every range, readings before and after in the report. "
                     "$60 if nothing needs repairing; the backup battery is worth replacing while it is open."),
        ("asker", 4, "Sounds good, replace the battery too. I'll drop it off on Thursday."),
    ]),
    ("kenji_tapes", "Tape deck and turntable service", 6, [
        ("asker", 0, "My Nakamichi Dragon has the same stuck azimuth motor as the one on your bench. Did you find the cause?"),
        ("owner", 20, "Not yet: the gear looks fine, so it is the motor or its driver. I will write it in the Dragon's logbook "
                      "as soon as I know. Happy to look at yours after that."),
        ("asker", 26, "Thank you, I'll follow the logbook. Please keep a slot for mine."),
    ]),
    ("olu_fixes", "Hi-fi amplifier and receiver repair", 3, [
        ("asker", 0, "Good evening. A Sansui AU-717 here: the protection relay clicks in and out after it warms up. "
                     "Shipping from Lagos is expensive, so: would you quote before I send it?"),
        ("owner", 14, "Good evening Olu. That is almost always the relay contacts or a drifting DC offset; we have an AU-717 "
                      "on the bench with the same fault right now. Contacts, offset and bias: $90, plus parts if a "
                      "transistor is gone. Before shipping, try this: measure the DC at both speaker outputs after "
                      "20 minutes. If one is above 50 mV, it is the offset, and a local tech could fix it for less "
                      "than the courier costs."),
    ]),
    ("lucia_makes", "Synth and drum machine repair", 1, [
        ("asker", 0, "Hi! A Juno-60 with a leaked memory battery: green corrosion around the holder and two voices out of tune. "
                     "How much would a clean-up and a new battery holder be?"),
        ("owner", 6, "Hi Lucía! Corrosion clean-up, a new holder and a coin cell: $70. The two voices out of tune usually "
                     "come back after the voice calibration ($40 more), unless the corrosion reached the voice chips. "
                     "Please take the battery out today if it is still in, so it does not spread further."),
    ]),
]


def seed_conversations(db, wid, owner) -> int:
    """(Re)make the first conversations with the demo workshop."""
    ids = [p[0] for p in PEOPLE]
    db.execute("DELETE FROM conversations WHERE kind = 'workshop' AND workshop_id = %s AND asker_id = ANY(%s) AND "
               + MARKED.format(col="created_at").replace("%", "%%"), (wid, ids))
    services = dict(db.execute("SELECT name, id FROM workshop_services WHERE workshop_id = %s", (wid,)).fetchall())
    made = 0
    for handle, service, days, messages in CONVERSATIONS:
        if service not in services:
            sys.exit(f"No service {service!r}: run seed_demo_workshop.py --services first.")
        asker = P[handle]
        start = at(days=days)
        conv = db.execute(
            """INSERT INTO conversations (kind, workshop_id, asker_id, started_by, created_at, last_message_at)
               VALUES ('workshop', %s, %s, %s, %s, %s) RETURNING id""", (wid, asker, asker, start, start)).fetchone()[0]
        last = {}
        for i, (side, hours, body) in enumerate(messages):
            when = (start + timedelta(hours=hours)).replace(microsecond=MARK)
            sender = asker if side == "asker" else owner
            mid = db.execute(
                "INSERT INTO messages (conversation_id, sender_id, body, service_id, created_at) VALUES (%s, %s, %s, %s, %s) RETURNING id",
                (conv, sender, body, services[service] if i == 0 else None, when)).fetchone()[0]
            last[sender] = mid
            db.execute("UPDATE conversations SET last_message_at = %s WHERE id = %s", (when, conv))
        # Each side has read up to what they wrote: the asker's answers are read,
        # questions not answered yet stay unread for the owner.
        newest = max(last.values())
        staff = [r[0] for r in db.execute(
            "SELECT user_id FROM workshop_members WHERE workshop_id = %s AND role IN ('owner', 'admin')", (wid,)).fetchall()]
        for user in [asker, *staff]:  # every admin sees what the owner sees
            read = newest if (user == asker or messages[-1][0] == "owner") else last.get(user, 0)
            db.execute("""INSERT INTO conversation_members (conversation_id, user_id, last_read_id) VALUES (%s, %s, %s)
                          ON CONFLICT (conversation_id, user_id) DO UPDATE SET last_read_id = EXCLUDED.last_read_id""",
                       (conv, user, read))
        made += 1
    return made


def remove(db) -> None:
    ids = [p[0] for p in PEOPLE]
    db.execute("DELETE FROM log_drafts WHERE " + MARKED.format(col="started_at"))
    db.execute("DELETE FROM help_requests WHERE " + MARKED.format(col="asked_at"))
    db.execute("DELETE FROM comments WHERE " + MARKED.format(col="created_at"))
    db.execute("DELETE FROM likes WHERE " + MARKED.format(col="created_at"))
    ws = [r[0] for r in db.execute("SELECT id FROM workshops WHERE created_by = ANY(%s)", (ids,)).fetchall()]
    if ws:
        db.execute("DELETE FROM assets WHERE workshop_id = ANY(%s)", (ws,))
        db.execute("DELETE FROM workshops WHERE id = ANY(%s)", (ws,))
    db.execute("DELETE FROM profiles WHERE user_id = ANY(%s)", (ids,))
    print("Removed the community demo data.")


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("workshop", help="the demo workshop's slug")
    ap.add_argument("--remove", action="store_true", help="remove what this script added")
    ap.add_argument("--conversations", action="store_true",
                    help="(re)make the first conversations with the workshop about its services, only")
    args = ap.parse_args()
    with psycopg.connect(database_url(), autocommit=False) as conn:
        db = conn.cursor()
        db.execute("SET search_path = app")
        if args.remove:
            remove(db)
            conn.commit()
            return
        if args.conversations:
            row = db.execute("SELECT id, created_by FROM workshops WHERE slug = %s", (args.workshop,)).fetchone()
            if not row:
                sys.exit(f"No workshop {args.workshop}.")
            owner = db.execute("SELECT user_id FROM workshop_members WHERE workshop_id = %s AND role = 'owner'", (row[0],)).fetchone()[0]
            n = seed_conversations(db, row[0], owner)
            conn.commit()
            print(f"Made {n} demo conversations with {args.workshop} about its services.")
            return
        if db.execute("SELECT 1 FROM profiles WHERE user_id = %s", (FIRST_ID,)).fetchone():
            sys.exit("Already there: run with --remove first.")
        row = db.execute("SELECT id, created_by FROM workshops WHERE slug = %s", (args.workshop,)).fetchone()
        if not row:
            sys.exit(f"No workshop {args.workshop}.")
        wid, owner = row

        def item(model, workshop=wid):
            r = db.execute(
                "SELECT id, kind FROM assets WHERE workshop_id = %s AND (model = %s OR name = %s) ORDER BY id LIMIT 1",
                (workshop, model, model)).fetchone()
            if not r:
                sys.exit(f"No item {model!r} in workshop {workshop}.")
            return r[0]

        def latest_entry(asset):
            return db.execute("SELECT id FROM asset_log_entries WHERE asset_id = %s ORDER BY created_at DESC, id DESC LIMIT 1", (asset,)).fetchone()[0]

        def comment(asset, entry, parent, author, when, body):
            # the thread: the entry's content, or the item's (its discussion)
            thread = db.execute("SELECT content_id FROM asset_log_entries WHERE id = %s", (entry,)).fetchone()[0] if entry else \
                db.execute("SELECT content_id FROM assets WHERE id = %s", (asset,)).fetchone()[0]
            return db.execute(
                "INSERT INTO comments (on_content_id, parent_id, author_id, body, created_at) VALUES (%s, %s, %s, %s, %s) RETURNING id",
                (thread, parent, author, body, when)).fetchone()[0]

        # People.
        for uid, handle, name, bio in PEOPLE:
            db.execute(
                "INSERT INTO profiles (user_id, handle, display_name, bio, email, created_at, updated_at, last_seen_at) VALUES (%s, %s, %s, %s, '', %s, %s, %s)",
                (uid, handle, name, bio, at(days=240), at(days=240), at(days=1)))

        # Their benches.
        bench_items = {}
        for handle, slug, name, desc, age, devices in BENCHES:
            uid = P[handle]
            bw = db.execute(
                "INSERT INTO workshops (slug, name, description, visibility, created_by, created_at, updated_at) VALUES (%s, %s, %s, 'public', %s, %s, %s) RETURNING id",
                (slug, name, desc, uid, at(days=age), at(days=1))).fetchone()[0]
            db.execute("INSERT INTO workshop_members (workshop_id, user_id, role, joined_at) VALUES (%s, %s, 'owner', %s)", (bw, uid, at(days=age)))
            for dname, brand, model, year, status, log in devices:
                first = log[0][0]
                a = db.execute(
                    "INSERT INTO assets (workshop_id, kind, field, name, brand, model, year, status, created_by, created_at, updated_at) VALUES (%s, 'device', 'electronics', %s, %s, %s, %s, %s, %s, %s, %s) RETURNING id",
                    (bw, dname, brand, model, year, status, uid, at(days=first), at(days=log[-1][0]))).fetchone()[0]
                for days, st, body in log:
                    db.execute("INSERT INTO asset_log_entries (asset_id, body, status, created_by, created_at, updated_at) VALUES (%s, %s, %s, %s, %s, %s)",
                               (a, body, st, uid, at(days=days), at(days=days)))
                if status == "done":
                    db.execute("UPDATE assets SET outcome = 'fixed', symptom = %s, cause = %s, fix = %s WHERE id = %s", (*FIXED[model], a))
                bench_items[(handle, model)] = (bw, a)

        # Comments, replies, likes on them, what helped.
        n_comments = 0
        for model, where, author, days, body, replies, helped in COMMENTS:
            a = item(model)
            entry = latest_entry(a) if where == "entry" else None
            root = comment(a, entry, None, P[author], at(days=days), body)
            n_comments += 1
            for r_author, r_days, r_body in replies:
                comment(a, entry, root, P[r_author], at(days=r_days), r_body)
                n_comments += 1
            if helped:
                db.execute("UPDATE comments SET helped_at = %s, helped_by = %s WHERE id = %s", (at(days=days - 1), owner, root))
            for liker in [p for p in P.values() if p != P[author]][: 2 + days % 3]:
                db.execute("INSERT INTO likes (content_id, user_id, created_at) SELECT content_id, %s, %s FROM comments WHERE id = %s ON CONFLICT DO NOTHING", (liker, at(days=days - 1), root))

        def help_thread(asset, asker, closer, days, note, answers, solved):
            nonlocal n_comments
            root = comment(asset, None, None, asker, at(days=days), note)
            h = db.execute("INSERT INTO help_requests (asset_id, note, asked_by, asked_at, comment_id) VALUES (%s, %s, %s, %s, %s) RETURNING id",
                           (asset, note, asker, at(days=days), root)).fetchone()[0]
            replies = []
            for a_author, a_days, a_body in answers:
                replies.append(comment(asset, None, root, P[a_author], at(days=a_days), a_body))
                n_comments += 1
            if solved:
                i, s_days = solved
                db.execute("UPDATE comments SET helped_at = %s, helped_by = %s WHERE id = %s", (at(days=s_days), closer, replies[i]))
                db.execute("UPDATE help_requests SET closed_at = %s, closed_by = %s, outcome = 'solved', helped_comment_id = %s WHERE id = %s",
                           (at(days=s_days), closer, replies[i], h))

        for model, days, note, answers, solved in HELP:
            help_thread(item(model), owner, owner, days, note, answers, solved)
        bw, ba = bench_items[(BENCH_HELP[0], BENCH_HELP[1])]
        help_thread(ba, P[BENCH_HELP[0]], P[BENCH_HELP[0]], BENCH_HELP[2], BENCH_HELP[3], BENCH_HELP[4], BENCH_HELP[5])

        # Likes on the demo workshop's latest entries.
        n_likes = 0
        for k, model in enumerate(LIKED_MODELS):
            r = db.execute("SELECT id FROM assets WHERE workshop_id = %s AND (model = %s OR name = %s) LIMIT 1", (wid, model, model)).fetchone()
            if not r:
                continue
            e = latest_entry(r[0])
            for liker in list(P.values())[k % 3: k % 3 + 2 + k % 4]:
                db.execute("INSERT INTO likes (content_id, user_id, created_at) SELECT content_id, %s, %s FROM asset_log_entries WHERE id = %s ON CONFLICT DO NOTHING", (liker, at(days=1 + k), e))
                n_likes += 1

        # Working notes still open.
        for bench, model, author, notes in NOTES:
            asset = item(model) if bench is None else bench_items[(bench, model)][1]
            who = owner if author is None else P[author]
            # The entry being written: its Notes, a line each with the time it was added (UTC).
            body = "\n".join(f"{at(minutes=minutes).strftime('%H:%M')} {text}" for minutes, text in notes)
            db.execute("INSERT INTO log_drafts (asset_id, author_id, body, started_at, updated_at) VALUES (%s, %s, %s, %s, %s)",
                       (asset, who, body, at(minutes=notes[0][0]), at(minutes=notes[-1][0])))

        conn.commit()
        print(f"Added {len(PEOPLE)} demo people, {len(BENCHES)} workshops of theirs, {n_comments} comments, "
              f"{len(HELP) + 1} help requests, {n_likes} entry likes and {len(NOTES)} open working notes.")


if __name__ == "__main__":
    main()
