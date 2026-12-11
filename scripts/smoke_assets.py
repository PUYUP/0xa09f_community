#!/usr/bin/env python3
"""
Workshop inventory ("assets"): devices, tools and parts, their photos (with
optional captions) and part stock, with the workshop's roles and visibility.
  python3 scripts/smoke_assets.py
"""

import os
import sys

sys.path.insert(0, os.path.dirname(__file__))
import json
import re

from testkit import sitemap_locs, API, Browser, Member, call, check, fetch, gone, png, put  # noqa: E402

owner, member, viewer, outsider = Member("aowner"), Member("amember"), Member("aviewer"), Member("aoutsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Asset Bench", "description": "", "visibility": "public"})
slug = w["slug"]
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
A = f"/v1/workshops/{slug}/assets"


def gone_soon(*urls, seconds=10):
    """Files are removed in the background after the API answers: wait a little."""
    import time
    end = time.time() + seconds
    while time.time() < end:
        if all(gone(u) for u in urls):
            return True
        time.sleep(0.5)
    return False



# --- creating ------------------------------------------------------------------------
st, dev = member.api("POST", A, {"kind": "device", "name": "Grundig 5040 W/3D", "brand": "Grundig", "model": "5040 W/3D",
                                 "year": 1957, "serial": "A12345", "notes": "Hums on FM."})
check("a member adds a device; status starts at received", st == 201 and dev["status"] == "received" and "quantity" not in dev, (st, dev))
st, tool = member.api("POST", A, {"kind": "tool", "name": "Tektronix 465", "brand": "Tektronix", "status": "done", "quantity": 5})
check("a tool has neither a status nor a quantity", st == 201 and "status" not in tool and "quantity" not in tool, tool)
st, part = member.api("POST", A, {"kind": "part", "name": "Capacitor 47µF 400V", "quantity": 12})
check("a part starts with its quantity", st == 201 and part["quantity"] == 12 and "status" not in part, part)

for body, why in [({"kind": "lamp", "name": "x"}, "an unknown kind"), ({"kind": "device", "name": "  "}, "an empty name"),
                  ({"kind": "device", "name": "x", "year": 1700}, "a year before 1800"),
                  ({"kind": "device", "name": "x", "status": "lost"}, "an unknown status"),
                  ({"kind": "part", "name": "x", "quantity": -1}, "a negative quantity"),
                  ({"kind": "device", "name": "x" * 121}, "a name over 120 characters")]:
    st, r = member.api("POST", A, body)
    check(f"refused: {why}", st == 400, (st, r))
st, _ = viewer.api("POST", A, {"kind": "tool", "name": "Viewer's tool"})
check("a viewer cannot add to the inventory", st == 403, st)
st, _ = outsider.api("POST", A, {"kind": "tool", "name": "Outsider's tool"})
check("an outsider cannot add either", st == 403, st)

# --- tool units: one entry, several physical units, each with a condition -----------------------
st, scopes = member.api("POST", A, {"kind": "tool", "name": "Fluke 87V", "brand": "Fluke", "model": "87V", "serial": "111", "units": 2, "condition": "working"})
check("a tool can be added as 2 identical units", st == 201 and scopes["unit_count"] == 2, (st, scopes))
st, r = member.api("GET", f"/v1/assets/{scopes['id']}")
check("...each a unit, the serial on the first, named Unit 1 and Unit 2", [(u["label"], u["serial"], u["condition"]) for u in r["units"]]
      == [("Unit 1", "111", "working"), ("Unit 2", "", "working")] and r["serial"] == "", r.get("units"))
u2 = r["units"][1]["id"]
st, r = member.api("PATCH", f"/v1/assets/{scopes['id']}/units/{u2}", {"label": "Field bag", "serial": "222", "condition": "partly_working", "condition_note": "Continuity beeper dead"})
check("a unit's name, serial, condition and note can be changed", st == 200 and r["condition"] == "partly_working" and r["condition_note"] == "Continuity beeper dead", (st, r))
st, r = member.api("POST", f"/v1/assets/{scopes['id']}/units", {"label": "Spare", "condition": "broken"})
check("a unit can be added", st == 201 and r["condition"] == "broken", (st, r))
st, r = member.api("PATCH", f"/v1/assets/{scopes['id']}/units/{u2}", {"condition": "exploded"})
check("an unknown condition is refused", st == 400, st)
st, r = member.api("GET", A + "?kind=tool")
row = next(x for x in r["assets"] if x["id"] == scopes["id"])
check("the list shows 3 units, 2 needing attention", row["unit_count"] == 3 and row["units_needing_attention"] == 2, row)
st, _ = viewer.api("PATCH", f"/v1/assets/{scopes['id']}/units/{u2}", {"condition": "working"})
check("a viewer cannot change units", st == 403, st)
st, r = member.api("POST", f"/v1/assets/{dev['id']}/units", {"label": "x"})
check("only tools have units", st == 400 and r.get("error") == "not_a_tool", (st, r))
st, r = member.api("POST", A, {"kind": "tool", "name": "HP 3456A", "unit_list": [
    {"label": "", "serial": "2201A", "condition": "working"},
    {"label": "Shelf", "serial": "2201B", "condition": "broken", "condition_note": "No display"}]})
check("a tool can be added with each unit described", st == 201 and r["unit_count"] == 2 and r["units_needing_attention"] == 1, (st, r))
st, r = member.api("GET", f"/v1/assets/{r['id']}")
check("...as given; a nameless unit among several is numbered", [(u["label"], u["serial"], u["condition"], u["condition_note"]) for u in r["units"]]
      == [("Unit 1", "2201A", "working", ""), ("Shelf", "2201B", "broken", "No display")], r.get("units"))
member.api("DELETE", f"/v1/assets/{r['id']}")
st, r = member.api("POST", A, {"kind": "tool", "name": "x", "unit_list": [{"condition": "working"}, {"condition": "exploded"}]})
check("refused: a unit with an unknown condition, naming the unit", st == 400 and "Unit 2" in r.get("message", ""), (st, r))
st, r = member.api("POST", A, {"kind": "tool", "name": "x", "unit_list": [{"condition": "working"}] * 51})
check("refused: more than 50 units", st == 400, st)
st, one = member.api("POST", A, {"kind": "tool", "name": "Variac"})
st, r = member.api("GET", f"/v1/assets/{one['id']}")
st, r = member.api("DELETE", f"/v1/assets/{one['id']}/units/{r['units'][0]['id']}")
check("a tool keeps at least one unit", st == 400 and r.get("error") == "last_unit", (st, r))
st, r = member.api("DELETE", f"/v1/assets/{scopes['id']}/units/{u2}")
check("other units can be removed", st == 204, st)
member.api("DELETE", f"/v1/assets/{one['id']}")

# --- listing and visibility ------------------------------------------------------------------
st, r = member.api("GET", A)
check("members see every kind, with counts", st == 200 and r["counts"] == {"device": 1, "tool": 2, "part": 1} and r["total"] == 4 and r["can_add"], r.get("counts"))
st, r = member.api("GET", A + "?kind=device")
check("the list filters by kind", [a["name"] for a in r["assets"]] == ["Grundig 5040 W/3D"] and r["total"] == 1, r)
st, r = call("GET", API + A)
check("signed out (public workshop): devices and tools, never parts", st == 200 and {a["kind"] for a in r["assets"]} == {"device", "tool"}
      and "part" not in r["counts"] and not r["can_add"], r.get("counts"))
st, _ = call("GET", API + A + "?kind=part")
check("signed out: asking for parts is refused", st == 403, st)
st, _ = call("GET", API + f"/v1/assets/{part['id']}")
check("signed out: a part's page is not found (stock is members only)", st == 404, st)
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("signed out: a device's page shows, read-only", st == 200 and r["name"] == "Grundig 5040 W/3D" and not r["can_edit"] and r["workshop"]["slug"] == slug, r)
st, r = viewer.api("GET", f"/v1/assets/{part['id']}")
check("a viewer (a member) sees parts, read-only", st == 200 and not r["can_edit"], (st, r.get("can_edit")))
# --- search and filters ----------------------------------------------------------------------------
def names(query, who=member):
    st, r = (who.api("GET", A + "?" + query) if who else call("GET", API + A + "?" + query))
    return st, sorted(a["name"] for a in r.get("assets", [])), r
