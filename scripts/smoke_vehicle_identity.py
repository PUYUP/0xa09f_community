#!/usr/bin/env python3
"""
End-to-end check of a vehicle's plate, VIN and other numbers: the workshop's
people see them, find the vehicle by them and can take them along; nobody
else gets them anywhere.

  python3 scripts/smoke_vehicle_identity.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import io
import json
import os
import secrets
import sys
import urllib.request
import zipfile

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, WEB, Browser, Member, call, check  # noqa: E402

a, viewer, other = Member("vid"), Member("vidview"), Member("vidother")
tag = secrets.token_hex(4).upper()
PLATE, VIN, ENGINE = f"B {tag[:4]} {tag[4:]}", f"WBA{tag}00042", f"M20-{tag}"
NUMBERS = {"plate": f" {PLATE} ", "vin": VIN, "engine_no": ENGINE, "gearbox_no": "", "body_no": "", "other": f"Radio code {tag}"}


def leaks(what):
    """tag is in every one of the numbers and nowhere else"""
    return tag.lower() in (what if isinstance(what, str) else json.dumps(what)).lower()


def shop(name, by=a, fields=("vehicle",)):
    st, w = by.api("POST", "/v1/workshops", {"name": name, "description": "", "visibility": "public", "fields": list(fields)})
    assert st == 201, (st, w)
    return w


w = shop("Plates and numbers", fields=("electronics", "vehicle"))
W = f"/v1/workshops/{w['slug']}"

st, car = a.api("POST", f"{W}/assets", {"kind": "device", "field": "vehicle", "vehicle_type": "car", "name": "Blue saloon", "brand": "Meridian", "model": "Scout", "generation": "Mk2", "identity": NUMBERS})
check("a car with its numbers", st == 201 and car["identity"] == {**NUMBERS, "plate": PLATE}, (st, car))
P = f"/v1/assets/{car['id']}"
check("...it has no public serial number", car["serial"] == "")
st, r = a.api("POST", f"{W}/assets", {"kind": "device", "field": "vehicle", "vehicle_type": "car", "name": "X", "identity": {"vin": "9" * 81}})
check("a number has its length", st == 400 and r["field"] == "vin" and "VIN" in r["message"], (st, r))
st, bike = a.api("POST", f"{W}/assets", {"kind": "project", "field": "vehicle", "vehicle_type": "motorcycle", "name": "Blue bike", "serial": f"FRAME-{tag}"})
check("a serial number given for a vehicle is its frame number", st == 201 and bike["identity"]["vin"] == f"FRAME-{tag}" and bike["serial"] == "", (st, bike))
st, radio = a.api("POST", f"{W}/assets", {"kind": "device", "field": "electronics", "name": "Radio", "serial": "S1", "identity": {"plate": PLATE}})
check("electronics have no plate", st == 201 and "identity" not in radio and radio["serial"] == "S1", (st, radio))

# ---- changing them
st, r = a.api("PATCH", P, {"identity": {"gearbox_no": f"G-{tag}"}})
check("one number more keeps the others", st == 200 and (r["identity"]["gearbox_no"], r["identity"]["vin"]) == (f"G-{tag}", VIN), (st, r))
st, r = a.api("PATCH", P, {"name": "Blue saloon car"})
check("changing the name keeps them all", st == 200 and r["identity"]["plate"] == PLATE, (st, r))
st, r = a.api("PATCH", P, {"field": "electronics"})
check("with numbers it stays a vehicle", st == 400 and "number plate" in r["message"] and a.api("GET", P)[1]["identity"]["vin"] == VIN, (st, r))
st, r = a.api("PATCH", f"/v1/assets/{radio['id']}", {"field": "vehicle", "vehicle_type": "other", "serial": ""})
check("marked a vehicle after all, its serial number is private now", st == 200 and r["identity"]["vin"] == "S1" and r["serial"] == "", (st, r))
st, r = a.api("PATCH", f"/v1/assets/{radio['id']}", {"identity": {"vin": ""}})
check("numbers can be emptied", st == 200 and not any(r["identity"].values()), (st, r))

# ---- who sees them
st, inv = a.api("POST", f"{W}/invitations", {"email": viewer.email, "role": "viewer"})
assert st == 201, (st, inv)
mine = viewer.api("GET", "/v1/invitations")[1]["invitations"]
viewer.api("POST", f"/v1/invitations/{mine[0]['id']}/accept")
st, r = viewer.api("GET", P)
check("everyone in the workshop sees them, viewers too", st == 200 and r["identity"]["plate"] == PLATE, (st, r.get("identity")))
a.api("POST", f"{P}/log", {"body": "Sills welded. #sills", "odometer": {"value": 90000}})
a.api("POST", f"{P}/help", {"body": "Where does this bracket go?"})
find = f"{W}/assets?q="
for name, who in (("visitors", None), ("other members", other)):
    get = (lambda path: call("GET", API + path)) if who is None else (lambda path, who=who: who.api("GET", path))
    st, r = get(P)
    check(f"{name} see the car without them", st == 200 and "identity" not in r and not leaks(r), (st, r))
    for path in (f"{W}/assets", f"{W}/assets?kind=device", "/v1/feed", f"/v1/feed?workshop={w['slug']}", f"{P}/log", "/v1/help", f"{W}/logbook"):
        st, r = get(path)
        check(f"{name}: not in {path}", not leaks(r), (st, path))
    for q in (tag, VIN, PLATE.replace(" ", "%20"), ENGINE, f"FRAME-{tag}"):
        st, r = get(find + q)
        check(f"{name} do not find it by {q[:4]}... in the workshop", st == 200 and r["total"] == 0, (st, r))
        st, r = get(f"/v1/search?q={q}")
        check("...nor in the search", st == 200 and not r["items"], (st, r))
check("its people find it by its plate", "Blue saloon car" in [x["name"] for x in a.api("GET", find + PLATE.replace(" ", "%20"))[1]["assets"]])
check("...typed without spaces", a.api("GET", find + PLATE.replace(" ", ""))[1]["total"] == 1)
check("...and by its VIN", viewer.api("GET", find + VIN)[1]["total"] == 1)

b, guest = Browser(), Browser()
b.login(a)
G = f"/w/{w['slug']}/repairs/{car['id']}"
for path in (G, f"{G}?tab=details", f"{G}/story", f"/w/{w['slug']}", f"/w/{w['slug']}/repairs", f"/w/{w['slug']}/logbook", "/", f"/search?q={VIN}"):
    page = guest.get(path)[2]
    check(f"not on the page {path.split('?')[0].replace(w['slug'], '...')} for visitors", not leaks(page.replace(VIN, "") if "search" in path else page), path)
page = b.get(f"{G}?tab=details")[2]
check("its Details tab has them for its people", PLATE in page and VIN in page and "Plate and numbers" in page)
check("...the page's data for search engines does not", not any(leaks(x.split("</script>")[0]) for x in page.split("application/ld+json")[1:]))
page = b.get(f"{G}/edit")[2]
check("the form asks for them apart", f'value="{VIN}"' in page and 'name="serial"' not in page)
st, loc, page = b.post(f"{G}/edit?/save", name="Blue saloon car", brand="Meridian", model="Scout", vehicle_type="car", generation="Mk2", engine_code="", distance_unit="km", status="received",
                       plate=PLATE, vin=VIN, engine_no=ENGINE, gearbox_no="", body_no="", other_numbers=f"Radio code {tag}")
r = a.api("GET", P)[1]["identity"]
check("...and saves them", st == 303 and r["gearbox_no"] == "" and r["vin"] == VIN and r["other"] == f"Radio code {tag}", (st, r))

# ---- taken along


def export(who, private):
    req = urllib.request.Request(f"{API}{P}/export?as=zip&private={private}", headers={"Authorization": "Bearer " + who.access})
    with urllib.request.urlopen(req) as res:
        z = zipfile.ZipFile(io.BytesIO(res.read()))
    return "\n".join(z.read(n).decode("utf-8", "replace") for n in z.namelist() if n.endswith((".json", ".csv", ".txt", ".html", ".md")))


check("the export for its people has them", VIN in export(a, 1))
check("the one to pass on does not", not leaks(export(a, 0)))

# ---- invoices: the customer knows their own plate
st, r = a.api("GET", f"{P}/invoice-draft")
check("an invoice says which car by its plate", st == 200 and r["item"].endswith(f", plate {PLATE}"), (st, r.get("item")))
st, r = a.api("GET", f"{P}/estimate-draft")
check("an estimate too", st == 200 and PLATE in r["item"], (st, r.get("item")))

# ---- handed over
st, h = a.api("GET", f"{P}/handover")
check("handing over asks whether they go along", st == 200 and h["identity"] is True and a.api("GET", f"/v1/assets/{radio['id']}/handover")[1]["identity"] is False, (st, h))
page = b.get(f"{G}/hand-over")[2]
check("...on its page", page.count("Its plate and numbers") == 1 and "vehicle owner" not in page, page.count("Its plate and numbers"))
garage = shop("Their garage", by=other)
st, offer = a.api("POST", f"{P}/handover", {"to": "@" + other.handle, "identity": True})
check("offered with them", st == 201 and offer["identity"] is True, (st, offer))
st, r = other.api("GET", f"/v1/handovers/{offer['id']}")
check("whoever it is offered to knows they come, not what they are", st == 200 and r["identity"] is True and not leaks(r), (st, r))
st, r = other.api("POST", f"/v1/handovers/{offer['id']}/accept", {"workshop": garage["slug"]})
check("accepted", st == 200, (st, r))
check("the new workshop has them", other.api("GET", P)[1]["identity"]["vin"] == VIN)
st, r = a.api("GET", P)
check("the old one does not see them any more", st == 200 and "identity" not in r and not leaks(r), (st, r.get("identity")))
st, offer = a.api("POST", f"/v1/assets/{bike['id']}/handover", {"to": "@" + other.handle, "identity": False})
st, r = other.api("GET", f"/v1/handovers/{offer['id']}")
check("or offered without", st == 200 and r["identity"] is False, (st, r))
other.api("POST", f"/v1/handovers/{offer['id']}/accept", {"workshop": garage["slug"]})
r = other.api("GET", f"/v1/assets/{bike['id']}")[1]
check("...then they are gone", not any(r["identity"].values()), r.get("identity"))

print("\nAll vehicle identity checks passed.")
