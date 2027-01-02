#!/usr/bin/env python3
"""
Make the demo garage: a public workshop for vehicles and electronics, with one
car taken through every stage of a restoration, one motorcycle on the lift,
and the car's radio, an electronics repair of its own. What it holds is in
demo_garage/story.py. The workshop belongs to the owner of the workshop named.

    uv run --with "psycopg[binary]" scripts/seed_demo_garage.py 0xa09f-lab-hsyx
    uv run --with "psycopg[binary]" scripts/seed_demo_garage.py 0xa09f-lab-hsyx --remove
    cd services/api && API_DEBUG=true go run ./cmd/seed-photos -drawings ../../scripts/demo_garage/pictures.json -workshop 0xgarage

The workshop is marked as a demo: its pages say that the story is made up, and
it is in no model page and not for search engines.

The pictures (photos and marked outlines) come with the second command, after
the first; before --remove they go with -remove and -remove-log. Like the demo
bench (seed_demo_workshop.py), its rows carry an invisible mark: their
created_at microseconds are 424242. Reads DATABASE_URL from .env.
"""

import argparse
import re
import sys
from datetime import timedelta
from pathlib import Path

import psycopg

sys.path.insert(0, str(Path(__file__).resolve().parent))
from demo_garage import story  # noqa: E402
from seed_demo_workshop import MARK_US, database_url  # noqa: E402

SLUG = "0xgarage"


def insert(db, table: str, **values):
    """One row; its id, where the table has one."""
    keys = ", ".join(values)
    marks = ", ".join(["%s"] * len(values))
    has_id = "" if table in ("vehicle_identities", "vehicle_pieces", "workshop_members") else " RETURNING id"
    row = db.execute(f"INSERT INTO {table} ({keys}) VALUES ({marks}){has_id}", list(values.values()))
    return row.fetchone()[0] if has_id else None


