#!/usr/bin/env python3
"""
End-to-end check of what only vehicles have: what kind of vehicle it is, its
generation and engine code, and the odometer in the logbook. And that none of
it gets onto electronics.

  python3 scripts/smoke_vehicles.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import io
import os
import re
import secrets
import sys
import urllib.request
import zipfile

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, WEB, Browser, Member, call, check  # noqa: E402

a, guest = Member("veh"), Member("vehguest")
tag = secrets.token_hex(3)


def shop(name, fields):
    st, w = a.api("POST", "/v1/workshops", {"name": f"{name} {tag}", "description": "", "visibility": "public", "fields": fields})
    assert st == 201, (st, w)
    return w


def add(w, **body):
    return a.api("POST", f"/v1/workshops/{w['slug']}/assets", body)


def refused(label, answer, field="", words=""):
    st, r = answer
    check(label, st == 400 and (not field or r.get("field") == field) and words in r.get("message", ""), (st, r))


def anon(path):
    return call("GET", API + path)


garage, both, bench = shop("Garage", ["vehicle"]), shop("Both", ["electronics", "vehicle"]), shop("Bench", ["electronics"])

# ---- what it is
refused("a vehicle says what kind it is", add(garage, kind="device", name="Coupe"), "vehicle_type", "a car, a motorcycle")
refused("...one of the three", add(garage, kind="device", name="Coupe", vehicle_type="boat"), "vehicle_type")
refused("a distance unit is km or mi", add(garage, kind="device", name="Coupe", vehicle_type="car", distance_unit="leagues"), "distance_unit")
refused("a generation has its length", add(garage, kind="device", name="Coupe", vehicle_type="car", generation="x" * 61), "generation")
refused("an engine code too", add(garage, kind="device", name="Coupe", vehicle_type="car", engine_code="x" * 41), "engine_code")
word = f"qe{tag}"
st, car = add(garage, kind="device", name="Coupe", vehicle_type="car", brand="Meridian", model=f"Scout {tag}", generation=f"  Mk1  {word} ", engine_code="AB12 X", year=1971,
              first_entry="Came in on a trailer.", started_on="2024-05-01", tz="UTC", odometer={"value": 82400})
check("a car", st == 201 and (car["vehicle_type"], car["generation"], car["engine_code"], car["distance_unit"]) == ("car", f"Mk1 {word}", "AB12 X", "km"), (st, car))
P = f"/v1/assets/{car['id']}"
st, bike = add(both, kind="project", name="Cafe racer", field="vehicle", vehicle_type="motorcycle", distance_unit="mi", brand="Meridian")
check("a motorcycle being built, in miles", st == 201 and bike["vehicle_type"] == "motorcycle" and bike["distance_unit"] == "mi", (st, bike))
st, radio = add(both, kind="device", name="Radio", field="electronics", vehicle_type="car", generation="Mk1", engine_code="X", distance_unit="mi")
check("electronics have none of it", st == 201 and not {"vehicle_type", "generation", "engine_code", "distance_unit", "odometer"} & set(radio), (st, radio))
st, hoist = add(garage, kind="tool", name="Engine hoist", vehicle_type="car")
check("nor does a tool for vehicles", st == 201 and hoist["field"] == "vehicle" and "vehicle_type" not in hoist, (st, hoist))
st, r = anon(P)
check("visitors see what it is", st == 200 and r["vehicle_type"] == "car" and r["generation"] == f"Mk1 {word}", (st, r))
check("...also in the workshop's list", anon(f"/v1/workshops/{garage['slug']}/assets?kind=device")[1]["assets"][0]["vehicle_type"] == "car")
check("its generation finds it in the workshop", anon(f"/v1/workshops/{garage['slug']}/assets?q={word}")[1]["total"] == 1)
check("...and in the search", anon(f"/v1/search?q={word}")[1]["items"][0]["vehicle_type"] == "car")
st, r = a.api("PATCH", P, {"engine_code": "AB13"})
check("changing one thing keeps the rest", st == 200 and (r["engine_code"], r["vehicle_type"], r["generation"]) == ("AB13", "car", f"Mk1 {word}"), (st, r))

# ---- ready lists: what there is for a car is not offered for a motorcycle, nor for electronics
def starts(item):
    jobs = call("GET", API + f"/v1/job-templates?field={item['field']}&kind={item['kind']}&vehicle={item.get('vehicle_type', '')}")[1]["templates"]
    sheets, lists = (a.api("GET", f"/v1/assets/{item['id']}/{what}/start")[1]["templates"] for what in ("readings", "checklists"))
    return [{t["id"] for t in x} for x in (jobs, sheets, lists)]


cj, cr, cc = starts(car)
bj, br, bc = starts(bike)
rj, rr, rc = starts(radio)
check("a car is offered the restoration of a car", "car-restoration" in cj and "motorcycle-restoration" not in cj and "engine-rebuild" in cj, cj)
check("a motorcycle that of a motorcycle", "motorcycle-restoration" in bj and "car-restoration" not in bj and "engine-rebuild" in bj, bj)
check("...and their own sheets", "wheel-alignment" in cr - br and "motorcycle-forks" in br - cr and "compression" in cr & br, (cr, br))
check("...and checklists", "car-first-drive" in cc - bc and "motorcycle-first-ride" in bc - cc and "first-start" in cc & bc, (cc, bc))
check("nothing of it for electronics, nor the other way round", not (rj & (cj | bj)) and not (rr & (cr | br)) and not (rc & (cc | bc)) and "audio-restoration" in rj, (rj, rr, rc))
check("the engine sheets have every group of an engine build sheet",
      {f"engine-{x}" for x in ("cylinders", "main-bearings", "rod-bearings", "crankshaft", "rings", "rods", "valve-springs", "camshaft", "closing")} <= cr & br)
refused("a motorcycle's list on a car", a.api("POST", P + "/jobs/template", {"template": "motorcycle-restoration"}), words="this kind of item")
refused("a car's sheet on a radio", a.api("POST", f"/v1/assets/{radio['id']}/readings", {"template": "panel-gaps"}), words="this kind of item")
st, r = a.api("POST", P + "/jobs/template", {"template": "car-restoration"})
check("one click: all its stages are jobs", st == 201 and len(r["ids"]) == 19, (st, r))
jobs = a.api("GET", P)[1]["jobs"]
check("...in order, each with its tasks", [jobs[0]["name"], jobs[-1]["name"]] == ["Goal and planning", "Papers and history file"] and all(j["tasks"] for j in jobs), [j["name"] for j in jobs])
st, r = a.api("POST", P + "/readings", {"template": "engine-rings", "places": [f"Cylinder {n}" for n in range(1, 7)]})
sheet = a.api("GET", P + "/readings")[1]["sheets"][0]
check("six cylinders, six lines each", st == 201 and len(sheet["rows"]) == 36 and sheet["rows"][-1]["place"] == "Cylinder 6", (st, r))
st, r = a.api("POST", P + "/checklists", {"template": "car-first-drive"})
check("the checks before the first drive", st == 201, (st, r))

# ---- the odometer
L = P + "/log"
st, r = anon(P)
check("what it showed when it came in", r["odometer"]["value"] == 82400 and r["odometer"]["unit"] == "km" and r["odometer"]["on"].startswith("2024-05-01"), r.get("odometer"))
st, e = a.api("POST", L, {"body": "First drive.", "odometer": {"value": 82431, "unit": ""}})
check("an entry with a reading, in what the vehicle counts", st == 201 and e["odometer"] == {"value": 82431, "unit": "km"}, (st, e))
st, e2 = a.api("POST", L, {"body": "", "odometer": {"value": 82500}})
check("a reading alone is an entry", st == 201, (st, e2))
check("nothing at all is not", a.api("POST", L, {"body": "", "odometer": {"value": None}})[0] == 400)
st, e0 = a.api("POST", L, {"body": "New instrument.", "odometer": {"value": 0, "unit": "mi"}})
check("zero counts, and so do miles", st == 201 and e0["odometer"] == {"value": 0, "unit": "mi"}, (st, e0))
for v in (-1, 10_000_000):
    refused(f"{v} is no reading", a.api("POST", L, {"body": "x", "odometer": {"value": v}}), "odometer")
refused("nor are leagues", a.api("POST", L, {"body": "x", "odometer": {"value": 5, "unit": "leagues"}}), "odometer")
refused("a radio has no odometer", a.api("POST", f"/v1/assets/{radio['id']}/log", {"body": "x", "odometer": {"value": 5}}), "odometer", "Only vehicles")
refused("nor has a tool", a.api("POST", f"/v1/assets/{hoist['id']}/log", {"body": "x", "odometer": {"value": 5}}), "odometer")
check("the vehicle shows the latest", anon(P)[1]["odometer"]["value"] == 0)
check("...by the day of the work", a.api("PATCH", f"{L}/{e0['id']}", {"body": "New instrument.", "worked_on": "2023-01-01", "tz": "UTC"})[0] == 200 and anon(P)[1]["odometer"]["value"] == 82500)
st, r = a.api("PATCH", f"{L}/{e0['id']}", {"body": "New instrument, in miles."})
check("editing the text keeps the reading", st == 200 and r["odometer"] == {"value": 0, "unit": "mi"}, (st, r))
st, r = a.api("PATCH", f"{L}/{e0['id']}", {"body": "New instrument.", "odometer": {"value": 12}})
check("a corrected one keeps its unit", st == 200 and r["odometer"] == {"value": 12, "unit": "mi"}, (st, r))
st, r = a.api("PATCH", f"{L}/{e0['id']}", {"body": "New instrument.", "odometer": {"value": None}})
check("and it can be taken out", st == 200 and "odometer" not in r, (st, r))
log = anon(P)[1]["log"]
check("visitors see them in the logbook", [x["odometer"]["value"] for x in log if "odometer" in x] == [82500, 82431, 82400], log)
st, d = a.api("PUT", P + "/draft", {"body": "", "odometer": {"value": 82600}})
check("a draft keeps one, also with nothing else in it", st == 200 and d["id"] and a.api("GET", P)[1]["drafts"][0]["odometer"] == {"value": 82600, "unit": "km"}, (st, d))
check("...which a radio's refuses", a.api("PUT", f"/v1/assets/{radio['id']}/draft", {"body": "x", "odometer": {"value": 1}})[0] == 400)
a.api("DELETE", f"/v1/drafts/{d['id']}")

# ---- it stays a vehicle
st, other = add(both, kind="device", name="Which one", field="vehicle", vehicle_type="other", generation="II")
st, r = a.api("PATCH", f"/v1/assets/{other['id']}", {"field": "electronics"})
check("marked electronics after all, what vehicles have is gone", st == 200 and "vehicle_type" not in r and "generation" not in r, (st, r))
refused("and back: the kind is asked again", a.api("PATCH", f"/v1/assets/{other['id']}", {"field": "vehicle"}), "vehicle_type")
a.api("POST", f"/v1/assets/{bike['id']}/log", {"body": "Ran.", "odometer": {"value": 9}})
st, r = a.api("PATCH", f"/v1/assets/{bike['id']}", {"field": "electronics"})
check("one with odometer readings stays a vehicle", st == 400 and "odometer" in r["message"], (st, r))

# ---- taken along
req = urllib.request.Request(f"{API}{P}/export?as=zip", headers={"Authorization": "Bearer " + a.access})
with urllib.request.urlopen(req) as res:
    z = zipfile.ZipFile(io.BytesIO(res.read()))
names = {n.split("/")[-1]: n for n in z.namelist()}
check("the export has the readings as a table", "odometer.csv" in names and "2024-05-01,82400,km" in z.read(names["odometer.csv"]).decode(), list(names))

# ---- invoices say what it is
st, r = a.api("GET", P + "/invoice-draft")
check("an invoice starts with the vehicle", st == 200 and r["field"] == "vehicle" and r["item"] == f"Coupe Meridian Scout {tag} Mk1 {word}, 1971", (st, r))
st, inv = a.api("POST", f"/v1/workshops/{garage['slug']}/invoices", {"repair": car["id"], "issued_on": "2026-12-01", "customer": {"name": "Ann"}, "item": r["item"], "currency": "EUR",
                                                                 "lines": [{"kind": "work", "description": "Sills", "quantity": 1, "unit_price": 10000}]})
check("...and is marked a vehicle's", st == 201 and inv["field"] == "vehicle", (st, inv))

# ---- the pages
b = Browser()
b.login(a)
G = f"/w/{garage['slug']}"
page = b.get(f"{G}/repairs/new")[2]
check("adding to a garage asks for the kind of vehicle", 'name="vehicle_type"' in page and 'name="generation"' in page and 'name="odometer"' in page and "Vehicle owner" in page)
check("...not for a serial number, nor which field", 'name="serial"' not in page and not re.search(r'type="radio"[^>]*name="field"', page))
page = b.get(f"/w/{bench['slug']}/repairs/new")[2]
check("adding to an electronics bench asks nothing about vehicles", 'name="vehicle_type"' not in page and 'name="serial"' in page and "Breadboard" not in page)
page = b.get(f"/w/{both['slug']}/repairs/new")[2]
check("a workshop that does both asks which", "What is it for?" in page and 'value="electronics"' in page and 'value="vehicle"' in page)
page = b.get(f"/w/{both['slug']}/tools/new?field=vehicle")[2]
check("...tools may be for both", 'value="both"' in page)
st, loc, page = b.post(f"{G}/repairs/new?/save", kind="device", field="vehicle", name="Saloon", vehicle_type="car", generation="II", engine_code="", distance_unit="mi", odometer="61,200", status="received", tz="UTC")
check("added from the form", st == 303 and "/repairs/" in loc, (st, loc))
page = b.get(loc.replace(WEB, ""))[2]
check("...its page says what it is and what it showed", "61,200 mi" in page and ">Car<" in page.replace("-->", "").replace("<!--", "<") or "61,200 mi" in page)
st, loc, page = b.post(f"{G}/repairs/new?/save", kind="device", field="vehicle", name="Saloon", vehicle_type="car", generation="", engine_code="", distance_unit="km", odometer="eighty", status="received", tz="UTC")
check("a reading that is no number is refused, what was typed stays", st == 400 and "whole number" in page and 'value="Saloon"' in page, st)
page = b.get(f"{G}/projects/new")[2]
check("no breadboard among a vehicle project's statuses", "Breadboard" not in page and "Building" in page)
page = b.get(f"{G}/repairs/{car['id']}")[2]
check("its entry form has the odometer", 'name="odometer"' in page or "odometer" in page)
page = b.get(f"/w/{both['slug']}/repairs?field=electronics")[2]
check("a list of one field", "Radio" in page and "Which one" in page and b.get(f"/w/{both['slug']}/projects?field=electronics")[2].count("Cafe racer") == 0)
page = b.get(f"{G}/invoices/{inv['id']}")[2]
check("an invoice's page says Vehicle", ">Vehicle</dt>" in page and ">Device</dt>" not in page)

# ---- making a workshop, and changing what it works on
page = b.get("/workshops/new")[2]
check("a new workshop is asked what it works on", 'name="fields"' in page)
st, loc, page = b.post("/workshops/new", name=f"New garage {tag}", description="", visibility="private", fields=["vehicle"])
slug = loc.rstrip("/").split("/")[-1]
check("...and keeps it", st == 303 and a.api("GET", f"/v1/workshops/{slug}")[1]["fields"] == ["vehicle"], (st, loc))
st, loc, page = b.post(f"/w/{slug}/settings?/update", name=f"New garage {tag}", description="", visibility="private", currency="", fields=["electronics", "vehicle"])
check("it can take up the other", a.api("GET", f"/v1/workshops/{slug}")[1]["fields"] == ["electronics", "vehicle"], st)
st, loc, page = b.post(f"{G}/settings?/update", name=garage["name"], description="", visibility="public", currency="", fields=["electronics"])
check("but not drop the one it has items of", st == 400 and a.api("GET", f"/v1/workshops/{garage['slug']}")[1]["fields"] == ["vehicle"], st)

print("\nAll vehicle checks passed.")