st, n, r = names("q=grundig")
check("search: by brand", n == ["Grundig 5040 W/3D"] and r["total"] == 1 and r["counts"]["device"] == 1 and r["counts"]["tool"] == 0, (n, r.get("counts")))
st, n, _ = names("q=FLUKE%2087v")
check("search: several words, any case, all must match", n == ["Fluke 87V"], n)
st, n, _ = names("q=a12345")
check("search: by serial number", n == ["Grundig 5040 W/3D"], n)
st, n, _ = names("q=spare")
check("search: by a tool unit's name", n == ["Fluke 87V"], n)
st, n, r = names("q=100%25")
check("search: % and _ are plain characters", st == 200 and n == [] and r["total"] == 0, (st, n))
st, n, r = names("q=capacitor", who=None)
check("search: signed out, parts never match", st == 200 and n == [] and "part" not in r["counts"], (n, r.get("counts")))
st, n, _ = names("kind=device&status=received")
st2, n2, r2 = names("kind=device&status=done")
check("filter: devices by repair status", n == ["Grundig 5040 W/3D"] and n2 == [] and r2["total"] == 0, (n, n2))
st, n, r = names("kind=tool&attention=true")
check("filter: tools needing attention", n == ["Fluke 87V"] and r["total"] == 1, (n, r.get("total")))
st, _, _ = names("kind=device&status=lost")
check("filter: an unknown status is refused", st == 400, st)

owner.api("PATCH", f"/v1/workshops/{slug}", {"name": "Asset Bench", "description": "", "visibility": "private"})
st, _ = call("GET", API + f"/v1/assets/{dev['id']}")
st2, _ = outsider.api("GET", A)
check("private workshop: its assets are not found for outsiders", st == 404 and st2 == 404, (st, st2))
owner.api("PATCH", f"/v1/workshops/{slug}", {"name": "Asset Bench", "description": "", "visibility": "public"})
st, _ = call("GET", API + "/v1/assets/999999999")
check("an unknown asset is 404", st == 404, st)

# --- editing ------------------------------------------------------------------------------------
st, r = member.api("PATCH", f"/v1/assets/{dev['id']}", {"status": "in_repair", "notes": "Replaced C12. Hum gone, FM weak."})
check("a member updates a device's status and notes", st == 200 and r["status"] == "in_repair" and r["notes"].startswith("Replaced C12") and r["year"] == 1957, r)
st, r = member.api("PATCH", f"/v1/assets/{part['id']}", {"quantity": 999, "name": "Capacitor 47µF 450V"})
check("editing a part never changes its stock (that goes through /stock)", st == 200 and r["quantity"] == 12 and r["name"].endswith("450V"), r)
st, _ = viewer.api("PATCH", f"/v1/assets/{dev['id']}", {"name": "hacked"})
check("a viewer cannot edit", st == 403, st)

# --- logbook ------------------------------------------------------------------------------------
L = f"/v1/assets/{dev['id']}/log"
st, r = member.api("GET", f"/v1/assets/{dev['id']}")
check("logbook: a status change from the edit form is logged by itself", [(e["status"], e["body"]) for e in r.get("log", [])] == [("in_repair", "")], r.get("log"))
st, e1 = member.api("POST", L, {"body": "Replaced C12. Hum gone."})
check("logbook: a member writes an entry", st == 201 and e1["body"] == "Replaced C12. Hum gone." and "status" not in e1, (st, e1))
st, e2 = member.api("POST", L, {"body": "Aligned the IF.", "status": "testing"})
st2, r = member.api("GET", f"/v1/assets/{dev['id']}")
check("logbook: an entry can move the repair status", st == 201 and e2["status"] == "testing" and r["status"] == "testing", (st, e2, r.get("status")))
st, e3 = member.api("POST", L, {"body": "", "status": "testing"})
check("logbook: an empty entry that changes nothing is refused", st == 400 and e3.get("error") == "empty", (st, e3))
st, _ = viewer.api("POST", L, {"body": "viewer"})
check("logbook: a viewer cannot write", st == 403, st)
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("logbook: visitors read it (public workshop), newest first, nothing editable", [e["body"] for e in r["log"]][:2] == ["Aligned the IF.", "Replaced C12. Hum gone."]
      and not any(e["can_edit"] for e in r["log"]), r.get("log"))
st, r = owner.api("GET", f"/v1/assets/{dev['id']}")
check("logbook: the workshop owner may edit anyone's entry", all(e["can_edit"] for e in r["log"]), r.get("log"))
st, r = member.api("PATCH", f"{L}/{e1['id']}", {"body": "Replaced C12 and C13. Hum gone."})
check("logbook: its author edits an entry", st == 200 and r["body"].startswith("Replaced C12 and C13"), (st, r))
st, mine = owner.api("POST", L, {"body": "Owner's note"})
st, _ = member.api("PATCH", f"{L}/{mine['id']}", {"body": "changed by member"})
check("logbook: a member cannot edit someone else's entry", st == 403, st)
st, _ = member.api("DELETE", f"{L}/{e1['id']}")
check("logbook: its author removes an entry", st == 204, st)
st, r = member.api("POST", f"/v1/assets/{part['id']}/log", {"body": "x"})
check("logbook: parts have none", st == 400 and r.get("error") == "no_logbook", (st, r))
st, r = call("GET", API + f"/v1/workshops/{slug}/log")
check("logbook: the workshop feed lists the latest entries with their item", st == 200 and r["entries"][0]["body"] == "Owner's note"
      and r["entries"][0]["asset_name"] == "Grundig 5040 W/3D", r.get("entries", [])[:1])

# --- logbook photos ------------------------------------------------------------------------------
def log_photo(who, data=None):
    data = data or png(800, 600, (200, 60, 40))
    st, up = who.api("POST", f"{L}/photos/upload", {"content_type": "image/png", "size": len(data)})
    assert st == 200, (st, up)
    assert put(up["url"], data, up["headers"]) in (200, 204)
    return up["key"]

k1, k2 = log_photo(member), log_photo(member)
st, pe = member.api("POST", L, {"body": "Burnt resistor R14 found.", "photo_keys": [k1, k2], "photo_captions": ["  R14, the burnt one  "]})
check("logbook photos: an entry is saved with two photos, the first with a caption", st == 201 and len(pe.get("photos", [])) == 2
      and pe["photos"][0]["width"] == 800 and [p["caption"] for p in pe["photos"]] == ["R14, the burnt one", ""], (st, pe))
got = fetch(pe["photos"][0]["thumb_url"])
check("logbook photos: they are served as JPEG", got[0] == 200 and got[1] == "image/jpeg", got[:2])
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("logbook photos: visitors see them with the entry", any(len(x.get("photos", [])) == 2 for x in r["log"]), [len(x.get("photos", [])) for x in r["log"]])
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "Burnt resistor R14 found; replaced.", "photo_keys": [log_photo(member)], "photo_captions": ["New R14 fitted"],
                                              "captions": [{"id": pe["photos"][1]["id"], "caption": "Next to it: C9, fine"}]})
st2, r2 = member.api("GET", f"/v1/assets/{dev['id']}")
mine = next(x for x in r2["log"] if x["id"] == pe["id"])
check("logbook photos: more can be added when editing, and captions changed", st == 200 and [p["caption"] for p in mine["photos"]]
      == ["R14, the burnt one", "Next to it: C9, fine", "New R14 fitted"], (st, [p["caption"] for p in mine.get("photos", [])]))
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "x", "captions": [{"id": pe["photos"][0]["id"], "caption": "x" * 501}]})
check("logbook photos: a caption is at most 500 characters", st == 400 and r.get("error") == "invalid_caption", (st, r))
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "x", "photo_keys": [log_photo(member) for _ in range(4)]})
check("logbook photos: at most 6 per entry", st == 400, (st, r))
st, r = member.api("POST", L, {"body": "x", "photo_keys": [f"tmp/asset-photo/{dev['id']}/stolen"]})
check("logbook photos: only this entry's own uploads", st == 400 and r.get("error") == "invalid_key", (st, r))
st, r = member.api("POST", L, {"body": "", "photo_keys": [log_photo(member, b"not a png at all")]})
check("logbook photos: a file that is not really an image is refused", st == 400 and r.get("error") == "invalid_image", (st, r))
gone_photo = mine["photos"][0]
st, _ = member.api("DELETE", f"{L}/{pe['id']}/photos/{gone_photo['id']}")
check("logbook photos: removing one deletes its files", st == 204 and gone_soon(gone_photo["url"], gone_photo["thumb_url"]), st)
st, _ = viewer.api("DELETE", f"{L}/{pe['id']}/photos/{mine['photos'][1]['id']}")
check("logbook photos: a viewer cannot remove them", st == 403, st)
st, _ = member.api("DELETE", f"{L}/{pe['id']}")
check("logbook photos: removing the entry deletes its photos' files", st == 204 and gone_soon(mine["photos"][1]["url"], mine["photos"][2]["url"]), st)

