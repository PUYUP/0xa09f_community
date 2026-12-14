#!/usr/bin/env python3
"""
End-to-end check of working notes (noted while working, posted to the
logbook as one entry when done):

  python3 scripts/smoke_notes.py
"""
import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, png, put  # noqa: E402

owner, member, outsider = Member("wno"), Member("wnm"), Member("wnx")
st, w = owner.api("POST", "/v1/workshops", {"name": "Notes Bench", "description": "", "visibility": "public"})
st, inv = owner.api("POST", f"/v1/workshops/{w['slug']}/invitations", {"email": member.email, "role": "member"})
member.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, dev = owner.api("POST", f"/v1/workshops/{w['slug']}/assets", {"kind": "device", "name": "Collins R-390A", "first_entry": "Received."})
D = f"/v1/assets/{dev['id']}"
N = f"{D}/notes"

st, r = outsider.api("POST", N, {"body": "Let me note"})
check("only the item's people take notes on it", st == 403, st)
st, r = owner.api("POST", N, {"body": "  "})
check("a note says something", st == 400, st)
st, n1 = owner.api("POST", N, {"body": "Started on the power supply."})
img = png(320, 240, (180, 90, 20))
st, up = owner.api("POST", f"{D}/log/photos/upload", {"content_type": "image/png", "size": len(img)})
put(up["url"], img, up["headers"])
st, n2 = owner.api("POST", N, {"body": "C7 47uF bulging.", "photo_key": up["key"]})
check("notes are saved one at a time, a photo with one", n1.get("id") and n2.get("photo", {}).get("thumb_url"), (n1, n2))
st, n3 = member.api("POST", N, {"body": "Checking the RF deck meanwhile."})

st, item = call("GET", API + D)
drafts = item.get("drafts", [])
check("open notes show on the item for whoever may see it", len(drafts) == 2 and [len(d["notes"]) for d in drafts] == [2, 1] and not any(d.get("mine") for d in drafts), drafts)
check("...marked as one's own for their writer", any(d.get("mine") and len(d["notes"]) == 2 for d in owner.api("GET", D)[1]["drafts"]), st)
st, ws = call("GET", API + f"/v1/workshops/{w['slug']}/assets?kind=device")
check("...and the list says notes are open", any(a["id"] == dev["id"] and a.get("notes_open") for a in ws["assets"]), st)
st, feed = call("GET", API + f"/v1/workshops/{w['slug']}/feed")
check("...but the Feed waits for the entry", not any("power supply" in (i.get("entry") or {}).get("body", "") for i in feed["items"]), st)

st, r = member.api("DELETE", f"/v1/notes/{n1['id']}")
check("only who wrote a note takes it back", st == 403, st)
st, r = member.api("DELETE", f"/v1/notes/{n3['id']}")
check("...and taking back the last one ends the notes", st == 204 and len(call("GET", API + D)[1].get("drafts", [])) == 1, st)

mine = owner.api("GET", D)[1]["drafts"][0]
st, r = member.api("POST", f"{D}/log", {"body": "", "draft_id": mine["id"]})
check("only who wrote the notes posts them", st == 404, st)
st, e = owner.api("POST", f"{D}/log", {"body": "Replaced C7 with 2 x 100uF in series.", "status": "in_repair", "draft_id": mine["id"], "tz": "Asia/Jakarta"})
check("finish: lines noted one by one go first, each with its time", st == 201 and re.match(r"^\d\d:\d\d  Started on the power supply\.\n\nReplaced C7", e["body"]) is not None, e.get("body"))
check("...their photos join it, the note as caption", len(e.get("photos", [])) == 1 and e["photos"][0]["caption"] == "C7 47uF bulging.", e.get("photos"))
check("...and the notes end", not call("GET", API + D)[1].get("drafts"), st)
st, feed = call("GET", API + f"/v1/workshops/{w['slug']}/feed")
check("...and the entry is in the Feed", any("Started on the power supply" in (i.get("entry") or {}).get("body", "") for i in feed["items"]), st)

st, n4 = owner.api("POST", N, {"body": "Second session."})
did = owner.api("GET", D)[1]["drafts"][0]["id"]
st, r = member.api("DELETE", f"/v1/drafts/{did}")
check("only who wrote the notes discards them", st == 403, st)
st, r = owner.api("DELETE", f"/v1/drafts/{did}")
check("...and discarding them removes them", st == 204 and not call("GET", API + D)[1].get("drafts"), st)

st, pw = owner.api("POST", "/v1/workshops", {"name": "Private Notes", "description": "", "visibility": "private"})
st, pdev = owner.api("POST", f"/v1/workshops/{pw['slug']}/assets", {"kind": "device", "name": "Secret radio"})
owner.api("POST", f"/v1/assets/{pdev['id']}/notes", {"body": "secret"})
st, r = outsider.api("GET", f"/v1/assets/{pdev['id']}")
check("notes follow the workshop's rules (a private one: its people only)", st == 404, st)