class Item:
    """One item of the story: what belongs to it is written in the order it happened."""

    def __init__(self, db, garage, s):
        self.db, self.g, self.s = db, garage, s
        self.start = garage.now - timedelta(days=s.ended + s.lasts)
        last = max(e.day for e in s.entries)
        status = next((e.status for e in sorted(s.entries, key=lambda e: -e.day) if e.status), s.status)
        assert status == s.status, f"{s.key}: its logbook ends with {status}"
        self.id = insert(
            db, "assets", workshop_id=garage.id, kind=s.kind, field=s.field, name=s.name, brand=s.brand, model=s.model, year=s.year, notes=s.notes, status=s.status,
            outcome=s.outcome, symptom=s.symptom, cause=s.cause, fix=s.fix, vehicle_type=s.vehicle_type, distance_unit=s.unit, generation=s.generation, engine_code=s.engine_code,
            service_id=garage.services[s.service], budget=s.budget, budget_currency=story.CURRENCY if s.budget else None,
            created_by=garage.owner, created_at=self.at(0, 8).replace(microsecond=MARK_US), updated_at=self.at(last))

    def at(self, day, hour=13):
        """The moment of a day of this story; the hour is when entries are usually written."""
        t = (self.start + timedelta(days=day)).replace(hour=hour, minute=(day * 17) % 60, second=0)
        return min(t, self.g.now - timedelta(minutes=30))

    def day(self, day):
        """A date of this story; it may lie ahead (when something was promised)."""
        return None if day is None else (self.start + timedelta(days=day)).date()

    def write(self):
        s, db, by = self.s, self.db, self.g.owner
        content = db.execute("SELECT content_id FROM assets WHERE id = %s", [self.id]).fetchone()[0]
        if s.identity:
            insert(db, "vehicle_identities", asset_id=self.id, **s.identity)
        for at, (title, url) in enumerate(s.documents, 1):
            insert(db, "media", content_id=content, role="document", url=url, caption=title, position=at, public=True, created_by=by, created_at=self.at(0))

        # The jobs, and when each was finished: with the entry that finished it.
        self.jobs = []
        finished = {e.job: self.at(e.day) for e in s.entries if e.finish}
        for at, (name, tasks, *state) in enumerate(s.jobs):
            status, done = state or ("done", len(tasks))
            assert (status == "done") == (at in finished), f"{s.key}: {name} is {status}, but its entries say otherwise"
            job = insert(db, "item_jobs", asset_id=self.id, name=name, status=status, position=at + 1, done_at=finished.get(at), created_by=by, created_at=self.at(0))
            for n, text in enumerate(tasks):
                insert(db, "item_job_tasks", job_id=job, text=text, position=n + 1, done_at=finished.get(at, self.at(1)) if n < done else None, done_by=by if n < done else None)
            self.jobs.append(job)

        for e in sorted(s.entries, key=lambda e: e.day):
            self.entry(e)
        bags = self.bags()
        self.sent(bags)
        for kind, what, vendor, day, amount, job in s.costs:
            insert(db, "item_costs", asset_id=self.id, job_id=self.job(job), kind=kind, description=what, vendor=vendor, paid_on=self.day(day), amount=amount, currency=story.CURRENCY, created_by=by)
        for component, mark, year, note, bag in s.originality:
            insert(db, "vehicle_originality", asset_id=self.id, component=component, mark=mark, year=year, note=note, removed_part_id=bags.get(bag), created_by=by)
        for name, job, note, before, after, tool, rows in s.readings:
            sheet = insert(db, "reading_sheets", asset_id=self.id, job_id=self.job(job), tool_id=self.g.tools.get(tool), name=name, note=note, before_on=self.day(before), after_on=self.day(after), created_by=by, created_at=self.at(after if before is None else before))
            for at, (place, label, unit, low, high, b, a, why) in enumerate(rows):
                insert(db, "reading_rows", sheet_id=sheet, position=at, place=place, label=label, unit=unit, min=low, max=high, before=b, after=a, note=why)
        for c in s.checklists:
            self.checklist(*c)
        for name, count, note in s.needs:
            insert(db, "asset_bom", asset_id=self.id, part_id=self.g.parts[name][0], quantity=count, note=note)
        if s.help:
            insert(db, "help_requests", asset_id=self.id, note=s.help, asked_by=by, asked_at=self.g.now - timedelta(days=9))

    def job(self, at):
        return None if at is None else self.jobs[at]

    def entry(self, e, hour=13):
        db, by, at = self.db, self.g.owner, self.at(e.day, hour)
        made = insert(db, "asset_log_entries", asset_id=self.id, title=e.title, body=e.body, status=e.status, milestone=e.milestone, minutes=e.minutes, job_id=self.job(e.job), finished_job=e.finish,
                      odometer=e.km, odometer_unit=self.s.unit if e.km is not None else None, created_by=by, created_at=at.replace(microsecond=MARK_US), updated_at=at, worked_at=at)
        for name, place, removed, origin, number, quantity, unit in e.parts:
            insert(db, "asset_log_parts", entry_id=made, asset_id=self.id, name=name, place=place, removed=removed, origin=origin, part_number=number, quantity=quantity, unit=unit)
        for name, quantity, place in e.used:
            part, name, number, unit = self.g.parts[name]
            insert(db, "asset_log_parts", entry_id=made, asset_id=self.id, part_id=part, name=name, part_number=number, place=place, quantity=quantity, unit=unit)
            insert(db, "stock_movements", asset_id=part, delta=-quantity, reason=f"Used in {self.s.name}", device_id=self.id, log_entry_id=made, created_by=by, created_at=at)
            db.execute("UPDATE assets SET quantity = quantity - %s, updated_at = greatest(updated_at, %s) WHERE id = %s", [quantity, at, part])
        for name in e.tools:
            insert(db, "asset_log_tools", entry_id=made, asset_id=self.id, tool_id=self.g.tools[name], name=name)
        content = db.execute("SELECT content_id FROM asset_log_entries WHERE id = %s", [made]).fetchone()[0]
        for label in dict.fromkeys(re.findall(r"(?<!\S)#(\w+)", e.body)):
            tag = db.execute("INSERT INTO tags (name, label) VALUES (%s, %s) ON CONFLICT (name) DO UPDATE SET name = excluded.name RETURNING id", [label.lower(), label]).fetchone()[0]
            insert(db, "taggings", tag_id=tag, content_id=content, source="text")
        return made

    def bags(self):
        out = {}
        for number, name, origin, side, bolts, fasteners, stored, verdict, note, job, off, on in self.s.bags:
            state = "left_off" if isinstance(on, str) else "off" if on is None else "refitted"
            out[number] = insert(
                self.db, "removed_parts", asset_id=self.id, number=number, name=name, origin=origin, side=side, fastener_count=bolts or None, fasteners=fasteners, stored_at=stored, verdict=verdict, note=note,
                job_id=self.job(job), removed_on=self.day(off), state=state, state_on=self.day(on) if state == "refitted" else self.day(520) if state == "left_off" else None, state_by=None if state == "off" else self.g.owner,
                state_why=on if state == "left_off" else "", created_by=self.g.owner, created_at=self.at(off))
        return out

    def sent(self, bags):
        for shop, contact, work, day, promised, back, job, cents, parts in self.s.sent:
            cost = cents and insert(self.db, "item_costs", asset_id=self.id, job_id=self.job(job), kind="outside_work", description=work[:200], vendor=shop, paid_on=self.day(back), amount=cents, currency=story.CURRENCY, created_by=self.g.owner)
            # Nobody is reminded of a demo's parts: as if the reminder had gone out.
            out = insert(self.db, "sent_out", asset_id=self.id, shop=shop, contact=contact, work=work, sent_on=self.day(day), promised_on=self.day(promised), job_id=self.job(job), cost_id=cost, reminded_at=self.g.now, created_by=self.g.owner, created_at=self.at(day))
            for name, quantity, bag in parts:
                insert(self.db, "sent_out_parts", sent_out_id=out, asset_id=self.id, removed_part_id=bags.get(bag), name=name, quantity=quantity, state="out" if back is None else "back", state_on=self.day(back))

    def checklist(self, name, job, day, sections):
        """A list, and, once finished, what it says in the logbook (checklists.go: checklistEntry)."""
        rows = [(section, *i) for section, items in sections for i in items]
        made = insert(self.db, "checklists", asset_id=self.id, job_id=self.job(job), name=name, created_by=self.g.owner, created_at=self.at(day if day is not None else self.s.lasts - 20))
        for at, (section, text, result, value, note) in enumerate(rows):
            insert(self.db, "checklist_items", checklist_id=made, position=at, section=section, text=text, result=result, value=value, note=note)
        if day is None:
            return

        def line(i, where):
            section, text, result, value, note = i
            return f"- {'✓' if result == 'pass' else '✗'} {section + ': ' if where else ''}{text}{f' ({value})' if value else ''}{f'. {note}' if note else ''}"

        failed = [i for i in rows if i[2] == "fail"]
        blocks = ["**Failed**\n" + "\n".join(line(i, True) for i in failed)] if failed else []
        for section, items in sections:
            fine = [line((section, *i), False) for i in items if i[1] != "fail"]
            if fine:
                blocks.append(f"**{section}**\n" + "\n".join(fine))
        counts = f"{len(rows) - len(failed)} passed" + (f", {len(failed)} failed" if failed else "")
        log = self.entry(story.entry(day, job, f"{name}: {counts}", "\n\n".join(blocks), minutes=60), hour=11)
        self.db.execute("UPDATE checklists SET finished_at = %s, finished_by = %s, log_entry_id = %s WHERE id = %s", [self.at(day, 11), self.g.owner, log, made])