# --- tools used in logbook entries: each tool keeps its jobs ---------------------------------------
st, te = member.api("POST", L, {"body": "Checked the HT with the meter.", "tool_ids": [scopes["id"], tool["id"], scopes["id"]]})
check("tools used: an entry lists its tools (each once)", st == 201 and [t["tool_id"] for t in te.get("tools", [])] == [scopes["id"], tool["id"]], (st, te.get("tools")))
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("tools used: visitors see them with the entry (tools are public)", any([t["tool_name"] for t in x.get("tools", [])] == ["Fluke 87V", "Tektronix 465"] for x in r["log"]), [x.get("tools") for x in r["log"]][:3])
st, r = call("GET", API + f"/v1/assets/{scopes['id']}")
check("tools used: the tool lists the job, with the device and the entry's first line", r.get("used_in_total") == 1 and r["used_in"][0]["asset_name"] == "Grundig 5040 W/3D"
      and r["used_in"][0]["excerpt"] == "Checked the HT with the meter." and r["used_in"][0]["entry_id"] == te["id"], r.get("used_in"))
st, r = member.api("PATCH", f"{L}/{te['id']}", {"body": "Checked the HT with the meter.", "tool_ids": [tool["id"]]})
st2, r2 = call("GET", API + f"/v1/assets/{scopes['id']}/used-in")
check("tools used: editing the entry changes its tools; the other tool's job goes", st == 200 and r2["used_in"] == [], (st, r2))
st, r = member.api("PATCH", f"{L}/{te['id']}", {"body": "Checked the HT with the meter."})
st2, d = member.api("GET", f"/v1/assets/{dev['id']}")
mine = next(x for x in d["log"] if x["id"] == te["id"])
check("tools used: saving without tools leaves them as they are", [t["tool_id"] for t in mine.get("tools", [])] == [tool["id"]], mine.get("tools"))
st, r = member.api("POST", f"/v1/assets/{scopes['id']}/log", {"body": "x", "tool_ids": [scopes["id"]]})
check("tools used: an item cannot list itself", st == 400, (st, r))
st, r = member.api("POST", L, {"body": "x", "tool_ids": [part["id"]]})
check("tools used: only this workshop's tools", st == 400 and r.get("error") == "unknown_tool", (st, r))
st, r = member.api("POST", L, {"body": "", "tool_ids": [tool["id"]]})
check("tools used: an entry may be only its tools", st == 201, (st, r))
member.api("DELETE", f"{L}/{r['id']}")
member.api("DELETE", f"{L}/{te['id']}")

# --- long lists come a page at a time (cursor: older than the last one shown) -----------------
st, pd = member.api("POST", A, {"kind": "device", "name": "Paging test radio"})
PL = f"/v1/assets/{pd['id']}/log"
st, pp = member.api("POST", A, {"kind": "part", "name": "Paging test resistor", "quantity": 100})
made = [member.api("POST", PL, {"body": f"Step {i}", "parts": [{"part_id": pp["id"], "quantity": 1}]})[1]["id"] for i in range(25)]
st, d = member.api("GET", f"/v1/assets/{pd['id']}")
check("paging: the item comes with the 20 newest logbook entries, the total and that more remain",
      len(d["log"]) == 20 and d["log_total"] == 25 and d.get("log_has_more") is True and d["log"][0]["body"] == "Step 24", (len(d["log"]), d.get("log_total"), d.get("log_has_more")))
st, nxt = member.api("GET", f"{PL}?before={d['log'][-1]['id']}")
check("paging: the next page is the 5 older ones, none twice, and no more after them",
      [e["body"] for e in nxt["entries"]] == [f"Step {i}" for i in range(4, -1, -1)] and nxt["has_more"] is False, [e["body"] for e in nxt["entries"]])
member.api("POST", PL, {"body": "A new one meanwhile"})
st, nxt2 = member.api("GET", f"{PL}?before={d['log'][-1]['id']}")
check("paging: an entry added meanwhile does not shift the next page", [e["body"] for e in nxt2["entries"]] == [e["body"] for e in nxt["entries"]], [e["body"] for e in nxt2["entries"]])
st, fr = member.api("GET", f"{PL}?from={made[2]}")
check("paging: a link to an old entry starts at it", [e["body"] for e in fr["entries"]] == ["Step 2", "Step 1", "Step 0"], [e["body"] for e in fr["entries"]])
st, r = call("GET", API + f"{PL}?before=abc")
check("paging: a bad cursor is refused", st == 400, st)
st, r = call("GET", API + f"{PL}?limit=500")
check("paging: visitors page through a public logbook too; at most 200 at once", st == 200 and len(r["entries"]) == 26, len(r.get("entries", [])))
st, d = member.api("GET", f"/v1/assets/{pd['id']}")
check("paging: parts used come with their totals and a first page", d["parts_used_uses"] == 25 and d["parts_used_pieces"] == 25 and len(d["parts_used"]) == 20 and d.get("parts_used_has_more") is True,
      (d.get("parts_used_uses"), d.get("parts_used_pieces"), len(d.get("parts_used", []))))
st, r = member.api("GET", f"/v1/assets/{pd['id']}/parts-used?before={d['parts_used'][-1]['id']}")
check("paging: ...and the rest on the next page", st == 200 and len(r["parts_used"]) == 5 and r["has_more"] is False, (st, len(r.get("parts_used", []))))
st, r = call("GET", API + f"/v1/assets/{pd['id']}/parts-used")
check("paging: parts used are never for visitors", st == 403, st)
st, pr = member.api("GET", f"/v1/assets/{pp['id']}")
check("paging: a part's stock history comes 20 at a time, with its total", len(pr["stock"]) == 20 and pr["stock_total"] == 26 and pr.get("stock_has_more") is True, (len(pr["stock"]), pr.get("stock_total")))
st, r = member.api("GET", f"/v1/assets/{pp['id']}/stock?before={pr['stock'][-1]['id']}")
check("paging: ...the older changes after it, down to the starting stock", len(r["stock"]) == 6 and r["stock"][-1]["reason"] == "Starting stock" and r["has_more"] is False, [m["reason"] for m in r.get("stock", [])])

# --- the workshop's logbook: every device's and tool's entries ---------------------------------------
WL = f"/v1/workshops/{slug}/logbook"
st, e_tool = member.api("POST", f"/v1/assets/{scopes['id']}/log", {"body": "Calibrated the meter."})
st, r = member.api("GET", WL)
kinds = {x["asset_kind"] for x in r["entries"]}
check("workshop logbook: entries of devices and tools together, newest first, with their item and the total",
      st == 200 and r["entries"][0]["asset_name"] == "Fluke 87V" and kinds == {"device", "tool"} and r["total"] >= 2 and r["can_write"] is True, (st, kinds, r.get("total")))
st, r = member.api("GET", WL + "?open=1")
check("workshop logbook: Open jobs keeps devices not done", st == 200 and all(x["asset_kind"] == "device" and x.get("asset_status") != "done" for x in r["entries"]), [(x["asset_name"], x.get("asset_status")) for x in r["entries"]])
st, r = member.api("GET", WL + "?photos=1")
check("workshop logbook: With photos keeps entries with photos", st == 200 and all(x.get("photos") for x in r["entries"]), len(r.get("entries", [])))
st, r = call("GET", API + WL)
check("workshop logbook: visitors read it (public workshop), without parts and without writing", st == 200 and not r["can_write"] and not any("parts" in x for x in r["entries"]), (st, r.get("can_write")))
st, r = member.api("GET", A + "?kind=device&open=true")
check("on the bench: the devices not done yet", st == 200 and all(x["status"] != "done" for x in r["assets"]), [(x["name"], x["status"]) for x in r.get("assets", [])])
member.api("DELETE", f"/v1/assets/{scopes['id']}/log/{e_tool['id']}")

