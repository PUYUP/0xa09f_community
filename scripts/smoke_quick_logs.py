#!/usr/bin/env python3
"""
Quick logs: a logbook entry started before choosing what it is about (New
entry > Quick log), seen by the workshop's people on "Unfinished logs",
assigned to a repair, project or tool later (by anyone there who may write),
then finished and posted like any draft.
  python3 scripts/smoke_quick_logs.py
"""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, png, put  # noqa: E402

owner, member, viewer, outsider = Member("qlowner"), Member("qlmember"), Member("qlviewer"), Member("qlout")
st, w = owner.api("POST", "/v1/workshops", {"name": "Quick Bench", "description": "", "visibility": "public"})
slug = w["slug"]
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, other_w = outsider.api("POST", "/v1/workshops", {"name": "Elsewhere", "description": "", "visibility": "public"})


def unfinished_count(m):
    return m.api("GET", f"/v1/workshops/{slug}")[1].get("unfinished_count")


def photo(m, did):
    img = png(90, 80)
    st, up = m.api("POST", f"/v1/drafts/{did}/photos/upload", {"content_type": "image/png", "size": len(img)})
    if st != 200:
        return st, up
    put(up["url"], img, up["headers"])
    return m.api("POST", f"/v1/drafts/{did}/notes", {"body": "C12 bulging", "photo_key": up["key"]})


# --- starting one ---------------------------------------------------------------------
st, r = viewer.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": "x"})
check("a viewer cannot start a quick log", st == 403, (st, r))
st, r = outsider.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": "x"})
check("someone outside the workshop cannot either", st in (403, 404), (st, r))
st, q1 = owner.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": "<p>Radio on the bench hums at 100 Hz.</p>"})
check("a member starts a quick log with its first words", st == 201 and q1["can_edit"] and q1["notes"] == [], (st, q1))
st, empty = owner.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": ""})
check("...or with nothing yet (a photo first)", st == 201, (st, empty))
st, n = photo(owner, q1["id"])
check("its author adds a photo to it", st == 201 and n.get("photo", {}).get("url"), (st, n))
st, r = owner.api("PUT", f"/v1/drafts/{q1['id']}", {"body": "<p>Radio hums at 100 Hz. Filter caps?</p>"})
check("...and saves its text as it is typed", st == 200, (st, r))

# --- who sees it ------------------------------------------------------------------------
st, u = member.api("GET", f"/v1/workshops/{slug}/unfinished")
ql = next((x for x in u.get("quick_logs", []) if x["id"] == q1["id"]), None)
check("the workshop's people see it on Unfinished logs, with its photo and text",
      st == 200 and ql and len(ql["notes"]) == 1 and "Filter caps" in ql["body"] and ql["author"]["handle"], (st, ql))
check("...another member may assign it but not change it", ql and ql["can_assign"] and not ql["can_edit"], ql)
check("an empty quick log is not listed", not any(x["id"] == empty["id"] for x in u.get("quick_logs", [])), [x["id"] for x in u.get("quick_logs", [])])
st, u = viewer.api("GET", f"/v1/workshops/{slug}/unfinished")
check("a viewer sees them too, without assigning", st == 200 and u["quick_logs"] and not u["quick_logs"][0]["can_assign"], (st, u.get("can_write")))
st, r = outsider.api("GET", f"/v1/workshops/{slug}/unfinished")
check("someone outside the workshop does not (404)", st == 404, st)
st, r = call("GET", API + f"/v1/drafts/{q1['id']}")
check("...nor does anyone signed out", st in (401, 404), st)
st, r = outsider.api("GET", f"/v1/drafts/{q1['id']}")
check("...nor its page for an outsider", st == 404, st)
check("the menu counts it (the empty one not)", unfinished_count(owner) == 1 and unfinished_count(member) == 1, (unfinished_count(owner), unfinished_count(member)))
check("...for the workshop's people only", call("GET", API + f"/v1/workshops/{slug}")[1].get("unfinished_count") is None, "")

st, r = member.api("PUT", f"/v1/drafts/{q1['id']}", {"body": "mine now"})
check("another member cannot change its text", st == 403, st)
st, r = photo(member, q1["id"])
check("...or add a photo to it", st == 403, st)
st, r = member.api("DELETE", f"/v1/drafts/{q1['id']}")
check("...or discard it", st == 403, st)

