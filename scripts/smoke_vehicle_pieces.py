#!/usr/bin/env python3
"""
End-to-end check of a vehicle's parts that have a page of their own (its radio
on the electronics bench, its engine as a project): each page shows the other
to who may see it, and the two fields of work stay apart otherwise.

  python3 scripts/smoke_vehicle_pieces.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import io
import json
import os
import sys
import urllib.request
import zipfile
from concurrent.futures import ThreadPoolExecutor

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

with ThreadPoolExecutor(4) as pool:
    a, mate, viewer, other = pool.map(Member, ("piece", "piecemate", "pieceview", "pieceother"))

st, w = a.api("POST", "/v1/workshops", {"name": "Pieces", "description": "", "visibility": "public", "fields": ["electronics", "vehicle"]})
assert st == 201, (st, w)
W = f"/v1/workshops/{w['slug']}"
for who, role in ((mate, "member"), (viewer, "viewer")):
    st, inv = a.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")


def add(who=a, at=W, **kw):
    st, r = who.api("POST", f"{at}/assets", kw)
    assert st == 201, (st, r)
    return r


def refused(what, got, status, words=""):
    st, r = got
    check(f"refused: {what}", st == status and words in (r or {}).get("message", ""), (st, r))


car = add(kind="device", field="vehicle", vehicle_type="car", name="Blue coupe", brand="Meridian", model="Scout")
bike = add(kind="device", field="vehicle", vehicle_type="motorcycle", name="Red twin")
radio = add(kind="device", field="electronics", name="Dash radio", brand="Becker", model="Mexico")
engine = add(kind="project", field="vehicle", vehicle_type="other", name="Engine rebuild", vehicle_id=car["id"])
tool = add(kind="tool", field="both", name="Multimeter", units=1, condition="working")
bolt = add(kind="part", field="vehicle", name="M8 bolt", quantity=4)
P = lambda x: f"/v1/assets/{x['id']}"
get = lambda x, who=a: who.api("GET", P(x))[1]
public = lambda x: call("GET", API + P(x))[1]
names = lambda x: [p["name"] for p in x.get("pieces") or []]
link = lambda x, v, who=a: who.api("PUT", P(x) + "/part-of", {"vehicle_id": v})

# ---- linking ------------------------------------------------------------------------------------
check("an item can be added as a part of a vehicle", get(engine).get("part_of", {}).get("name") == "Blue coupe" and names(get(car)) == ["Engine rebuild"], get(engine))
st, r = link(radio, car["id"], mate)
check("a member links an electronics item to a vehicle", st == 204, (st, r))
v, x = get(car), get(radio)
check("the vehicle's page lists both, with their field and status", [(p["name"], p["field"], p["status"]) for p in v["pieces"]] == [("Engine rebuild", "vehicle", "idea"), ("Dash radio", "electronics", "received")], v["pieces"])
check("the radio's page names the vehicle", x["part_of"]["id"] == car["id"] and x["part_of"]["workshop"]["slug"] == w["slug"] and x["part_of"]["vehicle_type"] == "car", x.get("part_of"))
check("each keeps its own field", x["field"] == "electronics" and v["field"] == "vehicle" and "pieces" not in x, (x["field"], v["field"]))
check("the same for a viewer and for anyone", names(get(car, viewer)) == names(public(car)) == ["Engine rebuild", "Dash radio"] and public(radio)["part_of"]["id"] == car["id"], public(car).get("pieces"))
st, lst = a.api("GET", f"{W}/assets?kind=device&field=electronics")
check("a list says of which vehicle it is", lst["assets"][0]["part_of"]["name"] == "Blue coupe", lst["assets"][0])
st, lst = a.api("GET", f"{W}/assets?field=electronics")
check("...and the lists of each field stay its own", {i["field"] for i in lst["assets"]} <= {"electronics", "both"}, lst["assets"])

# ---- what does not go ----------------------------------------------------------------------------
refused("a viewer links", link(radio, bike["id"], viewer), 403)
refused("someone else links", link(radio, bike["id"], other), 403)
refused("to itself", link(car, car["id"]), 400, "itself")
refused("to an electronics item", link(car, radio["id"]), 400, "Choose a vehicle")
refused("to a part for vehicles", link(radio, bolt["id"]), 400, "Choose a vehicle")
refused("to nothing there is", link(radio, 999999999), 400, "Choose a vehicle")
refused("a tool", link(tool, car["id"]), 400, "repair or project")
refused("a stock part", link(bolt, car["id"]), 400)
refused("a vehicle that has parts itself", link(car, bike["id"]), 400, "cannot be a part")
refused("to a part of another vehicle", link(radio, engine["id"]), 400, "itself a part")
st, r = a.api("POST", f"{W}/assets", {"kind": "device", "field": "electronics", "name": "Clock", "vehicle_id": radio["id"]})
refused("adding with something that is no vehicle", (st, r), 400, "Choose a vehicle")
check("...and the field is named", r.get("field") == "vehicle_id", r)
st, lst = a.api("GET", f"{W}/assets?q=Clock")
check("...and nothing was added", not lst["assets"], lst["assets"])
st, w2 = other.api("POST", "/v1/workshops", {"name": "Elsewhere", "description": "", "visibility": "public", "fields": ["vehicle"]})
theirs = add(other, f"/v1/workshops/{w2['slug']}", kind="device", field="vehicle", vehicle_type="car", name="Their car")
refused("to a vehicle of another workshop", link(radio, theirs["id"]), 400, "this workshop")
refused("the vehicle marked electronics", a.api("PATCH", P(car), {"field": "electronics"}), 400, "parts of it")
check("...it stays a vehicle with its parts", names(get(car)) == ["Engine rebuild", "Dash radio"])

# ---- changing it -----------------------------------------------------------------------------------
st, r = a.api("PATCH", P(radio), {"name": "Dash radio, FM"})
check("saving an item without naming a vehicle leaves it", st == 200 and get(radio)["part_of"]["id"] == car["id"], (st, r))
st, r = a.api("PATCH", P(radio), {"vehicle_id": bike["id"]})
check("its form moves it to another vehicle", st == 200 and get(radio)["part_of"]["id"] == bike["id"] and names(get(car)) == ["Engine rebuild"] and names(get(bike)) == ["Dash radio, FM"], (st, r))
refused("its form with a vehicle that cannot be", a.api("PATCH", P(radio), {"vehicle_id": engine["id"], "name": "Not kept"}), 400, "itself a part")
check("...and nothing else of the form was kept", get(radio)["name"] == "Dash radio, FM")
refused("a viewer takes it out", viewer.api("DELETE", f"{P(bike)}/pieces/{radio['id']}"), 403)
refused("out of a vehicle it is not in", a.api("DELETE", f"{P(car)}/pieces/{radio['id']}"), 404)
st, r = mate.api("DELETE", f"{P(bike)}/pieces/{radio['id']}")
check("taken out from the vehicle's page", st == 204 and "part_of" not in get(radio) and names(get(bike)) == [], (st, r))
st, r = a.api("PATCH", P(radio), {"vehicle_id": car["id"]})
st, r = a.api("PATCH", P(radio), {"vehicle_id": 0})
check("...and from its own form", st == 200 and "part_of" not in get(radio), (st, r))
link(radio, car["id"])

# ---- who sees it -----------------------------------------------------------------------------------
a.api("PATCH", P(radio), {"people_only": True})
check("a part only for the workshop's people is not on the vehicle's page for others", names(public(car)) == names(get(car, other)) == ["Engine rebuild"] and len(names(get(car, viewer))) == 2, names(public(car)))
a.api("PATCH", P(radio), {"people_only": False})
a.api("PATCH", P(car), {"people_only": True})
check("a vehicle only for them is not named on the radio's page", "part_of" not in public(radio) and "part_of" not in get(radio, other) and get(radio, viewer)["part_of"]["name"] == "Blue coupe", public(radio).get("part_of"))
st, lst = call("GET", f"{API}{W}/assets?kind=device&field=electronics")
check("...nor in a list", all("part_of" not in i for i in lst["assets"]) and "Blue coupe" not in json.dumps(lst), lst["assets"])


def exported(x, private):
    req = urllib.request.Request(f"{API}{P(x)}/export?as=zip&private={private}", headers={"Authorization": "Bearer " + a.access})
    with urllib.request.urlopen(req) as r:
        z = zipfile.ZipFile(io.BytesIO(r.read()))
    return "\n".join(z.read(n).decode("utf-8", "replace") for n in z.namelist() if n.endswith((".json", ".csv", ".txt")))


with ThreadPoolExecutor(2) as pool:
    shared, own = pool.map(lambda p: exported(radio, p), (0, 1))
check("an export to share does not name it, one's own does", "Blue coupe" not in shared and "Blue coupe" in own)
a.api("PATCH", P(car), {"people_only": False})
check("the vehicle's export lists its parts", "Dash radio, FM" in exported(car, 0))

# ---- handed over -------------------------------------------------------------------------------------
handle = other.api("GET", "/v1/me")[1]["handle"]
st, h = a.api("POST", f"{P(car)}/handover", {"to": "@" + handle})
st, r = other.api("POST", f"/v1/handovers/{h['id']}/accept", {"workshop": w2["slug"]})
check("the vehicle goes to its new owner", st in (200, 204), (st, r))
check("its radio stays where it is, and each still shows the other", get(radio)["part_of"]["workshop"]["slug"] == w2["slug"] and "Dash radio, FM" in names(get(car, other)), get(radio).get("part_of"))
refused("its old people change the vehicle's parts", a.api("DELETE", f"{P(car)}/pieces/{radio['id']}"), 403)
other.api("PATCH", f"/v1/workshops/{w2['slug']}", {"visibility": "private"})
check("with its new workshop private, the radio's page names no vehicle", "part_of" not in get(radio) and "part_of" not in public(radio), get(radio).get("part_of"))
check("...its new owner still sees the public radio", "Dash radio, FM" in names(get(car, other)), names(get(car, other)))
st, r = a.api("PATCH", P(radio), {"vehicle_id": car["id"], "notes": "Saved again"})
check("saving the radio's form as it was still works", st == 200, (st, r))
st, r = other.api("DELETE", f"{P(car)}/pieces/{radio['id']}")
check("the new owner may take it off the list", st == 204 and "Dash radio, FM" not in names(get(car, other)), (st, r))

# ---- deleted ---------------------------------------------------------------------------------------------
link(radio, bike["id"])
st, r = a.api("DELETE", P(bike))
check("deleting a vehicle leaves its parts' pages", st == 204 and get(radio)["name"] == "Dash radio, FM" and "part_of" not in get(radio), (st, r))

# ---- the pages ----------------------------------------------------------------------------------------------
van = add(kind="device", field="vehicle", vehicle_type="car", name="Green van")
link(radio, van["id"])
b = Browser()
b.login(a)
S = f"/w/{w['slug']}/repairs"
get_page = lambda p: b.get(p)
pages = {k: get_page(p) for k, p in {"radio": f"{S}/{radio['id']}", "van": f"{S}/{van['id']}", "parts": f"{S}/{van['id']}?tab=parts", "edit": f"{S}/{radio['id']}/edit", "new": f"/w/{w['slug']}/repairs/new?part_of={van['id']}"}.items()}
text = lambda k: pages[k][2]
check("the radio's page links to the van", f"{S}/{van['id']}" in text("radio") and "Green van" in text("radio"))
check("the van's page links to the radio", f"{S}/{radio['id']}" in text("van"))
check("...its Parts tab can add and link more", "Link an item" in text("parts") and f"part_of={van['id']}" in text("parts"))
check("the edit form has the van chosen", 'name="vehicle_id"' in text("edit") and "Green van" in text("edit"))
check("adding from the van starts with it", 'name="vehicle_id"' in text("new") and "Green van" in text("new"))
check("a visitor's page has both links and no buttons", (lambda p: f"{S}/{radio['id']}" in p and "Link an item" not in p)(Browser().get(f"{S}/{van['id']}")[2]))
st, loc, _ = b.post(f"{S}/{van['id']}?/linkPiece", piece_id=engine["id"])
check("linked from the van's page with its form", get(engine).get("part_of", {}).get("id") == van["id"], (st, loc))
st, loc, _ = b.post(f"{S}/{van['id']}?/removePiece", piece_id=engine["id"])
check("...and unlinked", "part_of" not in get(engine), (st, loc))
st, loc, _ = b.post(f"/w/{w['slug']}/repairs/new?part_of={van['id']}&/save", kind="device", field="electronics", name="Van clock", vehicle_id=van["id"], vehicle_was="")
check("a repair added from it is a part of it", "Van clock" in names(get(van)), (st, loc))
print("all checks on a vehicle's parts with their own page done")