# --- drafts of entries, and New entry from anywhere ------------------------------------------
st, r = outsider.api("PUT", f"{D}/draft", {"body": "x"})
check("only the item's people keep a draft on it", st == 403, st)
st, d1 = owner.api("PUT", f"{D}/draft", {"body": "Half way through the RF deck.", "status": "testing"})
st2, item = call("GET", API + D)
check("the entry being written is saved as a draft, seen as in progress", st == 200 and d1.get("id")
      and any(d.get("body") == "Half way through the RF deck." and d.get("status") == "testing" for d in item.get("drafts", [])), item.get("drafts"))
st, w8 = owner.api("GET", f"/v1/me/write?workshop={w['slug']}")
check("New entry: one's workshops, their bench and one's drafts", st == 200 and any(x["slug"] == w["slug"] for x in w8["workshops"])
      and any(x["id"] == dev["id"] for x in w8["bench"] + w8["recent"]) and any(x["item"]["id"] == dev["id"] and x["body"] for x in w8["drafts"]), w8)
st, wo = outsider.api("GET", "/v1/me/write")
check("...only workshops one may write in", st == 200 and not any(x["slug"] == w["slug"] for x in wo["workshops"]), wo["workshops"])
st, e2 = owner.api("POST", f"{D}/log", {"body": "Half way through the RF deck. Aligned.", "draft_id": d1["id"]})
check("posting the entry ends its draft", st == 201 and not call("GET", API + D)[1].get("drafts"), st)
st, l1 = owner.api("POST", f"{D}/draft/lines", {"line": "21:05 Checked the fuse."})
st, l2 = owner.api("POST", f"{D}/draft/lines", {"line": "21:12 Fuse fine, mains switch dirty."})
mine2 = [d for d in owner.api("GET", D)[1].get("drafts", []) if d.get("mine")]
check("a quick note adds a line to one's draft", mine2 and mine2[0]["body"] == "21:05 Checked the fuse.\n21:12 Fuse fine, mains switch dirty.", mine2)
st, d2 = owner.api("PUT", f"{D}/draft", {"body": "temp", "status": ""})
st, d3 = owner.api("PUT", f"{D}/draft", {"body": "", "status": ""})
check("an emptied draft is no draft", st == 200 and d3.get("id") == 0 and not call("GET", API + D)[1].get("drafts"), d3)

web = Browser()
web.login(owner)
st, _, html = web.get(f"/w/{w['slug']}/repairs/{dev['id']}")
check("web: the item's page has the Notes form for its people, with Add time", st == 200 and "Notes" in html and "Add time" in html, st)
# photos in the notes: a caption each, in the order chosen; the entry keeps both
def note_photo(m):
    im = png(200, 150, (30, 140, 200))
    st, up = m.api("POST", f"{D}/log/photos/upload", {"content_type": "image/png", "size": len(im)})
    put(up["url"], im, up["headers"])
    st, n = m.api("POST", N, {"body": "", "photo_key": up["key"]})
    return n
pa, pb, pc = note_photo(owner), note_photo(owner), note_photo(owner)
st, _ = owner.api("PATCH", f"/v1/notes/{pa['id']}", {"body": "First taken"})
st2, _ = owner.api("PATCH", f"/v1/notes/{pc['id']}", {"body": "The fix"})
check("a note's photo gets a caption", st == 204 and st2 == 204, (st, st2))
st, r = member.api("PATCH", f"/v1/notes/{pa['id']}", {"body": "mine now"})
check("...by its author only", st == 403, st)
st, r = owner.api("PATCH", f"/v1/notes/{pa['id']}", {"body": "x" * 501})
check("...at most 500 characters", st == 400, (st, r))
st, _ = owner.api("PUT", f"{D}/draft/order", {"ids": [pc["id"], pa["id"], pb["id"]]})
check("one's note photos are put in order", st == 204, st)
draft = next(d for d in owner.api("GET", D)[1]["drafts"] if d.get("mine"))
check("...the draft shows them so", [n["id"] for n in draft["notes"] if n.get("photo")] == [pc["id"], pa["id"], pb["id"]], draft["notes"])
st, e3 = owner.api("POST", f"{D}/log", {"body": "Photos in order.", "draft_id": draft["id"]})
got = [p["caption"] for p in e3.get("photos", [])]
check("...and the entry keeps the order and the captions", st == 201 and got == ["The fix", "First taken", ""], (st, got))
st, log = call("GET", API + f"{D}/log")
again = next(x for x in log["entries"] if x["id"] == e3["id"])
check("...also when read back", [p["caption"] for p in again["photos"]] == ["The fix", "First taken", ""], again.get("photos"))

print("all working notes checks passed")
