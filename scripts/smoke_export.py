#!/usr/bin/env python3
"""
An item's whole history: read from its first entry on (a part at a time), and
exported as a PDF or a ZIP: what visitors see, or everything. Who may, what is
in it, and above all what is not.
  python3 scripts/smoke_export.py
"""

import csv
import io
import json
import os
import re
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request
import zipfile

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, WEB, Browser, Member, call, check, png, put  # noqa: E402

owner, viewer, outsider = Member("xowner"), Member("xviewer"), Member("xoutsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Export Bench", "description": "", "visibility": "public"})
slug = w["slug"]
W = f"/v1/workshops/{slug}"
st, inv = owner.api("POST", f"{W}/invitations", {"email": viewer.email, "role": "viewer"})
viewer.api("POST", f"/v1/invitations/{inv['id']}/accept")
add = lambda kind, name, **k: owner.api("POST", f"{W}/assets", {"kind": kind, "name": name, **k})[1]


def get(who, path):
    """An answer as bytes."""
    req = urllib.request.Request(API + path, headers={"Authorization": "Bearer " + who.access} if who else {})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.headers, r.read()
    except urllib.error.HTTPError as e:
        return e.code, e.headers, e.read()


def words(pdf):
    """The text of a PDF, or "" where pdftotext is not installed (its tests are then the Go ones)."""
    with tempfile.NamedTemporaryFile(suffix=".pdf") as f:
        f.write(pdf)
        f.flush()
        try:
            out = subprocess.run(["pdftotext", "-layout", f.name, "-"], capture_output=True, check=True).stdout.decode()
        except FileNotFoundError:
            return ""
    return re.sub(r"\s+", " ", out)


STORY = ["Received", "Found in a shed", "New output tubes", "Plays again"]
told = lambda entries: [x.get("title") or x["status"].capitalize() for x in entries]

# --- a repair with something of everything --------------------------------------------------------
SECRETS = ["Budi Santoso", "Jalan Mawar", "0812 3456", "Chrome plating", "service-manual", "Fuse 2 A", "EST-0001"]
radio = add("device", "Nordmende Fidelio '58", brand="Nordmende", model="Fidelio", serial="N-4711", notes="Hum on all bands.", started_on="2019-05-20",
            owner={"name": "Budi Santoso", "address": "Jalan Mawar 1", "contact": "0812 3456 7890"})
tube, fuse, meter = add("part", "EL84", quantity=4), add("part", "Fuse 2 A", quantity=0), add("tool", "Fluke 87V")
R = f"/v1/assets/{radio['id']}"


def upload(path, data, **body):
    st, up = owner.api("POST", path, {"size": len(data), **body})
    assert st == 200 and put(up["url"], data, up["headers"]) in (200, 204), (st, up)
    return up["key"]


photo = lambda rgb: upload(f"{R}/log/photos/upload", png(1200, 800, rgb), content_type="image/png")
cover = upload(f"{R}/photos/upload", png(900, 600), content_type="image/png")
owner.api("POST", f"{R}/photos", {"key": cover, "caption": "Before the work"})
PDF = b"%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"
owner.api("POST", f"{R}/documents", {"key": upload(f"{R}/documents/upload", PDF), "file_name": "service-manual.pdf", "title": "service-manual"})
note = upload(f"{R}/log/attachments/upload", b"rail,volts\nB+,246\n", file_name="rails log.csv", content_type="text/csv")

st, last = owner.api("POST", f"{R}/log", {"title": "Plays again", "body": "<p>All <strong>bands</strong> fine.</p>", "worked_on": "2020-01-05", "status": "done"})
st, first = owner.api("POST", f"{R}/log", {"title": "Found in a shed", "body": "=1+1 is not a formula", "worked_on": "2019-06-01", "photo_keys": [photo((20, 90, 200))], "photo_captions": ["As found"]})
st, mid = owner.api("POST", f"{R}/log", {"title": "New output tubes", "body": "Matched pair.", "worked_on": "2019-08-14", "minutes": 90, "tool_ids": [meter["id"]],
    "parts": [{"part_id": tube["id"], "quantity": 2, "place": "V3, V4", "removed": "-EL84, worn"}], "needed": [{"part_id": fuse["id"], "quantity": 1}],
    "photo_keys": [photo((200, 90, 20)), photo((20, 200, 90))], "attachment_keys": [note], "attachment_names": ["rails log.csv"]})
check("the repair is there to export", st == 201 and len(mid.get("photos", [])) == 2 and len(mid.get("attachments", [])) == 1 and mid.get("needed"), (st, mid))
owner.api("POST", f"{R}/readings", {"name": "Supply rails", "rows": [{"label": "B+", "unit": "V", "min": 230, "max": 260, "before": "198", "after": "246"}], "before_on": "2019-06-01"})
owner.api("POST", f"{R}/costs", {"kind": "outside_work", "description": "Chrome plating", "vendor": "Shop X", "amount": 45000, "currency": "USD", "paid_on": "2019-09-01"})
st, e = owner.api("POST", f"{W}/estimates", {"repair": radio["id"], "issued_on": "2019-06-02", "valid_until": "", "customer": {"name": "Budi Santoso"}, "item": "Fidelio",
    "lines": [{"kind": "work", "description": "Tubes", "quantity": 1, "unit_price": 10000}], "currency": "USD"})