# --- assigning it ------------------------------------------------------------------------
st, dev = owner.api("POST", f"/v1/workshops/{slug}/assets", {"kind": "device", "name": "Grundig 4010", "brand": "Grundig"})
st, part = owner.api("POST", f"/v1/workshops/{slug}/assets", {"kind": "part", "name": "100uF 350V", "quantity": 2})
st, far = outsider.api("POST", f"/v1/workshops/{other_w['slug']}/assets", {"kind": "device", "name": "Not here"})
st, r = member.api("POST", f"/v1/drafts/{q1['id']}/assign", {"asset_id": part["id"]})
check("a part cannot take it (no logbook)", st == 400, (st, r))
st, r = member.api("POST", f"/v1/drafts/{q1['id']}/assign", {"asset_id": far["id"]})
check("...nor another workshop's item", st == 400, (st, r))
st, r = viewer.api("POST", f"/v1/drafts/{q1['id']}/assign", {"asset_id": dev["id"]})
check("a viewer cannot assign it", st == 403, st)
st, a = member.api("POST", f"/v1/drafts/{q1['id']}/assign", {"asset_id": dev["id"]})
check("another member assigns it to the radio", st == 200 and a["draft_id"] == q1["id"] and a["item"]["id"] == dev["id"] and not a["mine"], (st, a))
st, item = owner.api("GET", f"/v1/assets/{dev['id']}")
d = next((x for x in item.get("drafts", []) if x["mine"]), None)
check("...it is now its author's draft there, photo and text with it", d and d["id"] == q1["id"] and len(d["notes"]) == 1 and "Filter caps" in d["body"], d)
st, u = owner.api("GET", f"/v1/workshops/{slug}/unfinished")
check("...off the quick logs, among its author's drafts on items",
      not any(x["id"] == q1["id"] for x in u["quick_logs"]) and any(x["id"] == q1["id"] and x["item"]["id"] == dev["id"] for x in u["drafts"]), u)
check("...still counted for its author, not for the other member", unfinished_count(owner) == 1 and unfinished_count(member) == 0, (unfinished_count(owner), unfinished_count(member)))
st, r = member.api("POST", f"/v1/drafts/{q1['id']}/assign", {"asset_id": dev["id"]})
check("an assigned draft cannot be assigned again", st == 404, st)

# A second quick log on the same item joins the draft there.
st, q2 = owner.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": "<p>Replaced C12.</p>"})
photo(owner, q2["id"])
st, a2 = owner.api("POST", f"/v1/drafts/{q2['id']}/assign", {"asset_id": dev["id"]})
check("a second one on the same item joins the draft there", st == 200 and a2["draft_id"] == q1["id"] and a2["mine"], (st, a2))
st, item = owner.api("GET", f"/v1/assets/{dev['id']}")
mine = [x for x in item.get("drafts", []) if x["mine"]]
check("...one draft, both photos, both texts", len(mine) == 1 and len(mine[0]["notes"]) == 2 and "Filter caps" in mine[0]["body"] and "Replaced C12" in mine[0]["body"], mine)
st, r = owner.api("GET", f"/v1/drafts/{q2['id']}")
check("...and the second quick log is gone", st == 404, st)

# --- finishing it --------------------------------------------------------------------------
st, e = owner.api("POST", f"/v1/assets/{dev['id']}/log", {"body": mine[0]["body"], "draft_id": mine[0]["id"]})
check("its author posts it like any draft: the photos go into the entry", st == 201 and len(e.get("photos", [])) == 2, (st, e.get("photos")))
check("...and nothing is left unfinished", unfinished_count(owner) == 0, unfinished_count(owner))

# --- New entry lists one's quick logs to continue ---------------------------------------
st, q3 = owner.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": "<p>Scope probe comp.</p>"})
st, mw = owner.api("GET", f"/v1/me/write?workshop={slug}")
d3 = next((x for x in mw["drafts"] if x["id"] == q3["id"]), None)
check("New entry offers one's quick log to continue (no item yet)", d3 and "item" not in d3 and d3["workshop"]["slug"] == slug, d3)
st, r = owner.api("DELETE", f"/v1/drafts/{q3['id']}")
check("its author discards it", st == 204, st)
check("...and it is gone", owner.api("GET", f"/v1/drafts/{q3['id']}")[0] == 404, "")

# --- the web pages ---------------------------------------------------------------------------
st, q4 = owner.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": "<p>Web check.</p>"})
anon, ob, xb = Browser(), Browser(), Browser()
ob.login(owner)
xb.login(outsider)
st, _, h = ob.get(f"/w/{slug}/unfinished")
check("its people open Unfinished logs, the quick log listed", st == 200 and f"/w/{slug}/unfinished/{q4['id']}" in h and "Web check." in h, st)
st, _, h = ob.get(f"/w/{slug}/unfinished/{q4['id']}")
check("...and the quick log's page, noindex", st == 200 and "Quick log" in h and 'content="noindex' in h, st)
st, _, h = ob.get(f"/w/{slug}")
check("the workshop's menu has Unfinished with its count", re.search(r'href="/w/[^"]+/unfinished"', h) is not None and "Unfinished" in h, st)
for label, b in (("signed out", anon), ("an outsider", xb)):
    st, _, h = b.get(f"/w/{slug}/unfinished")
    check(f"Unfinished logs is not there for {label} (404)", st == 404, st)
    st, _, h = b.get(f"/w/{slug}/unfinished/{q4['id']}")
    check(f"...nor the quick log's page", st == 404, st)
    st, _, h = b.get(f"/w/{slug}")
    check(f"...nor its menu entry", "/unfinished" not in h, st)
st, _, h = ob.get(f"/w/{other_w['slug']}/unfinished/{q4['id']}")
check("a quick log is not shown under another workshop's address", st == 404, st)
owner.api("DELETE", f"/v1/drafts/{q4['id']}")

print("all quick log checks passed")