class Garage:
    def __init__(self, db, owner):
        self.db, self.owner = db, owner
        self.now = db.execute("SELECT now()").fetchone()[0]  # the database's clock
        opened = self.now - timedelta(days=max(s.ended + s.lasts for s in story.ITEMS) + 5)
        self.id = insert(db, "workshops", slug=SLUG, name=story.NAME, description=story.ABOUT, visibility="public", demo=True, fields=["electronics", "vehicle"], currency=story.CURRENCY, created_by=owner, created_at=opened.replace(microsecond=MARK_US), updated_at=opened)
        insert(db, "workshop_members", workshop_id=self.id, user_id=owner, role="owner", joined_at=opened)
        self.services = {name: insert(db, "workshop_services", workshop_id=self.id, category=category, field=field, name=name, price=price, description=about, position=at, created_at=opened)
                         for at, (category, field, name, price, about) in enumerate(story.SERVICES, 1)}
        t = opened + timedelta(days=1)
        thing = dict(workshop_id=self.id, created_by=owner, created_at=t.replace(microsecond=MARK_US), updated_at=t)
        self.tools = {name: insert(db, "assets", kind="tool", field=field, name=name, brand=brand, model=model, year=year, notes=notes, **thing) for field, name, brand, model, year, notes in story.TOOLS}
        self.parts = {}
        for field, name, number, unit, spec, place, least, bought, shop, cents in story.PARTS:
            part = insert(db, "assets", kind="part", field=field, name=name, part_number=number, unit=unit, spec=spec, location=place, min_stock=least, quantity=bought, **thing)
            if bought:
                insert(db, "stock_movements", asset_id=part, delta=bought, reason="First order", cost=cents, currency=story.CURRENCY, shop=shop, created_by=owner, created_at=t)
            self.parts[f"{name} {number}".strip()] = part, name, number, unit  # two kinds of spark plug: told apart by their number


