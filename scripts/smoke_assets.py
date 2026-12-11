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

from testkit import API, Browser, Member, call, check, fetch, gone, png, put  # noqa: E402

owner, member, viewer, outsider = Member("aowner"), Member("amember"), Member("aviewer"), Member("aoutsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Asset Bench", "description": "", "visibility": "public"})
slug = w["slug"]
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
A = f"/v1/workshops/{slug}/assets"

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

# --- photos ---------------------------------------------------------------------------------------
def gone_soon(*urls, seconds=10):
    """Files are removed in the background after the API answers: wait a little."""
    import time
    end = time.time() + seconds
    while time.time() < end:
        if all(gone(u) for u in urls):
            return True
        time.sleep(0.5)
    return False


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
st, _, html = anon.get(INV)
check("web: signed out, the inventory lists devices, never parts", st == 200 and "Braun T 1000" in html and "ECC83" not in html and "Add to inventory" not in html, st)
st, _, html = mb.get(INV)
check("web: a member sees parts and the Parts filter", "ECC83" in html and re.search(r"Parts\s*<span[^>]*>\s*[\d.]+k?\s*</span>", re.sub(r"<!--.*?-->", "", html)) is not None, st)
check("web: ...and the add button", "Add to inventory" in html, st)
st, _, html = anon.get(f"{INV}/{wdev['id']}")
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
st, loc, _ = vb.get(f"{INV}/{wdev['id']}/edit")
check("web: ...and from the edit page", st == 303, (st, loc))
st, loc, _ = mb.post(f"{INV}/new?/save", kind="tool", name="Weller WECP-20", brand="Weller", year="", serial="", notes="", status="", quantity="")
check("web: a member adds a tool from the form (no JavaScript)", st == 303 and loc.endswith("/edit"), (st, loc))
st, loc, _ = mb.post(f"{INV}/new?/save", kind="tool", name="Hameg HM203", brand="Hameg", year="", notes="",
                     unit_label=["Bench", ""], unit_serial=["A1", "A2"], unit_condition=["working", "needs_calibration"], unit_note=["", "Drifts"])
st, _, html = mb.get(loc.removesuffix("/edit"))
check("web: a tool is added with two units from the form (no JavaScript)", "Bench" in html and "Unit 2" in html and "Needs calibration" in html and "Drifts" in html, (st, loc))
st, _, html = mb.post(f"{INV}/new?/save", kind="device", name="", brand="", year="", serial="", notes="")
check("web: the form shows the API's message when something is wrong", st == 400 and "Please give it a name" in html, st)
other_ws_slug = owner.api("POST", "/v1/workshops", {"name": "Other bench", "description": "", "visibility": "public"})[1]["slug"]
st, _, _ = anon.get(f"/workshops/{other_ws_slug}/inventory/{wdev['id']}")
check("web: an asset only opens under its own workshop", st == 404, st)
st, _, html = anon.get(f"{INV}/{scopes['id']}")
check("web: a tool's page lists its units and their condition", st == 200 and "Unit 1" in html and "Spare" in html and "Broken" in html and "Save unit" not in html, st)
st, _, html = mb.get(f"{INV}/{scopes['id']}")
unit1 = re.search(r'name="unit_id" value="(\d+)"', html).group(1)
st, _, _ = mb.post(f"{INV}/{scopes['id']}?/updateUnit", unit_id=unit1, label="Bench", serial="111", condition="needs_calibration", condition_note="Due in March")
st, _, html = anon.get(f"{INV}/{scopes['id']}")
check("web: a member changes a unit's condition (works without JavaScript)", "Needs calibration" in html and "Due in March" in html and "Bench" in html, st)
member.api("PATCH", f"/v1/assets/{wdev['id']}", {"owner": {"name": "Ruth Calder", "address": "12 Mill Lane", "contact": "+44 7700 900123"}})
st, _, html = anon.get(f"{INV}/{wdev['id']}")
check("web: visitors never see a device's owner", st == 200 and "Ruth Calder" not in html and "Mill Lane" not in html and "Device owner" not in html, st)
st, _, html = vb.get(f"{INV}/{wdev['id']}")
check("web: the workshop's people see the owner, the phone as a call link", "Ruth Calder" in html and "12 Mill Lane" in html and 'href="tel:+447700900123"' in html, st)
st, loc, _ = mb.post(f"{INV}/{wdev['id']}/edit?/save", name="Braun T 1000", brand="Braun", model="", year="1963", serial="", notes="World receiver.",
                     status="testing", owner_name="Ruth Calder", owner_address="12 Mill Lane", owner_contact="ruth@example.org")
st, _, html = mb.get(f"{INV}/{wdev['id']}")
check("web: the owner is edited from the form (no JavaScript), email as a mail link", 'href="mailto:ruth@example.org"' in html, st)
st, _, xml = anon.get("/sitemap.xml")
check("web: public devices are in the sitemap, parts are not", f"{INV}/{wdev['id']}" in xml and f"{INV}/{wpart['id']}" not in xml, st)

# --- the workshop is deleted: assets stay with whoever made them -----------------------------------
st, keep = member.api("POST", A, {"kind": "device", "name": "Philips BX998A"})
owner.api("DELETE", f"/v1/workshops/{slug}", {"confirm_name": "Asset Bench"})
st, r = member.api("GET", f"/v1/assets/{keep['id']}")
check("after the workshop is deleted, its maker keeps the asset", st == 200 and r["name"] == "Philips BX998A" and "workshop" not in r and r["can_edit"], (st, r))
st, _ = owner.api("GET", f"/v1/assets/{keep['id']}")
check("...and nobody else can see it", st == 404, st)

print("all asset checks passed")