# --- device owner: personal data, for the workshop's people only ---------------------------------
OWNER = {"name": "Ruth Calder", "address": "12 Mill Lane\nHebden Bridge", "contact": "+44 7700 900123"}
st, r = member.api("PATCH", f"/v1/assets/{dev['id']}", {"owner": OWNER})
check("a member records who a device belongs to", st == 200 and r.get("owner") == OWNER, (st, r.get("owner")))
st, r = member.api("PATCH", f"/v1/assets/{dev['id']}", {"notes": "Replaced C12. Hum gone, FM weak."})
check("...and editing other fields keeps the owner", st == 200 and r.get("owner") == OWNER, r.get("owner"))
st, r = viewer.api("GET", f"/v1/assets/{dev['id']}")
check("a viewer (one of the workshop's people) sees the owner", st == 200 and r.get("owner") == OWNER, r.get("owner"))
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("signed out: the device shows, its owner never", st == 200 and "owner" not in r and "Ruth" not in json.dumps(r), r.get("owner"))
st, r = outsider.api("GET", f"/v1/assets/{dev['id']}")
check("a signed-in outsider never sees the owner either", st == 200 and "owner" not in r, r.get("owner"))
st, r = member.api("GET", A + "?kind=device")
check("lists never carry the owner, even for members", "Ruth" not in json.dumps(r), r)
st, r = member.api("PATCH", f"/v1/assets/{dev['id']}", {"owner": {"name": "x" * 121}})
check("refused: an owner's name over 120 characters", st == 400, (st, r))
st, r = member.api("POST", A, {"kind": "tool", "name": "Owned tool", "owner": OWNER})
check("tools have no owner record (devices only)", st == 201 and "owner" not in r, r)
member.api("DELETE", f"/v1/assets/{r['id']}")
st, r = member.api("POST", A, {"kind": "device", "name": "Customer radio", "owner": {"name": "  Sam  ", "contact": "sam@example.org"}})
check("a device can be added with its owner", st == 201 and r.get("owner") == {"name": "Sam", "address": "", "contact": "sam@example.org"}, r.get("owner"))
member.api("DELETE", f"/v1/assets/{r['id']}")

# --- stock ----------------------------------------------------------------------------------------
st, r = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -2, "reason": "Used in the Grundig"})
check("using 2 parts: 12 -> 10", st == 200 and r["quantity"] == 10, (st, r))
st, r = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -11, "reason": "Too many"})
check("stock cannot go below zero", st == 400 and r.get("error") == "not_enough", (st, r))
st, r = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": 0})
check("a change of 0 is refused", st == 400, st)
st, r = member.api("POST", f"/v1/assets/{dev['id']}/stock", {"delta": 1})
check("only parts have stock", st == 400 and r.get("error") == "not_a_part", (st, r))
st, r = member.api("GET", f"/v1/assets/{part['id']}")
moves = [(m["delta"], m["reason"]) for m in r["stock"]]
check("the part keeps its stock history, newest first", moves == [(-2, "Used in the Grundig"), (12, "Starting stock")] and r["quantity"] == 10, moves)
st2, found = member.api("GET", A + "?kind=device&q=grundig")
check("a member finds the device to use parts for by searching (the Used for dialog)", [d["id"] for d in found.get("assets", [])] == [dev["id"]] and "device_choices" not in r, found.get("assets"))
st, r = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -3, "reason": "Power supply", "device_id": dev["id"]})
check("parts used: taking 3 for a device", st == 200 and r["quantity"] == 7, (st, r))
st, r = member.api("GET", f"/v1/assets/{part['id']}")
check("parts used: the part's history names the device", r["stock"][0].get("device_id") == dev["id"] and r["stock"][0].get("device_name") == "Grundig 5040 W/3D", r["stock"][0])
st, r = member.api("GET", f"/v1/assets/{dev['id']}")
check("parts used: the device lists them", [(u["part_name"], u["quantity"]) for u in r.get("parts_used", [])] == [("Capacitor 47µF 450V", 3)], r.get("parts_used"))
st, r = viewer.api("GET", f"/v1/assets/{dev['id']}")
check("parts used: a viewer (a member) sees them too", len(r.get("parts_used", [])) == 1, r.get("parts_used"))
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("parts used: never shown to visitors (parts are members only)", "parts_used" not in r and "Capacitor" not in json.dumps(r), r.get("parts_used"))
st, r = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": 2, "device_id": dev["id"]})
check("parts used: adding stock cannot name a device", st == 400, (st, r))
st, r = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -1, "device_id": part["id"]})
check("parts used: only a device, project or tool of this workshop (never a part)", st == 400 and r.get("error") == "unknown_device", (st, r))
member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": 3, "reason": "Back in the drawer"})

# --- logbook: parts used in an entry (even beyond the stock) ---------------------------------------
st, r = member.api("GET", f"/v1/assets/{part['id']}")
before = r["quantity"]
st, e = member.api("POST", L, {"body": "Recapped the PSU.\nAll caps 105 °C.", "parts": [{"part_id": part["id"], "quantity": 2}, {"part_id": part["id"], "quantity": 1}]})
check("logbook parts: an entry takes parts from stock (repeats add up)", st == 201 and [(p["part_id"], p["part_name"], p["quantity"]) for p in e.get("parts", [])] == [(part["id"], "Capacitor 47µF 450V", 3)], (st, e))
st, r = member.api("GET", f"/v1/assets/{part['id']}")
check("logbook parts: the stock went down and the history names the device and the entry's first line",
      r["quantity"] == before - 3 and r["stock"][0]["reason"] == "Recapped the PSU." and r["stock"][0].get("device_id") == dev["id"], (r["quantity"], r["stock"][0]))
st, e2 = member.api("POST", L, {"body": "", "parts": [{"part_id": part["id"], "quantity": before}]})
st2, r = member.api("GET", f"/v1/assets/{part['id']}")
check("logbook parts: using more than the stock is allowed; the stock goes below zero", st == 201 and r["quantity"] == -3, (st, e2, r.get("quantity")))
st, r3 = member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -1})
check("logbook parts: the part's own page still will not take below zero", st == 400 and r3.get("error") == "not_enough", (st, r3))
st, r = member.api("GET", f"/v1/assets/{dev['id']}")
check("logbook parts: members see the parts in the entries", any(x.get("parts") for x in r["log"]), [x.get("parts") for x in r["log"]][:3])
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("logbook parts: visitors never do", not any("parts" in x for x in r["log"]) and "Capacitor" not in json.dumps(r), [x.get("parts") for x in r["log"]][:3])
st, r = member.api("POST", L, {"body": "x", "parts": [{"part_id": tool["id"], "quantity": 1}]})
check("logbook parts: only this workshop's parts", st == 400 and r.get("error") == "unknown_part", (st, r))
st, r = member.api("POST", L, {"body": "x", "parts": [{"part_id": part["id"], "quantity": 0}]})
check("logbook parts: at least one of each", st == 400, (st, r))
member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": before + 3, "reason": "Recount"})

# Editing the parts of an entry: the stock follows.
st, part2 = member.api("POST", A, {"kind": "part", "name": "Resistor 1k 1W", "quantity": 10})
def stock_of(p):
    return member.api("GET", f"/v1/assets/{p}")[1]["quantity"]
s1, s2 = stock_of(part["id"]), stock_of(part2["id"])
st, pe = member.api("POST", L, {"body": "Replaced two caps.", "parts": [{"part_id": part["id"], "quantity": 2}]})
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "Replaced three caps and a resistor.", "parts": [{"part_id": part["id"], "quantity": 3}, {"part_id": part2["id"], "quantity": 1}]})
check("logbook parts edit: one more cap and a new resistor take from stock", st == 200 and stock_of(part["id"]) == s1 - 3 and stock_of(part2["id"]) == s2 - 1, (st, r, stock_of(part["id"]), stock_of(part2["id"])))
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "Replaced one cap.", "parts": [{"part_id": part["id"], "quantity": 1}]})
st2, d = member.api("GET", f"/v1/assets/{dev['id']}")
mine = next(x for x in d["log"] if x["id"] == pe["id"])
check("logbook parts edit: fewer, and the resistor taken off, go back to stock", st == 200 and stock_of(part["id"]) == s1 - 1 and stock_of(part2["id"]) == s2
      and [(p["part_id"], p["quantity"]) for p in mine["parts"]] == [(part["id"], 1)], (st, mine.get("parts")))
st, r = member.api("GET", f"/v1/assets/{part['id']}")
check("logbook parts edit: the part's history keeps one line for the entry", sum(1 for m in r["stock"] if m["reason"] == "Replaced two caps.") == 1
      and next(m for m in r["stock"] if m["reason"] == "Replaced two caps.")["delta"] == -1, [m for m in r["stock"]][:4])
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "Replaced one cap (text only)."})
check("logbook parts edit: saving without parts leaves them as they are", st == 200 and stock_of(part["id"]) == s1 - 1, (st, stock_of(part["id"])))
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "No parts after all.", "parts": []})
check("logbook parts edit: all taken off, all back in stock", st == 200 and stock_of(part["id"]) == s1, (st, stock_of(part["id"])))
st, r = member.api("PATCH", f"{L}/{pe['id']}", {"body": "x", "parts": [{"part_id": tool["id"], "quantity": 1}]})
check("logbook parts edit: only this workshop's parts", st == 400 and r.get("error") == "unknown_part", (st, r))
member.api("DELETE", f"{L}/{pe['id']}")
member.api("DELETE", f"/v1/assets/{part2['id']}")

