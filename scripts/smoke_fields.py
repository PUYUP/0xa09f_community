#!/usr/bin/env python3
"""
End-to-end check of the border between electronics and vehicles: every item is
marked with one of them, what hangs on it is marked the same, and neither
shows up where the other is looked at.

  python3 scripts/smoke_fields.py

Needs auth, api and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Member, call, check  # noqa: E402

a = Member("fld")
tag = secrets.token_hex(3)


def anon(path):
    return call("GET", API + path)


def shop(name, fields=None):
    body = {"name": f"{name} {tag}", "description": "", "visibility": "public"}
    if fields is not None:
        body["fields"] = fields
    st, w = a.api("POST", "/v1/workshops", body)
    check(f"workshop {name} made", st == 201, (st, w))
    return w


def add(w, **body):
    return a.api("POST", f"/v1/workshops/{w['slug']}/assets", body)


# ---- what a workshop works on
el, ve, bo = shop("Radio bench"), shop("Garage", ["vehicle"]), shop("Both benches", ["vehicle", "electronics"])
check("a workshop does electronics unless it says otherwise", el["fields"] == ["electronics"], el["fields"])
check("...or vehicles, or both", ve["fields"] == ["vehicle"] and bo["fields"] == ["electronics", "vehicle"], (ve["fields"], bo["fields"]))
check("...nothing else", a.api("POST", "/v1/workshops", {"name": "x", "fields": ["boats"]})[0] == 400)
check("...and not nothing", a.api("POST", "/v1/workshops", {"name": "x", "fields": []})[0] == 400)

# ---- every item is marked
st, radio = add(el, kind="device", name="Valve radio")
check("an item takes its workshop's only field", st == 201 and radio["field"] == "electronics", (st, radio))
st, r = add(el, kind="device", name="Beetle", field="vehicle")
check("an electronics workshop takes no vehicles", st == 400 and r.get("field") == "field", (st, r))
st, r = add(bo, kind="device", name="What is it?")
check("a workshop that does both must say which", st == 400 and r.get("field") == "field", (st, r))
check("a repair is never both", add(bo, kind="device", name="x", field="both")[0] == 400)
check("a project is never both", add(bo, kind="project", name="x", field="both")[0] == 400)
check("an unknown field is refused", add(bo, kind="tool", name="x", field="boats")[0] == 400)

word = f"zq{tag}"
model = f"Scout {tag}"
st, car = add(bo, kind="device", name=f"Car {word}", brand="Meridian", model=model, field="vehicle", vehicle_type="car", first_entry=f"Rust in both sills. {word} #rust{tag}")
check("a vehicle", st == 201 and car["field"] == "vehicle", (st, car))
st, amp = add(bo, kind="device", name=f"Amplifier {word}", brand="Meridian", model=model, field="electronics", first_entry=f"Hum on both channels. {word} #rust{tag}")
check("an electronics repair beside it", st == 201 and amp["field"] == "electronics", (st, amp))
check("no breadboard for a vehicle project", add(bo, kind="project", name="Trailer", field="vehicle", vehicle_type="other", status="breadboard")[0] == 400)
st, trailer = add(bo, kind="project", name="Trailer", field="vehicle", vehicle_type="other", status="building")
check("...building is fine", st == 201, (st, trailer))
st, r = a.api("POST", f"/v1/assets/{trailer['id']}/log", {"body": "On a breadboard", "status": "breadboard"})
check("...nor in its logbook", st == 400, (st, r))

# ---- parts and tools stay in their field
st, cap = add(bo, kind="part", name="Capacitor 47uF", quantity=10, field="electronics")
st, seal = add(bo, kind="part", name="Door seal", quantity=10, field="vehicle")
st, bolt = add(bo, kind="part", name="Bolt M6", quantity=10, field="both")
st, meter = add(bo, kind="tool", name="Multimeter", field="both")
st, scope = add(bo, kind="tool", name="Oscilloscope", field="electronics")
check("a part and a tool may be for both", bolt["field"] == "both" and meter["field"] == "both", (bolt, meter))


def log(item, **body):
    return a.api("POST", f"/v1/assets/{item['id']}/log", {"body": "Work", **body})


st, r = log(car, parts=[{"part_id": cap["id"], "quantity": 1}])
check("an electronics part is not used on a vehicle", st == 400 and r["error"] == "field_mismatch" and "Both" in r["message"], (st, r))
check("...and the stock is untouched", a.api("GET", f"/v1/assets/{cap['id']}")[1]["quantity"] == 10)
st, r = log(amp, parts=[{"part_id": seal["id"], "quantity": 1}])
check("a vehicle part is not used on electronics", st == 400 and r["error"] == "field_mismatch", (st, r))
st, r = log(car, tool_ids=[scope["id"]])
check("nor is a tool of the other field", st == 400 and r["error"] == "field_mismatch", (st, r))
st, r = a.api("POST", f"/v1/assets/{car['id']}/bom", {"lines": [{"part_id": cap["id"], "quantity": 1}]})
check("nor needed for it", st == 400 and r["error"] == "field_mismatch", (st, r))
st, r = log(car, parts=[{"part_id": bolt["id"], "quantity": 2}, {"part_id": seal["id"], "quantity": 1}], tool_ids=[meter["id"]])
check("its own and those for both are", st == 201, (st, r))
check("...on electronics too", log(amp, parts=[{"part_id": bolt["id"], "quantity": 1}, {"part_id": cap["id"], "quantity": 1}])[0] == 201)

# ---- marked differently later
st, r = a.api("PATCH", f"/v1/assets/{bolt['id']}", {"field": "vehicle"})
check("a part used in both fields cannot be marked with one", st == 400 and r["error"] == "field_mismatch", (st, r))
st, r = a.api("PATCH", f"/v1/assets/{car['id']}", {"field": "electronics"})
check("nor a vehicle with vehicle parts in it", st == 400 and r["error"] == "field_mismatch", (st, r))
st, r = a.api("PATCH", f"/v1/assets/{trailer['id']}", {"field": "electronics"})
check("an item marked wrongly can be put right", st == 200 and r["field"] == "electronics", (st, r))
st, r = a.api("PATCH", f"/v1/assets/{trailer['id']}", {"name": "Trailer lights"})
check("...and stays as it is when not asked", st == 200 and r["field"] == "electronics", (st, r))
st, r = a.api("PATCH", f"/v1/workshops/{bo['slug']}", {"fields": ["electronics"]})
check("a workshop keeps a field while it has items of it", st == 400 and r["error"] == "field_in_use", (st, r))
st, r = a.api("PATCH", f"/v1/workshops/{el['slug']}", {"fields": ["electronics", "vehicle"]})
check("...and can take one up at any time", st == 200 and r["fields"] == ["electronics", "vehicle"], (st, r))
st, r = a.api("PATCH", f"/v1/workshops/{el['slug']}", {"fields": ["electronics"]})
check("...or drop it while empty", st == 200 and r["fields"] == ["electronics"], (st, r))

# ---- looked at one field at a time
E, V = "field=electronics", "field=vehicle"


def names(path, key):
    st, r = anon(path)
    check(f"GET {path.split('?')[0]}", st == 200, (st, r))
    return [x["name"] for x in r[key]]


base = f"/v1/workshops/{bo['slug']}/assets?kind=device"
check("its list, one field", names(f"{base}&{V}", "assets") == [car["name"]] and names(f"{base}&{E}", "assets") == [amp["name"]])
st, r = anon(f"/v1/workshops/{bo['slug']}/assets?{V}")
check("...and the counts with it (the meter is for both)", r["counts"]["device"] == 1 and r["counts"]["tool"] == 1, r["counts"])
check("an unknown field is refused", anon(f"{base}&field=boats")[0] == 400)
for f, mine, other in ((V, car, amp), (E, amp, car)):
    st, r = anon(f"/v1/search?q={word}&{f}")
    got = [i["name"] for i in r["items"]], [e["asset"]["name"] for e in r["entries"]]
    check(f"search, {f}", got == ([mine["name"]], [mine["name"]]) and r["counts"]["items"] == 1 and r["counts"]["entries"] == 1, got)
    st, r = anon(f"/v1/workshops/{bo['slug']}/feed?{f}")
    seen = {i["asset"]["id"] for i in r["items"]}
    check(f"feed, {f}", mine["id"] in seen and other["id"] not in seen, seen)
    st, r = anon(f"/v1/workshops/{bo['slug']}/logbook?{f}")
    seen = {i["asset_id"] for i in r["entries"]}
    check(f"logbook, {f}", mine["id"] in seen and other["id"] not in seen, seen)
    st, r = anon(f"/v1/tags/rust{tag}?{f}")
    check(f"tag, {f}", st == 200 and [i["entry"]["asset_id"] for i in r["items"]] == [mine["id"]] and r["counts"]["entries"] == 1, (st, r))
st, r = anon(f"/v1/search?q={word}")
check("search, both fields", r["counts"]["items"] == 2, r["counts"])

a.api("POST", f"/v1/assets/{car['id']}/help", {"note": "How to jack it without bending the sill?"})
ids = lambda f: {i["id"] for i in anon(f"/v1/help?{f}")[1]["items"]}  # noqa: E731
check("help wanted, one field", car["id"] in ids(V) and car["id"] not in ids(E))
slugs = lambda f: {w["slug"] for w in anon(f"/v1/discover/workshops?{f}&q={tag}")[1]["workshops"]}  # noqa: E731
check("workshops by what they work on", slugs(V) == {ve["slug"], bo["slug"]} and slugs(E) == {el["slug"], bo["slug"]}, (slugs(V), slugs(E)))

# ---- a model belongs to one field
M = f"/v1/models/meridian/scout{tag}"
st, me = anon(M)
st2, mv = anon(f"{M}?{V}")
check("two models of the same name stay two", st == st2 == 200 and [i["name"] for i in me["items"]] == [amp["name"]] and [i["name"] for i in mv["items"]] == [car["name"]], (me.get("items"), mv.get("items")))
check("...each item points at its own", anon(f"/v1/assets/{car['id']}")[1]["model_page"]["field"] == "vehicle" and anon(f"/v1/assets/{amp['id']}")[1]["model_page"]["others"] == 0)

print("\nAll field checks passed.")