check("...with an estimate", st == 201, (st, e))

# --- read from the start --------------------------------------------------------------------------
st, s = call("GET", f"{API}{R}/story")
check("anyone reads it from the first entry on", st == 200 and told(s["entries"]) == STORY and (s["part"], s["parts"], s["total"]) == (1, 1, 4), (st, s))
check("...with its photos, parts and tools, and what was measured at the end", len(s["entries"][2]["photos"]) == 2 and s["entries"][2]["parts"][0]["removed"] == "-EL84, worn"
      and s["entries"][2]["tools"][0]["tool_name"] == "Fluke 87V" and s["sheets"][0]["name"] == "Supply rails", s)
check("...without what only its people see", "needed" not in s["entries"][2] and "part_id" not in s["entries"][2]["parts"][0] and "Fuse 2 A" not in json.dumps(s), s["entries"][2])
check("its people see that too", owner.api("GET", f"{R}/story")[1]["entries"][2]["needed"][0]["part_name"] == "Fuse 2 A")
check("no such part: not found", [call("GET", f"{API}{R}/story?part={p}")[0] for p in ("2", "0", "-1", "x", "99999999999")] == [404] * 5)
check("a part has no story", owner.api("GET", f"/v1/assets/{tube['id']}/story")[0] == 400)

long = add("project", "Long build")
for n in range(1, 23):
    owner.api("POST", f"/v1/assets/{long['id']}/log", {"title": f"Step {n}", "body": "Done."})
one, two = (owner.api("GET", f"/v1/assets/{long['id']}/story?part={p}")[1] for p in (1, 2))
check("a long one comes in parts, nothing twice or missing", (one["parts"], one["total"], len(one["entries"]), one["sheets"]) == (2, 23, 20, [])
      and told(one["entries"] + two["entries"]) == ["Idea"] + [f"Step {n}" for n in range(1, 23)], told(one["entries"] + two["entries"]))

# --- what visitors see, exported --------------------------------------------------------------------
X = f"{R}/export"
st, h, pdf = get(owner, f"{X}?as=pdf")
check("a PDF, by its name", st == 200 and pdf[:5] == b"%PDF-" and h["Content-Type"] == "application/pdf" and 'filename="nordmende-fidelio-58.pdf"' in h["Content-Disposition"] and "no-store" in h["Cache-Control"], (st, dict(h)))
text = words(pdf)
if text:
    order = [text.find(x) for x in ("Found in a shed", "New output tubes", "Plays again")]
    check("...with the work from the first day on", -1 not in order and order == sorted(order) and all(x in text for x in ("N-4711", "V3, V4", "Supply rails", "198", "246", "As found", "Fluke 87V", "1 h 30 min")), text)
    check("...and nothing only its people see", not [x for x in SECRETS if x in text], [x for x in SECRETS if x in text])


def unzip(private):
    st, h, data = get(owner, f"{X}?as=zip{'&private=1' if private else ''}")
    z = zipfile.ZipFile(io.BytesIO(data))
    assert z.testzip() is None
    return h, {n.split("/", 1)[1]: z.read(n) for n in z.namelist()}, {n.split("/", 1)[0] for n in z.namelist()}


h, files, folder = unzip(False)
check("a ZIP, in a folder of its own", h["Content-Type"] == "application/zip" and folder == {"nordmende-fidelio-58"}, (dict(h), folder))
check("...with the PDF, every photo and file, and the data", {"README.txt", "history.pdf", "data.json", "readings.csv", "parts.csv", "photos/item-01.jpg", "photos/2019-06-01-01.jpg", "photos/2019-08-14-01.jpg", "photos/2019-08-14-02.jpg"} <= set(files)
      and any(n.startswith("files/2019-08-14-rails") for n in files) and "NOT-INCLUDED.txt" not in files, sorted(files))
check("...the photos whole, the file as it was", files["photos/2019-08-14-01.jpg"][:3] == b"\xff\xd8\xff" and next(v for n, v in files.items() if n.startswith("files/")) == b"rail,volts\nB+,246\n")
d = json.loads(files["data.json"])
check("...the data in order, each photo and file with its place", told(d["log"]) == STORY and d["private"] is False
      and {f["path"] for f in d["files"]} == {n for n in files if "/" in n}, d["files"])
rows = list(csv.reader(io.StringIO(files["readings.csv"].decode("utf-8-sig"))))
check("readings as a table", rows[1][2:9] == ["B+", "V", "230", "260", "", "198", "246"], rows)
rows = list(csv.reader(io.StringIO(files["parts.csv"].decode("utf-8-sig"))))
check("parts as a table, no cell of it a formula", rows[1][0] == "2019-08-14" and rows[1][1] == "EL84" and rows[1][5] == "V3, V4" and rows[1][7] == "'-EL84, worn", rows)
found = [(n, x) for n, v in files.items() for x in SECRETS if x.encode() in v or x in n]
check("nothing only its people see: no owner, cost, estimate, document or part to buy", not found and "costs.csv" not in files and not [n for n in files if n.startswith("documents/")], found)