# Editing an entry's status: the device follows the latest entry that has one.
st, last = member.api("POST", L, {"body": "Ready for testing.", "status": "testing"})
st, r = member.api("PATCH", f"{L}/{last['id']}", {"body": "Ready for testing.", "status": "done"})
st2, d = member.api("GET", f"/v1/assets/{dev['id']}")
check("logbook status edit: the latest entry's new status is the device's", st == 200 and r.get("status") == "done" and d["status"] == "done", (st, r.get("status"), d["status"]))
older = next(x for x in d["log"] if x.get("status") and x["id"] != last["id"])
st, r = member.api("PATCH", f"{L}/{older['id']}", {"body": older["body"], "status": "received"})
st2, d = member.api("GET", f"/v1/assets/{dev['id']}")
check("logbook status edit: an older entry's status leaves the device as it is", st == 200 and d["status"] == "done", (st, d["status"]))
st, r = member.api("PATCH", f"{L}/{last['id']}", {"body": "Ready for testing.", "status": ""})
st2, d = member.api("GET", f"/v1/assets/{dev['id']}")
prev = next(x["status"] for x in d["log"] if x.get("status"))
check("logbook status edit: taking the status off the latest goes back to the one before", st == 200 and "status" not in r and d["status"] == prev, (st, r, d["status"], prev))
st, r = member.api("PATCH", f"{L}/{last['id']}", {"body": "x", "status": "lost"})
check("logbook status edit: an unknown status is refused", st == 400, st)
member.api("DELETE", f"{L}/{last['id']}")
member.api("PATCH", f"{L}/{older['id']}", {"body": older["body"], "status": older["status"]})


# --- photos ---------------------------------------------------------------------------------------
def upload(who, asset_id, data, content_type="image/png", caption=""):
    st, up = who.api("POST", f"/v1/assets/{asset_id}/photos/upload", {"content_type": content_type, "size": len(data)})
    if st != 200:
        return st, up
    if put(up["url"], data, up["headers"]) not in (200, 204):
        return 0, "upload failed"
    return who.api("POST", f"/v1/assets/{asset_id}/photos", {"key": up["key"], "caption": caption})

st, p1 = upload(member, dev["id"], png(1200, 800, (30, 90, 160)), caption="Front, before the repair")
check("a member adds a photo with a caption", st == 201 and p1["caption"] == "Front, before the repair" and p1["width"] == 1200, (st, p1))
st, p2 = upload(member, dev["id"], png(3000, 1500, (160, 90, 30)))
check("a big photo is scaled to 2048 px, a caption is optional", st == 201 and p2["width"] == 2048 and p2["height"] == 1024 and p2["caption"] == "", (st, p2))
st, body = fetch(p1["thumb_url"])[0], fetch(p1["thumb_url"])
check("the thumbnail is a JPEG served from the media store", body[0] == 200 and body[1] == "image/jpeg", body[:2])
st, r = member.api("PATCH", f"/v1/assets/{dev['id']}/photos/{p2['id']}", {"caption": "Rear panel: antenna in, speaker out, fused mains"})
check("a caption can be added later", st == 200 and r["caption"].startswith("Rear panel"), (st, r))
st, r = member.api("PATCH", f"/v1/assets/{dev['id']}/photos/{p2['id']}", {"caption": "x" * 501})
check("a caption is at most 500 characters", st == 400, st)
st, _ = viewer.api("PATCH", f"/v1/assets/{dev['id']}/photos/{p2['id']}", {"caption": "viewer"})
check("a viewer cannot caption photos", st == 403, st)
member.api("POST", f"/v1/assets/{dev['id']}/photos/{p2['id']}/cover")
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("the cover photo comes first, with its caption", [p["id"] for p in r["photos"]] == [p2["id"], p1["id"]]
      and r["photos"][0]["caption"].startswith("Rear panel") and r["cover_thumb_url"] == r["photos"][0]["thumb_url"], r.get("photos"))
st, r = member.api("GET", A + "?kind=device")
check("the inventory list shows the cover thumbnail and photo count", r["assets"][0]["cover_thumb_url"] == p2["thumb_url"] and r["assets"][0]["photo_count"] == 2, r["assets"][0])
order_url = f"/v1/assets/{dev['id']}/photos/order"
st, _ = member.api("PUT", order_url, {"ids": [p1["id"], p2["id"]]})
st2, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("photos can be put in a new order; the first becomes the cover", st == 204 and [p["id"] for p in r["photos"]] == [p1["id"], p2["id"]]
      and r["cover_thumb_url"] == p1["thumb_url"], (st, r.get("photos")))
st, r = member.api("PUT", order_url, {"ids": [p2["id"]]})
check("an order that misses a photo is refused", st == 409 and r.get("error") == "stale_order", (st, r))
st, r = member.api("PUT", order_url, {"ids": [p2["id"], p2["id"]]})
check("an order that repeats a photo is refused", st == 409, (st, r))
st, r = member.api("PUT", order_url, {"ids": [p2["id"], 999999999]})
check("an order with another asset's photo is refused", st == 409, (st, r))
st, _ = viewer.api("PUT", order_url, {"ids": [p2["id"], p1["id"]]})
check("a viewer cannot reorder photos", st == 403, st)
member.api("PUT", order_url, {"ids": [p2["id"], p1["id"]]})
st, r = upload(member, dev["id"], b"<svg xmlns='http://www.w3.org/2000/svg'><script>alert(1)</script></svg>", "image/svg+xml")
check("SVG is refused before upload", st == 400, (st, r))
st, r = upload(member, dev["id"], b"not really a png at all", "image/png")
check("a file that is not really an image is refused after upload", st == 400 and r.get("error") == "invalid_image", (st, r))
st, r = viewer.api("POST", f"/v1/assets/{dev['id']}/photos/upload", {"content_type": "image/png", "size": 100})
check("a viewer cannot upload photos", st == 403, st)
st, r = member.api("POST", f"/v1/assets/{tool['id']}/photos", {"key": f"tmp/asset-photo/{dev['id']}/stolen"})
check("an upload made for another asset cannot be attached", st == 400 and r.get("error") == "invalid_key", (st, r))
member.api("DELETE", f"/v1/assets/{dev['id']}/photos/{p1['id']}")
check("deleting a photo removes its files", gone_soon(p1["url"], p1["thumb_url"]), p1["url"])

# --- documents: PDFs and links, for the workshop's people only ------------------------------------
D = f"/v1/assets/{dev['id']}/documents"
st, r = member.api("GET", f"/v1/assets/{dev['id']}")
check("documents: members get the (empty) list", r.get("documents") == [], r.get("documents"))
st, r = call("GET", API + f"/v1/assets/{dev['id']}")
check("documents: visitors never get it", "documents" not in r, r.get("documents"))
st, link = member.api("POST", D, {"title": "Schematic on Radiomuseum", "url": "https://www.radiomuseum.org/r/grundig_5040w3d.html"})
check("documents: a member adds a link", st == 201 and not link["is_file"] and link["url"].startswith("https://www.radiomuseum.org/"), (st, link))
for bad, why in [("javascript:alert(1)", "javascript:"), ("ftp://example.org/x.pdf", "ftp"), ("https://user:pw@example.org/", "credentials in it")]:
    st, r = member.api("POST", D, {"title": "x", "url": bad})
    check(f"documents: a link with {why} is refused", st == 400 and r.get("error") == "invalid_url", (st, r))
st, r = member.api("POST", D, {"title": "  ", "url": "https://example.org/"})
check("documents: a title is required", st == 400 and r.get("error") == "invalid_title", (st, r))

def upload_doc(who, data, name="manual.pdf", title="Service manual"):
    st, up = who.api("POST", f"{D}/upload", {"size": len(data)})
    if st != 200:
        return st, up
    if put(up["url"], data, up["headers"]) not in (200, 204):
        return 0, "upload failed"
    return who.api("POST", D, {"key": up["key"], "file_name": name, "title": title})

PDF = b"%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n"
st, doc = upload_doc(member, PDF, name="Grundig 5040 service manual (1957).pdf")
check("documents: a member uploads a PDF, kept under a readable file name", st == 201 and doc["is_file"] and doc["size"] == len(PDF)
      and doc["url"].endswith("/Grundig-5040-service-manual-1957.pdf"), (st, doc))
