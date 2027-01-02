#!/usr/bin/env python3
"""
End-to-end check of looking at one field only (electronics, vehicles or both)
on the pages that show everyone's work, and of services marked with theirs:

  python3 scripts/smoke_field_filter.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

a = Member("fff")
tag = secrets.token_hex(3)
word = f"zqx{tag}"


def shop(name, fields):
    st, w = a.api("POST", "/v1/workshops", {"name": f"{name} {word}", "description": "", "visibility": "public", "fields": fields})
    check(f"(workshop {name})", st == 201, (st, w))
    return w


el, ve, bo = shop("Bench", ["electronics"]), shop("Garage", ["vehicle"]), shop("Both", ["electronics", "vehicle"])
radio = a.api("POST", f"/v1/workshops/{el['slug']}/assets", {"kind": "device", "name": f"Radio {word}", "first_entry": f"Hum. #{word}"})[1]
car = a.api("POST", f"/v1/workshops/{ve['slug']}/assets", {"kind": "device", "name": f"Coupe {word}", "vehicle_type": "car", "first_entry": f"Rust. #{word}"})[1]
for item, note in ((radio, "Where does the hum come from?"), (car, "Which filler for a sill?")):
    a.api("POST", f"/v1/assets/{item['id']}/help", {"note": f"{note} {word}"})

# ---- the choice: one for every page, remembered
RADIO, CAR = f"Radio {word}", f"Coupe {word}"
PAGES = ["/", "/feed", "/help", f"/tags/{word}", f"/search?q={word}"]
web = Browser()
seen = lambda path: (lambda html: (RADIO in html, CAR in html))(web.get(path)[2])
check("without a choice both are shown", all(seen(p) == (True, True) for p in PAGES), {p: seen(p) for p in PAGES})
st, loc, _ = web.post("/field", field="vehicle", back="/help?kind=repairs")
check("choosing goes back to the page", st == 303 and loc.endswith("/help?kind=repairs"), (st, loc))
check("vehicles only, on every page", all(seen(p) == (False, True) for p in PAGES), {p: seen(p) for p in PAGES})
check("...and when it loads more", CAR in web.get("/help/more")[2] and RADIO not in web.get("/help/more")[2])
find = f"/workshops/discover?q={word}"
shops = lambda: [n for n in ("Bench", "Garage", "Both") if f"{n} {word}" in web.get(find)[2]]
check("...workshops that do them", shops() == ["Garage", "Both"], shops())
html = web.get("/help")[2]
check("...the page says which is chosen", 'aria-pressed="true"' in html and 'action="/field"' in html)
check("...Models leads to the vehicles", 'href="/models/vehicles"' in web.get("/about")[2])
web.post("/field", field="electronics", back="/")
check("electronics only", all(seen(p) == (True, False) for p in PAGES) and shops() == ["Bench", "Both"], ({p: seen(p) for p in PAGES}, shops()))
html = web.get(f"/search?q=Coupe+{word}")[2]
check("nothing found says why", "You are looking at electronics only" in html)
web.post("/field", field="boats", back="https://evil.example/")
check("anything else: both again, and never off the site", all(seen(p) == (True, True) for p in PAGES) and web.post("/field", field="", back="https://evil.example/")[1] == "/")
check("someone else's choice is their own", (lambda h: RADIO in h and CAR in h)(Browser().get("/help")[2]))

# ---- services carry their field
S = lambda w: f"/v1/workshops/{w['slug']}/services"
st, weld = a.api("POST", S(ve), {"category": "bodywork", "name": "Sill repair"})
check("a garage offers bodywork: a service for vehicles", st == 201 and weld["field"] == "vehicle", (st, weld))
st, r = a.api("POST", S(el), {"category": "bodywork", "name": "x"})
check("an electronics workshop does not", st == 400 and r.get("field") == "field", (st, r))
st, r = a.api("POST", S(bo), {"category": "repair", "name": "Repairs"})
check("a workshop that does both says what a service is for", st == 400 and r.get("field") == "field", (st, r))
made = {}
for field, category in (("electronics", "calibration"), ("vehicle", "engine"), ("both", "other")):
    st, made[field] = a.api("POST", S(bo), {"category": category, "name": f"For {field}", "field": field})
    check(f"...for {field}", st == 201 and made[field]["field"] == field, (st, made[field]))
st, r = a.api("POST", S(bo), {"category": "paint", "name": "Paint", "field": "electronics"})
check("the trades of a vehicle are always for vehicles", st == 201 and r["field"] == "vehicle", (st, r))
check("the kinds to choose from are of the workshop's field", "paint" not in call("GET", API + S(el))[1]["categories"] and call("GET", API + S(ve))[1]["categories"][0] == "bodywork")

AB = f"/v1/workshops/{bo['slug']}/assets"
amp = {"kind": "device", "field": "electronics", "name": "Amplifier"}
bike = {"kind": "device", "field": "vehicle", "vehicle_type": "motorcycle", "name": "Scrambler"}
st, r = a.api("POST", AB, amp | {"service_id": made["vehicle"]["id"]})
check("a repair is not done under a service of the other field", st == 400 and r.get("field") == "service_id" and "vehicles" in r["message"], (st, r))
st, one = a.api("POST", AB, bike | {"service_id": made["vehicle"]["id"]})
st2, two = a.api("POST", AB, amp | {"service_id": made["both"]["id"]})
check("...under its own, or one for both", (st, st2) == (201, 201), (st, one, st2, two))
st, r = a.api("PATCH", f"/v1/services/{made['both']['id']}", {"field": "vehicle"})
check("a service with such repairs keeps its field", st == 400 and "own field" in r.get("message", ""), (st, r))
st, r = a.api("PATCH", f"/v1/assets/{one['id']}", {"field": "electronics"})
check("...and so does a repair under it", st == 400 and r.get("field") == "service_id", (st, r))
a.api("PATCH", f"/v1/assets/{one['id']}", {"service_id": 0})
a.api("DELETE", f"/v1/assets/{one['id']}")
st, r = a.api("PATCH", f"/v1/workshops/{bo['slug']}", {"fields": ["electronics"]})
check("a workshop with services for vehicles still does vehicles", st == 400 and "2 services marked Vehicle" in r["message"], (st, r))

# ---- found by what they offer
offers = lambda q: [w["slug"] for w in call("GET", API + f"/v1/discover/workshops?q={word}&{q}")[1]["workshops"]]
check("Discover finds who does engines", offers("service=engine") == [bo["slug"]] and offers("service=bodywork&field=vehicle") == [ve["slug"]], offers("service=engine"))
check("...in the field looked at", offers("service=calibration&field=vehicle") == [] and offers("service=calibration&field=electronics") == [bo["slug"]] and offers("service=other&field=vehicle") == [bo["slug"]])
html = web.get(f"{find}&service=bodywork")[2]
check("web: the trades to choose from", f"Garage {word}" in html and f"Bench {word}" not in html and "Upholstery" in html and "Calibration" in html)
web.post("/field", field="electronics", back="/")
html = web.get("/workshops/discover")[2]
check("web: ...not when looking at electronics", "Upholstery</a>" not in html.replace("\n", "") and "Calibration" in html and "service=bodywork" not in html)

mine = Browser()
mine.login(a)
html = mine.get(f"/w/{bo['slug']}/services?add")[2]
check("web: a service asks what it is for", "What is it for?" in html and 'name="field"' in html and 'value="machining"' in html)
html = mine.get(f"/w/{el['slug']}/services?add")[2]
check("web: ...not in a workshop that does one", "What is it for?" not in html and 'value="machining"' not in html and 'value="calibration"' in html)
mine.post(f"/w/{bo['slug']}/services?/create", field="vehicle", category="upholstery", name="Seats and carpets")
check("web: added", any(s["name"] == "Seats and carpets" and s["field"] == "vehicle" for s in call("GET", API + S(bo))[1]["services"]))
html = mine.get(f"/w/{bo['slug']}/repairs/new?service={made['vehicle']['id']}")[2]
check("web: a repair added under it is a vehicle", "For vehicle</option>" in html and "For electronics</option>" not in html)

print("all field filter checks passed")