# --- everything ---------------------------------------------------------------------------------------
h, files, folder = unzip(True)
d = json.loads(files["data.json"])
check("everything: whose it is, its costs, estimates and documents", d["item"]["owner"]["name"] == "Budi Santoso" and d["item"]["estimates"][0]["number"] == "EST-0001"
      and b"Chrome plating" in files["costs.csv"] and [v for n, v in files.items() if n.startswith("documents/")] == [PDF] and d["private"] is True, sorted(files))
check("...and it says so, also in its name", folder == {"nordmende-fidelio-58-private"} and b"Do not hand it on" in files["README.txt"])
text = words(get(owner, f"{X}?as=pdf&private=1")[2])
if text:
    check("...in the PDF too", "Budi Santoso" in text and "Chrome plating" in text and "EST-0001" in text, text)

# --- who may ----------------------------------------------------------------------------------------------
check("everyone in the workshop may export", get(viewer, f"{X}?as=pdf")[0] == 200)
check("nobody else", [get(outsider, f"{X}?as=pdf")[0], get(outsider, f"{X}?as=zip&private=1")[0], get(None, f"{X}?as=pdf")[0]] == [403, 403, 401])
check("as a PDF or a ZIP only, and not a part", [get(owner, X)[0], get(owner, f"{X}?as=docx")[0], get(owner, f"/v1/assets/{tube['id']}/export?as=pdf")[0]] == [400] * 3)
check("nothing to tell yet: still a PDF", get(owner, f"/v1/assets/{meter['id']}/export?as=pdf")[2][:5] == b"%PDF-")
owner.api("PATCH", W, {"show_parts": False, "show_hours": False})
d = json.loads(unzip(False)[1]["data.json"])
check("a workshop that shows no parts or hours: not in what visitors see", "fitted" not in d["item"] and not any("parts" in x or "minutes" in x for x in d["log"]) and not d["item"].get("minutes"), d["log"][2])
owner.api("PATCH", W, {"show_parts": True, "show_hours": True, "visibility": "private"})
check("a private workshop: no story for others", call("GET", f"{API}{R}/story")[0] == 404 and get(outsider, f"{X}?as=pdf")[0] == 404)
owner.api("PATCH", W, {"visibility": "public"})

# --- on the site --------------------------------------------------------------------------------------------
I = f"/w/{slug}/repairs/{radio['id']}"
anon, me, other = Browser(), Browser(), Browser()
me.login(owner), other.login(outsider)
st, _, page = anon.get(I)
check("the logbook leads to it; visitors are not offered an export", f'{I}/story"' in page and f'{I}/export"' not in page)
check("...its people are", f'{I}/export"' in me.get(I)[2])
st, _, page = anon.get(f"{I}/story")
order = [page.find(f">{x}") for x in ("Found in a shed", "New output tubes", "Plays again")]
check("the page: from the first entry on", st == 200 and order == sorted(order) and -1 not in order and "As found" in page and "Supply rails" in page and "How it stands" in page, (st, order))
check("...a short one: the item's page is the one to find", 'content="noindex, follow"' in page and re.search(f'rel="canonical" href="https?://[^/]+{I}"', page))
st, _, page = me.get(f"/w/{slug}/projects/{long['id']}/story?part=2")
check("a part, and the way to the one before", st == 200 and "Part 2 of 2" in page and f'/projects/{long["id"]}/story"' in page and "Step 22" in page and "Step 19<" not in page)
check("no such part, no such page", anon.get(f"{I}/story?part=7")[0] == 404)
check("under another section it moves", anon.get(f"/w/{slug}/tools/{radio['id']}/story")[:2] == (301, f"{I}/story"), anon.get(f"/w/{slug}/tools/{radio['id']}/story")[:2])
check("a part leads to its page", me.get(f"/w/{slug}/parts/{tube['id']}/story")[0] == 303)
st, _, page = me.get(f"{I}/export")
check("the export page asks what and how", st == 200 and "What visitors see" in page and "Everything" in page and "A ZIP file" in page, st)
check("...only its people", [b.get(f"{I}/export")[:2] for b in (other, anon)] == [(303, I)] * 2)


def site(b, query):
    req = urllib.request.Request(f"{WEB}{I}/export/file?{query}")
    try:
        with b.opener.open(req) as r:
            return r.status, r.headers, r.read()
    except urllib.error.HTTPError as e:
        return e.code, e.headers, b""


st, h, data = site(me, "with=public&as=zip")
check("the site hands the file on, with its name", st == 200 and zipfile.ZipFile(io.BytesIO(data)).testzip() is None and "nordmende-fidelio-58.zip" in h["Content-Disposition"], (st, dict(h)))
st, h, data = site(me, "with=private&as=pdf")
check("...and everything when asked", st == 200 and data[:5] == b"%PDF-" and "fidelio-58-private.pdf" in h["Content-Disposition"], (st, dict(h)))
check("...to its people only", [site(other, "as=pdf")[0], site(anon, "as=pdf")[0]] == [404, 404])