got = fetch(doc["url"])
check("documents: the PDF is served as application/pdf", got[0] == 200 and got[1] == "application/pdf" and got[2] == PDF, got[:2])
st, r = upload_doc(member, png(40, 40, (1, 2, 3)), name="photo.pdf")
check("documents: a file that is not really a PDF is refused", st == 400 and r.get("error") == "not_a_pdf", (st, r))
st, r = member.api("POST", f"{D}/upload", {"size": 51 * 1024 * 1024})
check("documents: at most 50 MB", st == 400 and r.get("error") == "too_large", (st, r))
st, r = viewer.api("GET", f"/v1/assets/{dev['id']}")
check("documents: a viewer sees them, newest last", [d["title"] for d in r.get("documents", [])] == ["Schematic on Radiomuseum", "Service manual"], r.get("documents"))
st, _ = viewer.api("POST", f"{D}/upload", {"size": 100})
st2, _ = viewer.api("DELETE", f"{D}/{doc['id']}")
check("documents: a viewer can neither add nor remove", st == 403 and st2 == 403, (st, st2))
st, _ = member.api("DELETE", f"{D}/{doc['id']}")
check("documents: removing a PDF deletes its file", st == 204 and gone_soon(doc["url"]), (st, doc["url"]))

# --- projects: things being built, with a build status and a bill of materials ----------------------
st, proj = member.api("POST", A, {"kind": "project", "name": "Weather station", "notes": "ESP32 + BME280"})
check("projects: a member adds a project; it starts as an idea", st == 201 and proj["kind"] == "project" and proj["status"] == "idea", (st, proj))
st, r = member.api("POST", A, {"kind": "project", "name": "x", "status": "in_repair"})
check("projects: a repair status is not a build status", st == 400, (st, r))
PJ = f"/v1/assets/{proj['id']}"
st, r = member.api("POST", f"{PJ}/log", {"body": "Wired the BME280 on I2C.", "status": "breadboard", "parts": [{"part_id": part["id"], "quantity": 2}], "tool_ids": [scopes["id"]]})
st2, pr = member.api("GET", PJ)
check("projects: a logbook entry moves the build status and uses parts and tools", st == 201 and pr["status"] == "breadboard" and pr.get("parts_used_pieces") == 2, (st, pr.get("status"), pr.get("parts_used_pieces")))
st, r = member.api("POST", f"{PJ}/bom", {"lines": [{"part_id": part["id"], "quantity": 2}]})
st2, r2 = member.api("POST", f"{PJ}/bom", {"lines": [{"part_id": part["id"], "quantity": 5}]})
line = r2["bom"][0] if st2 == 200 else {}
stock_now = member.api("GET", f"/v1/assets/{part['id']}")[1]["quantity"]
check("bom: adding a part again sets how many; used and stock come with it", st == 200 and len(r2["bom"]) == 1 and line["needed"] == 5 and line["used"] == 2 and line["stock"] == stock_now
      and line["missing"] == max(3 - max(stock_now, 0), 0), (st2, r2))
st, r = member.api("PATCH", f"{PJ}/bom/{line['id']}", {"quantity": stock_now + 10})
st2, pr = member.api("GET", PJ)
check("bom: changing how many it needs; more than the stock is missing", st == 204 and pr["bom"][0]["missing"] == stock_now + 10 - 2 - stock_now, (st, pr.get("bom")))
st, sh = member.api("GET", f"/v1/workshops/{slug}/shopping")
mine = next((i for i in sh.get("items", []) if i["part_id"] == part["id"]), None)
check("shopping list: what the open projects still need beyond the stock", st == 200 and mine and mine["to_buy"] == 8 and "Weather station" in mine["projects"], (st, mine))
st, r = call("GET", API + PJ)
check("bom: never for visitors (it lists parts)", "bom" not in r and r["status"] == "breadboard", r.get("bom"))
st, r = viewer.api("GET", PJ)
st2, _ = viewer.api("POST", f"{PJ}/bom", {"lines": [{"part_id": part["id"], "quantity": 1}]})
check("bom: a viewer sees it but cannot change it", r.get("bom") and st2 == 403, (st2, r.get("bom")))
st, r = call("GET", API + f"/v1/workshops/{slug}/shopping")
check("shopping list: members only", st in (401, 403), st)
st, r = member.api("POST", f"/v1/assets/{dev['id']}/bom", {"lines": [{"part_id": part["id"], "quantity": 1}]})
check("bom: only projects have one", st == 400 and r.get("error") == "not_a_project", (st, r))
st, r = member.api("GET", WL + "?kind=project")
check("workshop logbook: kind=project keeps the projects' entries", st == 200 and r["entries"] and all(x["asset_kind"] == "project" for x in r["entries"]) and r["total"] == len(r["entries"]), (st, [x["asset_kind"] for x in r.get("entries", [])]))
st, r = member.api("GET", WL + "?kind=device&open=1")
check("workshop logbook: kinds combine with open", st == 200 and all(x["asset_kind"] == "device" for x in r["entries"]), st)
st, r = member.api("GET", WL + "?kind=part")
check("workshop logbook: parts are not a logbook kind", st == 400, st)
st, r = member.api("GET", A + "?open=true")
check("on the bench: projects not working yet are on it too", any(x["id"] == proj["id"] for x in r["assets"]), [x["name"] for x in r.get("assets", [])])
member.api("PATCH", PJ, {"status": "working"})
st, sh = member.api("GET", f"/v1/workshops/{slug}/shopping")
check("shopping list: a working project needs nothing more", not any(i["part_id"] == part["id"] for i in sh["items"]), sh["items"])
st, r = member.api("GET", A + "?open=true")
check("on the bench: a working project is off it", not any(x["id"] == proj["id"] for x in r["assets"]), st)
member.api("DELETE", f"{PJ}/bom/{line['id']}")
member.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": 2, "reason": "Back from the project"})

# --- deleting ------------------------------------------------------------------------------------
st, _ = viewer.api("DELETE", f"/v1/assets/{tool['id']}")
check("a viewer cannot delete", st == 403, st)
st, mine = owner.api("POST", A, {"kind": "tool", "name": "Owner's soldering station"})
st, _ = member.api("DELETE", f"/v1/assets/{mine['id']}")
check("a member cannot delete what someone else added", st == 403, st)
st, _ = member.api("DELETE", f"/v1/assets/{tool['id']}")
check("a member can delete what they added", st == 204, st)
st, _ = owner.api("DELETE", f"/v1/assets/{dev['id']}")
check("the owner can delete anything, and its photos go too", st == 204 and gone_soon(p2["url"]), st)

# --- web pages ------------------------------------------------------------------------------------
st, wdev = member.api("POST", A, {"kind": "device", "name": "Braun T 1000", "brand": "Braun", "year": 1963, "notes": "World receiver."})
st, wpart = member.api("POST", A, {"kind": "part", "name": "ECC83", "quantity": 4})
anon, mb, vb = Browser(), Browser(), Browser()
mb.login(member)
vb.login(viewer)
INV = f"/workshops/{slug}/inventory"
REP = f"/workshops/{slug}/repairs"
PRJ = f"/workshops/{slug}/projects"
st, _, html = anon.get(REP)
check("web: signed out, Repairs lists devices", st == 200 and "Braun T 1000" in html and "ECC83" not in html and "Add repair" not in html, st)
st, _, html = anon.get(INV)
check("web: signed out, the inventory lists tools, never devices or parts", st == 200 and "Braun T 1000" not in html and "ECC83" not in html and "Add to inventory" not in html, st)
st, loc, _ = anon.get(f"{INV}/{wdev['id']}?tab=photos")
check("web: an old inventory address of a device moves to Repairs", st == 301 and loc.endswith(f"{REP}/{wdev['id']}?tab=photos"), (st, loc))
st, _, html = mb.get(INV)
check("web: a member sees parts and the Parts filter", "ECC83" in html and re.search(r"Parts\s*<span[^>]*>\s*[\d.]+k?\s*</span>", re.sub(r"<!--.*?-->", "", html)) is not None, st)
check("web: ...and the add button", "Add to inventory" in html, st)
st, _, html = anon.get(f"{REP}/{wdev['id']}")
ld = re.findall(r'<script type="application/ld\+json">(.*?)</script>', html, re.S)
product = next((n for n in json.loads(ld[0])["@graph"] if n.get("@type") == "IndividualProduct"), {}) if ld else {}
check("web: a device page is public and indexed, as an IndividualProduct", st == 200 and 'content="index' in html
      and product.get("name") == "Braun T 1000" and product.get("productionDate") == "1963" and product.get("brand", {}).get("name") == "Braun", product)
