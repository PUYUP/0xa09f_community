#!/usr/bin/env python3
"""
End-to-end check of a vehicle in pieces: bags of removed parts, parts sent out
for work, and how original each part is. And that visitors see only the last.

  python3 scripts/smoke_vehicle_bags.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import datetime
import io
import json
import os
import secrets
import sys
import time
import urllib.request
import zipfile
from concurrent.futures import ThreadPoolExecutor

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, fetch, gone, png, put  # noqa: E402

with ThreadPoolExecutor(4) as pool:
    a, mate, viewer, other = pool.map(Member, ("bag", "bagmate", "bagview", "bagother"))
W1 = "zq" + secrets.token_hex(4)  # words nobody else has: where it is kept, who has it
W2 = "zk" + secrets.token_hex(4)
TODAY = datetime.datetime.now(datetime.timezone.utc).date()
day = lambda n: (TODAY + datetime.timedelta(days=n)).isoformat()

st, w = a.api("POST", "/v1/workshops", {"name": "In pieces", "description": "", "visibility": "public", "fields": ["electronics", "vehicle"]})
assert st == 201, (st, w)
W = f"/v1/workshops/{w['slug']}"
for who, role in ((mate, "member"), (viewer, "viewer")):
    st, inv = a.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")


def add(**kw):
    st, r = a.api("POST", f"{W}/assets", kw)
    assert st == 201, (st, r)
    return r


car = add(kind="device", field="vehicle", vehicle_type="car", name="Blue coupe", brand="Meridian", model="Scout")
radio = add(kind="device", field="electronics", name="Radio")
P = f"/v1/assets/{car['id']}"
item = lambda who=a: who.api("GET", P)[1]
bags = lambda who=a: who.api("GET", P + "/bags")[1]
bag = lambda i, who=a: who.api("GET", f"{P}/bags/{i}")[1]


def refused(label, answer, field="", words="", status=400):
    st, r = answer
    check(f"refused: {label}", st == status and (not field or r.get("field") == field) and words in r.get("message", ""), (st, r))


def upload(who=a):
    data = png(400, 300)
    st, up = who.api("POST", P + "/bags/photos/upload", {"content_type": "image/png", "size": len(data)})
    assert st == 200 and put(up["url"], data, up["headers"]) == 200, (st, up)
    return up["key"]


# ---- bags
check("none yet", item()["bags"] == {"total": 0, "off": 0, "sent": 0, "sent_open": 0, "sent_overdue": 0} and bags()["next_number"] == 1 and item()["originality"] == [], item().get("bags"))
st, job = a.api("POST", P + "/jobs", {"name": "Strip-down"})
st, hinge = mate.api("POST", P + "/bags", {"name": "  Door   hinge ", "origin": "Front door, upper", "side": "left", "fastener_count": 4, "fasteners": "M8 × 25, 10.9, 22 N·m",
                                            "stored_at": f"Shelf {W1}", "verdict": "refurbish", "job_id": job["id"], "removed_on": day(-10), "photo_keys": [upload(mate), upload(mate)]})
check("a bag, numbered by itself", st == 201 and hinge["number"] == 1, (st, hinge))
b = bag(hinge["id"])
check("...as it was written", (b["name"], b["origin"], b["side"], b["fastener_count"], b["verdict"], b["state"], b["removed_on"], b["job"]["name"]) ==
      ("Door hinge", "Front door, upper", "left", 4, "refurbish", "off", day(-10), "Strip-down"), b)
check("...with its photos", len(b["photos"]) == 2 and fetch(b["photos"][0]["url"])[0] == 200, b["photos"])
st, bumper = a.api("POST", P + "/bags", {"number": 40, "name": "Front bumper", "stored_at": "Rack 2", "mark": "nb", "mark_year": 2019})
st2, last = a.api("POST", P + "/bags", {"name": "Headlight ring"})
check("its own number, and the next goes on from there", st == 201 and bumper["number"] == 40 and last["number"] == 41, (bumper, last))
refused("a number that is taken", a.api("POST", P + "/bags", {"number": 40, "name": "Grille"}), "number", "bag 40")
refused("a bag of nothing", a.api("POST", P + "/bags", {"name": " "}), "name")
refused("a radio has no bags", a.api("POST", f"/v1/assets/{radio['id']}/bags", {"name": "Knob"}), words="Only a vehicle")
with ThreadPoolExecutor(5) as pool:
    rows = list(pool.map(lambda n: a.api("POST", P + "/bags", {"name": f"Bolt {n}"}), range(5)))
check("added at once, each has its own number", sorted(r["number"] for _, r in rows) == [42, 43, 44, 45, 46], rows)
st, r = a.api("PUT", f"{P}/bags/{last['id']}", {"number": 2, "name": "Headlight ring", "side": "right", "kept": True, "verdict": "replace", "note": "Dented"})
b = bag(last["id"])
check("changed", st == 204 and (b["number"], b["side"], b["kept"], b["verdict"], b["note"]) == (2, "right", True, "replace", "Dented"), (st, r, b))
st, r = a.api("POST", P + "/bags/move", {"ids": [x["id"] for _, x in rows], "stored_at": "Box of bolts"})
check("several to another box", st == 200 and r["moved"] == 5 and sum(x.get("stored_at") == "Box of bolts" for x in bags()["bags"]) == 5, (st, r))

# ---- who sees them
check("a viewer of the workshop reads them", viewer.api("GET", P + "/bags")[0] == 200 and bag(hinge["id"], viewer)["name"] == "Door hinge")
refused("...but does not change them", viewer.api("POST", P + "/bags", {"name": "x"}), status=403)
refused("...nor say it is back on", viewer.api("POST", P + "/bags/state", {"ids": [hinge["id"]], "state": "refitted"}), status=403)
refused("others do not read them", other.api("GET", P + "/bags"), status=403)
refused("...nor one", other.api("GET", f"{P}/bags/{hinge['id']}"), status=403)
check("a visitor signs in first", call("GET", API + P + "/bags")[0] == 401)

# ---- sent out
st, chrome = a.api("POST", P + "/sent-out", {"shop": f"Chrome {W2}", "contact": "555 0100", "work": "Strip and chrome", "sent_on": day(-30), "promised_on": day(5), "job_id": job["id"],
                                            "parts": [{"bag_id": bumper["id"]}, {"bag_id": hinge["id"], "name": "Hinge, upper"}, {"name": "Hub cap", "quantity": 4}], "amount": 45000, "currency": "USD"})
o = bags()["sent_out"][0]
check("sent out, with every part", st == 201 and [(p["name"], p["quantity"], p["state"], p.get("bag")) for p in o["parts"]] ==
      [("Front bumper", 1, "out", 40), ("Hinge, upper", 1, "out", 1), ("Hub cap", 4, "out", None)], (st, chrome, o))
check("...not late yet", o["open"] and not o.get("overdue") and item()["bags"]["sent_open"] == 1 and item()["bags"]["sent_overdue"] == 0, o)
check("...what it cost is among the costs", o["cost"] == {"amount": 45000, "currency": "USD"} and
      [(l["kind"], l["vendor"], l["cost"]["amount"], l["job_id"]) for l in item()["costs"]["lines"]] == [("outside_work", f"Chrome {W2}", 45000, job["id"])], item()["costs"]["lines"])
check("the bag says where it is", bag(bumper["id"])["out"]["shop"] == f"Chrome {W2}", bag(bumper["id"]))
refused("a bag that is out cannot go elsewhere too", a.api("POST", P + "/sent-out", {"shop": "x", "work": "x", "parts": [{"bag_id": bumper["id"]}]}), "parts", "already")
check("...and nothing of that is kept", len(bags()["sent_out"]) == 1)
refused("...nor be back on the car", a.api("POST", P + "/bags/state", {"ids": [last["id"], bumper["id"]], "state": "refitted"}), "ids", "still out")
check("...and the other one of that list is not either", bag(last["id"])["state"] == "off")
refused("no parts", a.api("POST", P + "/sent-out", {"shop": "x", "work": "x", "parts": []}), "parts")
refused("promised before it went", a.api("POST", P + "/sent-out", {"shop": "x", "work": "x", "parts": [{"name": "x"}], "sent_on": day(-2), "promised_on": day(-3)}), "promised_on")

# The day it was promised for passes: the list says so, and its people are told, once.
ids = [p["id"] for p in o["parts"]]
change = {"shop": f"Chrome {W2}", "work": "Strip and chrome", "sent_on": day(-30), "promised_on": day(-2), "job_id": job["id"], "amount": 46000, "currency": "USD",
          "parts": [{"id": ids[0], "name": "Front bumper"}, {"id": ids[1], "name": "Hinge, upper"}, {"id": ids[2], "name": "Hub cap", "quantity": 4}]}
told = lambda who: [n for n in who.api("GET", "/v1/notifications")[1]["notifications"] if n["kind"] == "vehicle.sent_out_overdue"]
st, late = a.api("POST", P + "/sent-out", {"shop": "Late already", "work": "x", "sent_on": day(-9), "promised_on": day(-4), "parts": [{"name": "Dash"}]})
check("changed, and its cost with it", a.api("PUT", f"{P}/sent-out/{chrome['id']}", change)[0] == 204 and item()["costs"]["lines"][0]["cost"]["amount"] == 46000)
check("late: the vehicle says so", item()["bags"]["sent_overdue"] == 2 and all(x["overdue"] for x in bags()["sent_out"]), item()["bags"])
lst = a.api("GET", f"{W}/assets?kind=device")[1]
mine = next(x for x in lst["assets"] if x["id"] == car["id"])
check("...in the list of repairs too", lst["sent_out_overdue"] == 1 and (mine["sent_open"], mine["sent_overdue"]) == (2, 2), (lst["sent_out_overdue"], mine))
check("...which can show only those", [x["id"] for x in a.api("GET", f"{W}/assets?kind=device&sent_out=true")[1]["assets"]] == [car["id"]])
time.sleep(4)
check("who wrote it down knew already: nobody is told of a date in the past", told(a) == [], told(a))
change["promised_on"] = day(3)
a.api("PUT", f"{P}/sent-out/{chrome['id']}", change)
check("promised for later: not late", item()["bags"]["sent_overdue"] == 1)

# ---- back
refused("gone without a word", a.api("POST", f"{P}/sent-out/{chrome['id']}/back", {"parts": [{"id": ids[2], "state": "gone"}]}), "why")
refused("back before it went", a.api("POST", f"{P}/sent-out/{chrome['id']}/back", {"on": day(-40), "parts": [{"id": ids[0], "state": "back"}]}), "on")
st, r = mate.api("POST", f"{P}/sent-out/{chrome['id']}/back", {"on": day(-1), "parts": [{"id": ids[0], "state": "back"}]})
o = next(x for x in bags()["sent_out"] if x["id"] == chrome["id"])
check("one is back, the others are still out", st == 204 and o["open"] and [p["state"] for p in o["parts"]] == ["back", "out", "out"] and "out" not in bag(bumper["id"]), (st, o))
a.api("POST", f"{P}/sent-out/{chrome['id']}/back", {"parts": [{"id": ids[1], "state": "back"}, {"id": ids[2], "state": "gone", "why": "Lost in the bath"}]})
o = next(x for x in bags()["sent_out"] if x["id"] == chrome["id"])
check("all accounted for: closed", not o["open"] and o["parts"][2]["state_why"] == "Lost in the bath", o)
check("...and it comes after what is still out", [x["open"] for x in bags()["sent_out"]] == [True, False])
st, again = a.api("POST", P + "/sent-out", {"shop": "Painter", "work": "Paint", "parts": [{"bag_id": bumper["id"]}]})
check("a bag that is back can go again", st == 201, (st, again))
a.api("DELETE", f"{P}/sent-out/{again['id']}")
change["amount"] = None
change["parts"] = [{"id": i, "name": n} for i, n in zip(ids, ("Front bumper", "Hinge", "Hub cap"))]
check("without an amount the cost goes", a.api("PUT", f"{P}/sent-out/{chrome['id']}", change)[0] == 204 and item()["costs"]["lines"] == [], item()["costs"]["lines"])

# ---- back on the car, or not
st, r = a.api("POST", P + "/bags/state", {"ids": [bumper["id"], hinge["id"]], "state": "refitted", "on": day(0)})
b = bag(bumper["id"])
check("back on, two at once", st == 204 and b["state"] == "refitted" and b["state_on"] == day(0) and a.handle in b["state_by"], (st, r, b))
check("the tab counts what is still off", (item()["bags"]["total"], item()["bags"]["off"]) == (8, 6), item()["bags"])
refused("what stays off says why", a.api("POST", P + "/bags/state", {"ids": [last["id"]], "state": "left_off"}), "why")
a.api("POST", P + "/bags/state", {"ids": [last["id"]], "state": "left_off", "why": "Replaced by a new ring"})
check("...then it is explained", bag(last["id"])["state_why"] == "Replaced by a new ring" and item()["bags"]["off"] == 5)
refused("a bag on the car cannot be sent out", a.api("POST", P + "/sent-out", {"shop": "x", "work": "x", "parts": [{"bag_id": bumper["id"]}]}), "parts", "back on the vehicle")
a.api("POST", P + "/bags/state", {"ids": [last["id"]], "state": "off"})
check("taken back: off again", bag(last["id"])["state"] == "off" and "state_why" not in bag(last["id"]))

# ---- how original
orig = lambda who=None: (who.api("GET", P) if who else call("GET", API + P))[1]["originality"]
o = orig()
check("said with its bag: in the list everyone reads", [(x["component"], x["mark"], x["year"]) for x in o] == [("Front bumper", "nb", 2019)], o)
check("...without the bag for visitors, with it for its people", "bag" not in o[0] and "bag_id" not in o[0] and orig(viewer)[0]["bag"] == 40, (o, orig(viewer)))
st, door = a.api("POST", P + "/originality", {"component": "Left door", "mark": "restored", "year": 2024, "note": "New skin below the trim line"})
check("added by hand", st == 201 and [x["component"] for x in orig()] == ["Front bumper", "Left door"], (st, door))
refused("a mark there is none of", a.api("POST", P + "/originality", {"component": "Roof", "mark": "shiny"}), "mark")
refused("a year to come", a.api("POST", P + "/originality", {"component": "Roof", "mark": "nb", "year": 2090}), "year")
refused("not for a radio", a.api("POST", f"/v1/assets/{radio['id']}/originality", {"component": "Dial", "mark": "nb"}), words="Only a vehicle")
refused("not by a viewer", viewer.api("POST", P + "/originality", {"component": "Roof", "mark": "nb"}), status=403)
a.api("PUT", f"{P}/originality/{door['id']}", {"component": "Left door", "mark": "cs", "year": 0})
check("changed", next(x for x in orig() if x["id"] == door["id"])["mark"] == "cs")
a.api("PUT", f"{P}/bags/{bumper['id']}", {"name": "Front bumper bar", "mark": "fr"})
check("a bag that is renamed takes its name along", [(x["component"], x["mark"], x.get("year")) for x in orig()][0] == ("Front bumper bar", "fr", None), orig())
a.api("DELETE", f"{P}/originality/{door['id']}")
check("removed", len(orig()) == 1)

# ---- none of it where visitors look
secret = (W1, W2, "Box of bolts", "Strip and chrome", "fastener", "stored_at", "sent_out")
b = Browser()
seen = {"the item": json.dumps(call("GET", API + P)[1]), "its page": b.get(f"/w/{w['slug']}/repairs/{car['id']}")[2], "the list": json.dumps({k: v for k, v in call("GET", API + f"{W}/assets")[1].items() if k != "sent_out_overdue"}),
        "its story": json.dumps(call("GET", API + P + "/story")[1]), "search": json.dumps(call("GET", API + f"/v1/search?q={W1}")[1]["results"] if "results" in call("GET", API + f"/v1/search?q={W1}")[1] else {})}
for where, text in seen.items():
    check(f"nothing of it in {where}, for a visitor", not [s for s in secret if s in text], [s for s in secret if s in text])
check("the workshop finds the vehicle by where a part is kept", [x["id"] for x in a.api("GET", f"{W}/assets?q={W1}")[1]["assets"]] == [car["id"]])
check("...a visitor does not", call("GET", API + f"{W}/assets?q={W1}")[1]["assets"] == [])

# ---- the pages
R = f"/w/{w['slug']}/repairs/{car['id']}"
ed, vw, ot = Browser(), Browser(), Browser()
for br, who in ((ed, a), (vw, viewer), (ot, other)):
    br.login(who)
shows = lambda br, path, *words: (lambda r: (r[0] == 200 and all(x in r[2] for x in words), (r[0], r[1], [x for x in words if x not in r[2]])))(br.get(path))
check("the Bags tab: what is off, and where", *shows(ed, R + "?tab=bags", "Headlight ring", "Box of bolts", "2 of 8 back on or explained", "6 still off", "Late already", "4 days late"))
check("...a viewer reads it", *shows(vw, R + "?tab=bags", "Headlight ring", "Late already"))
html = vw.get(R + "?tab=bags")[2]
check("...and is not offered to change it", not [x for x in ("Add a bag", "What is back?", "Send parts out") if x in html])
check("a visitor has no such tab", "tab=bags" not in b.get(R)[2] and "tab=originality" in b.get(R)[2])
check("the code on a label opens its bag", *shows(ed, R + "/bags/40", "Front bumper bar", "Refitted", "How original"))
check("...for a viewer, without the buttons", *shows(vw, R + "/bags/2", "Headlight ring"))
st, loc, _ = b.get(R + "/bags/2")
check("...signed out, one signs in first and comes back", st == 303 and loc.startswith("/login?next=") and loc.endswith("bags%2F2"), (st, loc))
st, _, html = ot.get(R + "/bags/2")
check("...and for others not at all", st == 403 and "Headlight ring" not in html, st)
st, loc, _ = ed.get(R + "/bags/77")
check("a label with nothing in the bag yet: fill it in", st == 303 and loc.endswith("/bags/new?number=77"), (st, loc))
check("...a viewer is told", vw.get(R + "/bags/77")[0] == 404)
st, loc, _ = ed.post(R + "/bags/new", number="77", name="Fuel line clips", fastener_count="6", stored_at="Tin 3", verdict="reuse", then="next", removed_on=day(0))
check("saved, and on to the next", st == 303 and loc.endswith("/bags/new?kept=Tin+3"), (st, loc))
check("...which starts from it", *shows(ed, loc.split("5173")[-1] if "://" in loc else loc, 'value="78"', 'value="Tin 3"'))
st, _, html = ed.post(R + "/bags/new", number="77", name="Other clips", removed_on=day(0))
check("a number that is taken is said on the page", st == 400 and "There is a bag 77 on this vehicle already." in html, st)
b77 = next(x for x in bags()["bags"] if x["number"] == 77)
st, loc, _ = ed.post(R + "/bags/77/edit?/save", bag_id=b77["id"], number="78", name="Fuel line clips", fastener_count="5", stored_at="Tin 3", removed_on=day(0))
check("changed on its page, number and all", st == 303 and loc.endswith("/bags/78") and bag(b77["id"])["fastener_count"] == 5, (st, loc))
st, _, html = ed.post(R + "?tab=bags&/setBags", bag_id=f"{b77['id']},{last['id']}", state="left_off", why="")
check("staying off without a reason is refused on the page", st == 400 and "Say why it stays off" in html, st)
ed.post(R + "?tab=bags&/setBags", bag_id=f"{b77['id']},{last['id']}", state="left_off", why="New ones")
ed.post(R + "?tab=bags&/moveBags", bag_id=[b77["id"], last["id"]], stored_at="Attic")
check("two at once: explained, and moved", [(bag(x)["state"], bag(x)["stored_at"]) for x in (b77["id"], last["id"])] == [("left_off", "Attic")] * 2, bag(b77["id"]))
st, loc, _ = ed.post(R + "/sent-out/new", shop="Plater", work="Zinc", sent_on=day(0), promised_on=day(9), bag_id=[b77["id"]], line_id="0", line_bag="0", line_name="Carburetor body", line_quantity="2", amount="12.50", currency="USD")
o = next((x for x in bags()["sent_out"] if x["shop"] == "Plater"), {})
check("sent out from the page", st == 303 and [(p["name"], p["quantity"]) for p in o["parts"]] == [("Fuel line clips", 1), ("Carburetor body", 2)] and o["cost"]["amount"] == 1250, (st, loc, o))
check("...and shown with what is promised", *shows(ed, R + "?tab=bags", "Plater", "in 9 days", "2 of 2 still there"))
p1, p2 = o["parts"]
st, loc, _ = ed.post(f"{R}/sent-out/{o['id']}", shop="Plater", work="Zinc, yellow", sent_on=day(0), line_id=[p1["id"], p2["id"]], line_bag=[b77["id"], "0"], line_name=["Fuel line clips", "Carburetor body"], line_quantity=["1", "3"])
o = next(x for x in bags()["sent_out"] if x["id"] == o["id"])
check("...changed there", st == 303 and o["work"] == "Zinc, yellow" and [(p["id"], p["quantity"]) for p in o["parts"]] == [(p1["id"], 1), (p2["id"], 3)] and "cost" not in o, (st, o))
st, _, _ = ed.post(R + "?tab=bags&/sentBack", sent_id=o["id"], on=day(0), **{f"part_{p1['id']}": "back", f"was_{p1['id']}": "out", f"part_{p2['id']}": "out", f"was_{p2['id']}": "out"})
o = next(x for x in bags()["sent_out"] if x["id"] == o["id"])
check("...and one part ticked off", st == 200 and [p["state"] for p in o["parts"]] == ["back", "out"], (st, o))
ed.post(R + "?tab=bags&/deleteSentOut", sent_id=o["id"])
check("...and removed", len(bags()["sent_out"]) == 2)
html = ed.get(R + "/bags/labels")[2]
check("labels for every bag that is off", html.count('class="bag-label ') + html.count('class="bag-label"') == 5 and "Bolt 3" in html, html.count("bag-label"))
html = ed.get(R + "/bags/labels?from=90&count=4")[2]
check("...and numbered ones to stick on first", html.count("bag-label-line") >= 8 and ">93<" in html and ">94<" not in html)
check("...not for a viewer", vw.get(R + "/bags/labels")[0] == 303)
check("the list of repairs says what is late", *shows(ed, f"/w/{w['slug']}/repairs", "Parts overdue", "Parts of one vehicle are not back"))
check("...and shows only those", *shows(ed, f"/w/{w['slug']}/repairs?sent=1", "Blue coupe", "Parts sent out"))
html = b.get(f"/w/{w['slug']}/repairs")[2]
check("...to its people", not [x for x in ("Parts overdue", "not back") if x in html])
st, _, html = ed.post(R + "?tab=originality&/addOriginal", component="Dashboard", mark="original", year="1974", note="Date stamp behind it")
check("how original: added on the page", st == 200 and "Date stamp behind it" in html, st)
check("...and read by a visitor, without the bag", *shows(b, R + "?tab=originality", "Dashboard", "1974", "Front bumper bar", "Charter of Turin"))
html = b.get(R + "?tab=originality")[2]
check("...nor the buttons", not [x for x in (">Bag 40", "deleteOriginal", "Add a part") if x in html])
check("handing it over says what goes along", *shows(ed, R + "/hand-over", "The list of its 9 bags", "still out at a specialist"))
ed.post(R + "/bags/78?/delete", bag_id=b77["id"])
check("a bag removed on its page", len(bags()["bags"]) == 8)
a.api("POST", P + "/bags/state", {"ids": [last["id"]], "state": "off"})
dash = next(x for x in orig() if x["component"] == "Dashboard")
ed.post(R + "?tab=originality&/deleteOriginal", original_id=dash["id"])
check("...and a part off the list", len(orig()) == 1)

# ---- the export
def export(private):
    req = urllib.request.Request(f"{API}{P}/export?as=zip{'&private=1' if private else ''}", headers={"Authorization": "Bearer " + a.access})
    with urllib.request.urlopen(req) as res:
        return zipfile.ZipFile(io.BytesIO(res.read()))


z = export(True)
names = [n.split("/", 1)[1] for n in z.namelist()]
read = lambda z, n: z.read(next(x for x in z.namelist() if x.endswith("/" + n))).decode("utf-8-sig")
check("the private export has all three", {"removed-parts.csv", "sent-out.csv", "originality.csv", "photos/bag-001-01.jpg", "photos/bag-001-02.jpg"} <= set(names), names)
check("...with what was written", W1 in read(z, "removed-parts.csv") and "Lost in the bath" in read(z, "sent-out.csv") and "FR" in read(z, "originality.csv"), read(z, "sent-out.csv"))
z = export(False)
names = [n.split("/", 1)[1] for n in z.namelist()]
check("the one for others only how original it is", "originality.csv" in names and not [n for n in names if "bag" in n or "removed" in n or "sent" in n] and W1 not in read(z, "data.json") and W2 not in read(z, "data.json"), names)

# ---- it stays a vehicle, and what hangs on it goes with it
st, r = a.api("PATCH", P, {"field": "electronics"})
check("with bags it cannot become electronics", st == 400 and "stays marked Vehicle" in r.get("message", ""), (st, r))
b1 = bag(hinge["id"])
st, r = a.api("DELETE", f"{P}/bags/{hinge['id']}/photos/{b1['photos'][0]['id']}")
check("a photo is removed, file and all", st == 204 and gone(b1["photos"][0]["url"]) and len(bag(hinge["id"])["photos"]) == 1, (st, r))
st, ph = a.api("POST", f"{P}/bags/{hinge['id']}/photos", {"key": upload()})
check("...and another added", st == 201 and len(bag(hinge["id"])["photos"]) == 2, (st, ph))
st, r = a.api("DELETE", f"{P}/bags/{bumper['id']}")
check("a bag is removed; how original the part is stays said", st == 204 and len(orig()) == 1 and "bag" not in orig(a)[0], (st, orig(a)))

st, g = other.api("POST", "/v1/workshops", {"name": "New garage", "description": "", "visibility": "public", "fields": ["vehicle"]})
st, offer = a.api("POST", f"{P}/handover", {"to": "@" + other.handle, "costs": False})
st, r = other.api("POST", f"/v1/handovers/{offer['id']}/accept", {"workshop": g["slug"]})
check("handed over: its bags and what is out go along", st == 200 and len(bags(other)["bags"]) == 7 and len(bags(other)["sent_out"]) == 2, (st, r))
check("...without what it cost", all("cost" not in x for x in bags(other)["sent_out"]))
refused("...and the ones before no longer read them", a.api("GET", P + "/bags"), status=403)
photo = bags(other)["bags"][0]["photos"][0]["url"]
check("the vehicle is removed, with the photos of its bags", other.api("DELETE", P)[0] == 204 and gone(photo))

print("\nAll checks of a vehicle in pieces passed.")