def remove(db):
    """Everything the garage holds, and the garage; True when there was one."""
    row = db.execute("SELECT id FROM workshops WHERE slug = %s AND (extract(microseconds FROM created_at)::bigint %% 1000000) = %s", [SLUG, MARK_US]).fetchone()
    if not row:
        return False
    pictures = db.execute("SELECT count(*) FROM media m JOIN contents c ON c.id = m.content_id WHERE c.workshop_id = %s AND m.key IS NOT NULL", [row[0]]).fetchone()[0]
    if pictures:
        sys.exit(f"The garage has {pictures} pictures. Remove them first, with their files:\n"
                 f"  cd services/api && API_DEBUG=true go run ./cmd/seed-photos -remove -workshop {SLUG} && API_DEBUG=true go run ./cmd/seed-photos -remove-log -workshop {SLUG}")
    others = db.execute("SELECT count(*) FROM contents WHERE workshop_id = %s AND author_id IS DISTINCT FROM (SELECT created_by FROM workshops WHERE id = %s)", [row[0], row[0]]).fetchone()[0]
    if others:
        sys.exit(f"Others have written {others} things in the garage: look at them first.")
    db.execute("DELETE FROM assets WHERE workshop_id = %s", [row[0]])
    db.execute("DELETE FROM workshops WHERE id = %s", [row[0]])
    return True


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    ap.add_argument("slug", help="a workshop of the person who gets the garage")
    ap.add_argument("--remove", action="store_true", help="delete the garage and what it holds")
    args = ap.parse_args()
    with psycopg.connect(database_url(), options="-c search_path=app") as db:
        if args.remove:
            print("Removed the demo garage." if remove(db) else "There is no demo garage.")
            return
        owner = db.execute("SELECT m.user_id FROM workshops w JOIN workshop_members m ON m.workshop_id = w.id AND m.role = 'owner' WHERE w.slug = %s", [args.slug]).fetchone()
        if not owner:
            sys.exit(f"No workshop with the slug {args.slug!r}.")
        if db.execute("SELECT 1 FROM workshops WHERE slug = %s", [SLUG]).fetchone():
            sys.exit(f"There is a workshop {SLUG} already. Run with --remove first.")
        garage = Garage(db, owner[0])
        items = {s.key: Item(db, garage, s) for s in story.ITEMS}
        for i in items.values():
            i.write()
        for piece, vehicle in story.PIECES:
            insert(db, "vehicle_pieces", asset_id=items[piece].id, vehicle_id=items[vehicle].id, created_by=owner[0], created_at=items[piece].at(0))
        # What happened long ago is not news: no one hears about it.
        db.execute("UPDATE activities SET told = true WHERE content_id IN (SELECT id FROM contents WHERE workshop_id = %s)", [garage.id])
        entries = db.execute("SELECT count(*) FROM asset_log_entries e JOIN assets a ON a.id = e.asset_id WHERE a.workshop_id = %s", [garage.id]).fetchone()[0]
        print(f"Made {SLUG}: {len(items)} repairs with {entries} logbook entries, {len(story.TOOLS)} tools, {len(story.PARTS)} parts.")


if __name__ == "__main__":
    main()