st, _, html = anon.get(f"{INV}/{wpart['id']}")
check("web: a part's page is not found when signed out", st == 404, st)
st, _, html = mb.get(f"{INV}/{wpart['id']}")
check("web: members see a part, with stock and its history, never indexed", st == 200 and "Stock: 4" in html and 'content="noindex' in html, st)
st, loc, _ = mb.post(f"{INV}/{wpart['id']}?/stock", amount="3", direction="out", reason="Two amplifiers")
st, _, html = mb.get(f"{INV}/{wpart['id']}")
check("web: using 3 from the part page leaves 1 (works without JavaScript)", "Stock: 1" in html and "Two amplifiers" in html, st)
st, loc, _ = vb.get(f"{INV}/new")
check("web: a viewer is sent away from the add page", st == 303 and loc.endswith(INV), (st, loc))
st, loc, _ = vb.get(f"{REP}/{wdev['id']}/edit")
check("web: ...and from the edit page", st == 303, (st, loc))
st, loc, _ = mb.post(f"{INV}/new?/save", kind="tool", name="Weller WECP-20", brand="Weller", year="", serial="", notes="", status="", quantity="")
check("web: a member adds a tool from the form (no JavaScript)", st == 303 and loc.endswith("/edit"), (st, loc))
st, loc, _ = mb.post(f"{INV}/new?/save", kind="tool", name="Hameg HM203", brand="Hameg", year="", notes="",
                     unit_label=["Bench", ""], unit_serial=["A1", "A2"], unit_condition=["working", "needs_calibration"], unit_note=["", "Drifts"])
st, _, html = mb.get(loc.removesuffix("/edit"))
check("web: a tool is added with two units from the form (no JavaScript)", "Bench" in html and "Unit 2" in html and "Needs calibration" in html and "Drifts" in html, (st, loc))
st, _, html = mb.post(f"{REP}/new?/save", kind="device", name="", brand="", year="", serial="", notes="")
check("web: the form shows the API's message when something is wrong", st == 400 and "Please give it a name" in html, st)
other_ws_slug = owner.api("POST", "/v1/workshops", {"name": "Other bench", "description": "", "visibility": "public"})[1]["slug"]
st, _, _ = anon.get(f"/workshops/{other_ws_slug}/repairs/{wdev['id']}")
check("web: an asset only opens under its own workshop", st == 404, st)
st, _, html = anon.get(f"{INV}/{scopes['id']}")
check("web: a tool's page lists its units and their condition", st == 200 and "Unit 1" in html and "Spare" in html and "Broken" in html and "Save unit" not in html, st)
st, _, html = mb.get(f"{INV}/{scopes['id']}")
unit1 = re.search(r'name="unit_id" value="(\d+)"', html).group(1)
st, _, _ = mb.post(f"{INV}/{scopes['id']}?/updateUnit", unit_id=unit1, label="Bench", serial="111", condition="needs_calibration", condition_note="Due in March")
st, _, html = anon.get(f"{INV}/{scopes['id']}")
check("web: a member changes a unit's condition (works without JavaScript)", "Needs calibration" in html and "Due in March" in html and "Bench" in html, st)
member.api("PATCH", f"/v1/assets/{wdev['id']}", {"owner": {"name": "Ruth Calder", "address": "12 Mill Lane", "contact": "+44 7700 900123"}})
st, _, html = anon.get(f"{REP}/{wdev['id']}?tab=details")
check("web: visitors never see a device's owner (asking for the Details tab gets the Overview)", st == 200 and "Ruth Calder" not in html and "Mill Lane" not in html and "Device owner" not in html, st)
st, _, html = vb.get(f"{REP}/{wdev['id']}?tab=details")
check("web: the workshop's people see the owner on the Details tab, the phone as a call link", "Ruth Calder" in html and "12 Mill Lane" in html and 'href="tel:+447700900123"' in html, st)
st, loc, _ = mb.post(f"{REP}/{wdev['id']}/edit?/save", name="Braun T 1000", brand="Braun", model="", year="1963", serial="", notes="World receiver.",
                     status="testing", owner_name="Ruth Calder", owner_address="12 Mill Lane", owner_contact="ruth@example.org")
st, _, html = mb.get(f"{REP}/{wdev['id']}?tab=details")
check("web: the owner is edited from the form (no JavaScript), email as a mail link", 'href="mailto:ruth@example.org"' in html, st)
st, _, html = anon.get(f"{REP}?q=braun")
check("web: searching Repairs (no JavaScript) shows the matches and their count", st == 200 and "Braun T 1000" in html and "matching" in html and "Weller" not in html, st)
st, _, html = mb.get(f"{INV}?kind=tool&attention=1")
check("web: the tools filter for those needing attention", st == 200 and "Hameg HM203" in html and "Weller" not in html, st)
st, _, _ = mb.post(f"{REP}/{wdev['id']}?/addLog", body="Dial lamp replaced.", status="in_repair")
st, _, html = anon.get(f"{REP}/{wdev['id']}")
check("web: a logbook entry written from the page (no JavaScript) shows to visitors", "Dial lamp replaced." in html and "Status: In repair" in html and "Add to logbook" not in html, st)
st, _, html = anon.get(f"/workshops/{slug}")
check("web: the feed shows the logbook entry", "Dial lamp replaced." in html and "Status set to In repair" in html, st)
st, loc, _ = mb.post(f"{INV}/{wpart['id']}?/stock", amount="1", direction="out", reason="", device_id=str(wdev["id"]))
st, _, html = mb.get(f"{REP}/{wdev['id']}?tab=parts")
check("web: parts used from the part page (no JavaScript) show on the device's Parts used tab", "Parts used" in html and "ECC83" in html, st)
st, _, html = anon.get(f"{REP}/{wdev['id']}?tab=parts")
check("web: ...but never for visitors", "Parts used" not in html and "ECC83" not in html, st)
st, _, html = mb.post(f"{REP}/{wdev['id']}?tab=details&/addLink", title="Owner's manual", url="https://example.org/braun-t1000.pdf")
check("web: after adding a link without JavaScript the page stays on the Details tab", st == 200 and 'aria-current="page"' in html and "Owner" in html and "braun-t1000.pdf" in html, st)
st, _, html = mb.get(f"{REP}/{wdev['id']}?tab=details")
check("web: a member adds a document link from the page (no JavaScript) and sees it", "Owner&#39;s manual" in html or "Owner's manual" in html, st)
st, _, html = anon.get(f"{REP}/{wdev['id']}?tab=details")
check("web: visitors never see the documents", "braun-t1000.pdf" not in html and "Documents" not in html, st)
st, _, html = mb.get(f"{REP}/{wdev['id']}/label")
check("web: a member prints an item's label: a QR code, its name and number", st == 200 and "<svg" in html and "Braun T 1000" in html and f"#{wdev['id']}" in html, st)
st, loc, _ = anon.get(f"{REP}/{wdev['id']}/label")
check("web: visitors are sent back to the item from its label page", st == 303 and loc.endswith(f"{REP}/{wdev['id']}"), (st, loc))
st, loc, _ = mb.get(f"{INV}/labels?kind=device&q=braun")
check("web: the old label sheet address for devices moves to Repairs", st == 301 and loc.endswith(f"{REP}/labels?q=braun"), (st, loc))
st, _, html = mb.get(f"{INV}/labels?kind=tool")
check("web: the Inventory's label sheet has tools, never devices", st == 200 and "Braun T 1000" not in html and "Weller" in html, st)
st, _, html = mb.get(f"{REP}/labels")
check("web: a sheet of labels for a page of Repairs", st == 200 and len(re.findall(r'class="asset-label[ "]', html)) >= 1 and "Braun T 1000" in html and "Weller" not in html, st)
st, loc, _ = vb.get(f"{INV}/labels")
check("web: a viewer cannot print labels", st == 303, (st, loc))
member.api("PATCH", f"/v1/assets/{wdev['id']}", {"notes": "Schematic: https://example.org/braun-t1000.pdf (page 4).\nNot a link: javascript:alert(1)"})
st, _, html = anon.get(f"{REP}/{wdev['id']}")
check("web: web addresses in the notes are links (new tab, nofollow); nothing else is",
      'href="https://example.org/braun-t1000.pdf"' in html and 'rel="noopener noreferrer nofollow ugc"' in html and 'href="javascript' not in html, st)
check("web: a device opens on its Logbook tab, Photos next to it", re.search(r'aria-current="page"[^>]*>.*?Logbook', html, re.S) is not None and "Photos" in html, st)
st, _, html = mb.get(f"{INV}/{wpart['id']}")
check("web: a part opens on its Stock tab", "Stock:" in html and re.search(r'aria-current="page"[^>]*>.*?Stock', html, re.S) is not None, st)
st, _, html = anon.get(f"{INV}/{scopes['id']}")
check("web: a tool's units are on its Logbook tab", "Unit 1" in html or "Bench" in html, st)
st, _, html = mb.get(f"{REP}/{pd['id']}")
check("web: the logbook shows 20 entries and a Show older link (works without JavaScript)", html.count("log-entry-") >= 20 and "log_before=" in html and "Show older entries" in html, st)
older = re.search(r'href="\?log_before=(\d+)', html).group(1)
st, _, html = mb.get(f"{REP}/{pd['id']}?log_before={older}")
check("web: ...which opens the older entries, with a way back to the newest", "You are looking at older entries" in html
      and f'id="log-entry-{made[0]}"' in html and f'id="log-entry-{made[24]}"' not in html, st)
st, _, html = mb.get(f"{REP}/{pd['id']}?log_from={made[1]}")
check("web: a link to an old entry shows the logbook from it", f'id="log-entry-{made[1]}"' in html and f'id="log-entry-{made[2]}"' not in html, st)
st, _, html = mb.get(f"{INV}/{pp['id']}")
check("web: a part's stock history has a Show older link", "stock_before=" in html and "Show older changes" in html, st)
member.api("DELETE", f"/v1/assets/{pd['id']}")
member.api("DELETE", f"/v1/assets/{pp['id']}")
st, _, _ = anon.get("/sitemaps/items-99.xml")
st2, _, _ = anon.get("/sitemaps/nothing-1.xml")
check("web: sitemap files past the end, or of no kind, are not found", st == 404 and st2 == 404, (st, st2))
st, _, html = anon.get(f"/workshops/{slug}/logbook")
check("web: the workshop's Logbook is in the menu and readable by visitors, without New entry", st == 200 and "Logbook" in html and "New entry" not in html, st)
st, _, html = mb.get(f"/workshops/{slug}/logbook?for={wdev['id']}")
check("web: a member chooses an item and gets the entry form for it", st == 200 and "New entry: Braun T 1000" in html and 'name="asset_id"' in html, st)
st, loc, _ = mb.post(f"/workshops/{slug}/logbook?/addLog", asset_id=str(wdev["id"]), body="Written from the workshop logbook.", status="")
st2, _, html = mb.get(f"/workshops/{slug}/logbook")
check("web: an entry written there (no JavaScript) lands on the item and back on the logbook", st == 303 and loc.endswith("/logbook") and "Written from the workshop logbook." in html, (st, loc))
st, _, html = anon.get(f"/workshops/{slug}/logbook?for={wdev['id']}")
check("web: visitors never get the entry form", "New entry:" not in html, st)
st, wproj = member.api("POST", A, {"kind": "project", "name": "Plant watering timer", "notes": "Pins:\n```\nD2  pump relay\nA0  soil sensor\n```\nThe relay is on `D2`."})
st, _, html = anon.get(f"{PRJ}/{wproj['id']}")
check("web: a project page shows its build status and code blocks in monospace", st == 200 and "Build status" in html and "<pre" in html and "D2  pump relay" in html and "<code" in html, st)
st, _, html = mb.get(f"{PRJ}/{wproj['id']}?tab=bom")
check("web: members get the project's BOM tab", st == 200 and "Bill of materials" in html and "Add parts it needs" in html, st)
st, _, html = mb.get(f"/workshops/{slug}/logbook?kind=projects")
check("web: the Logbook's Projects chip shows project entries, not repairs", st == 200 and "Wired the BME280 on I2C." in html and "Dial lamp replaced." not in html, st)
st, _, html = mb.get(f"/workshops/{slug}/logbook")
check("web: the Logbook groups the bench: repairs, then projects", "Repairs on the bench" in html and "Projects on the bench" in html and html.index("Repairs on the bench") < html.index("Projects on the bench"), st)
check("web: ...and no link to the old devices list", "inventory?kind=device" not in html, st)
st, _, html = mb.get(f"/workshops/{slug}/logbook?kind=tools&open=1")
check("web: tools have no Open only filter", st == 200 and "Open only" not in html and "on the bench" not in html, st)
member.api("POST", f"/v1/assets/{wproj['id']}/bom", {"lines": [{"part_id": wpart["id"], "quantity": 2}]})
st, _, html = mb.get(f"/workshops/{slug}/logbook?for={wproj['id']}")
check("web: an entry for a project offers its BOM's parts and the code hint", st == 200 and "From the BOM:" in html and "to go" in html and "Code: put it between" in html, st)
st, r = member.api("POST", f"/v1/assets/{wproj['id']}/bom", {"lines": [{"part_id": wpart["id"], "quantity": 3}]})
bl = r["bom"][0]["id"] if st == 200 else 0
need = lambda: member.api("GET", f"/v1/assets/{wproj['id']}")[1]["bom"][0]["needed"]
mb.post(f"{PRJ}/{wproj['id']}?tab=bom&/setBom", line_id=str(bl), quantity="3", step="1")
check("web: + on the BOM stepper adds one (works without JavaScript)", need() == 4, need())
mb.post(f"{PRJ}/{wproj['id']}?tab=bom&/setBom", line_id=str(bl), quantity="1", step="-1")
check("web: - never goes below 1", need() == 1, need())
mb.post(f"{PRJ}/{wproj['id']}?tab=bom&/setBom", line_id=str(bl), quantity="12")
check("web: a typed number is saved as it is", need() == 12, need())
stock0 = member.api("GET", f"/v1/assets/{wpart['id']}")[1]["quantity"]
st, _, _ = mb.post(f"{PRJ}/{wproj['id']}?tab=bom&/partStock", part_id=str(wpart["id"]), amount="5", direction="in", reason="Bought at the market")
check("web: Stock on a BOM line adds to the part's stock", member.api("GET", f"/v1/assets/{wpart['id']}")[1]["quantity"] == stock0 + 5, st)
mb.post(f"{PRJ}/{wproj['id']}?tab=bom&/partStock", part_id=str(wpart["id"]), amount="2", direction="out", reason="")
check("web: ...and takes out", member.api("GET", f"/v1/assets/{wpart['id']}")[1]["quantity"] == stock0 + 3, st)
st, _, html = mb.post(f"{PRJ}/{wproj['id']}?tab=bom&/partStock", part_id=str(wpart["id"]), amount="0", direction="in")
check("web: ...asking for a whole number above 0", st == 400, st)
st, _, _ = vb.post(f"{PRJ}/{wproj['id']}?tab=bom&/partStock", part_id=str(wpart["id"]), amount="1", direction="in")
check("web: a viewer cannot change stock from the BOM", member.api("GET", f"/v1/assets/{wpart['id']}")[1]["quantity"] == stock0 + 3, st)
st, _, html = mb.get(f"{PRJ}/{wproj['id']}?tab=bom")
check("web: the BOM shows the stepper, no Save button", 'aria-label="One more ' in html and 'name="step"' in html and ">Save<" not in html.split("Bill of materials", 1)[-1].split("Add parts it needs", 1)[0], st)
st, loc, _ = mb.get(f"{INV}/shopping")
check("web: the old shopping list address moves to Projects", st == 301 and loc.endswith(f"{PRJ}/shopping"), (st, loc))
st, _, html = mb.get(f"{PRJ}/shopping")
check("web: the shopping list page opens for members", st == 200 and "Shopping list" in html, st)
st, _, html = anon.get(f"{PRJ}/shopping")
check("web: ...and not for visitors", st == 404, st)
st, _, _, locs = sitemap_locs(anon)
check("web: public devices are in the sitemap, parts are not", any(l.endswith(f"{REP}/{wdev['id']}") for l in locs) and not any(l.endswith(f"{INV}/{wpart['id']}") for l in locs), st)

# --- the workshop is deleted: assets stay with whoever made them -----------------------------------
st, keep = member.api("POST", A, {"kind": "device", "name": "Philips BX998A"})
owner.api("DELETE", f"/v1/workshops/{slug}", {"confirm_name": "Asset Bench"})
st, r = member.api("GET", f"/v1/assets/{keep['id']}")
check("after the workshop is deleted, its maker keeps the asset", st == 200 and r["name"] == "Philips BX998A" and "workshop" not in r and r["can_edit"], (st, r))
st, _ = owner.api("GET", f"/v1/assets/{keep['id']}")
check("...and nobody else can see it", st == 404, st)

print("all asset checks passed")
