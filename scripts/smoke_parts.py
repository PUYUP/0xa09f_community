"""Parts in full: quantities with decimals and units, what a part is, what was
taken out and fitted (and where), and that visitors see that and nothing more.
Run with the dev stack up: python scripts/smoke_parts.py"""
import json
import secrets

from testkit import API, Member, call, check

owner, stranger = Member("parts"), Member("partsview")
st, w = owner.api("POST", "/v1/workshops", {"name": "Parts bench", "visibility": "public", "currency": "USD"})
slug = w["slug"]
NUMBER = "UVR" + secrets.token_hex(3).upper()  # its own each run: search looks across workshops
W = f"/v1/workshops/{slug}"
check("a new workshop shows the parts it fits", w.get("show_parts") is True, w)
owner.api("PATCH", W, {"currency": "USD"})


def add(**kw):
    st, r = owner.api("POST", W + "/assets", {"field": "electronics", **kw})
    assert st == 201, (st, r)
    return r


def refused(name, path, body, method="POST", want=""):
    st, r = owner.api(method, path, body)
    check(f"refused: {name}", st == 400 and want in r.get("message", ""), (st, r))


# --- what a part is ------------------------------------------------------------------------
oil = add(kind="part", name="Transformer oil", quantity=3.5, unit="L", part_number="TX-40", spec="Mineral, 40 cSt", equivalents="TX-32, TX-46",
          location="Shelf B3", min_stock=1.5, origin="new", price={"cost": 4900, "shop": "Secret Supplies"})
p = owner.api("GET", f"/v1/assets/{oil['id']}")[1]
check("a part keeps its decimals, unit and details", (p["quantity"], p["unit"], p["part_number"], p["spec"], p["equivalents"], p["location"], p["min_stock"], p["origin"])
      == (3.5, "L", "TX-40", "Mineral, 40 cSt", "TX-32, TX-46", "Shelf B3", 1.5, "new"), p)
check("...and what it cost per litre", p["price"]["last_cost"] == 4900 and p["price"]["last_quantity"] == 3.5, p["price"])
wire = add(kind="part", name="Cloth wire", quantity=10, unit="m", price={"cost": 2000, "shop": "Secret Supplies"})
cap = add(kind="part", name="Capacitor 47 uF 450 V", quantity=8, part_number=NUMBER, origin="new")
refused("four decimals", W + "/assets", {"kind": "part", "field": "electronics", "name": "x", "quantity": 1.2345})
refused("a unit that is not one", W + "/assets", {"kind": "part", "field": "electronics", "name": "x", "unit": "bag"}, want="unit")
refused("an origin that is not one", W + "/assets", {"kind": "part", "field": "electronics", "name": "x", "origin": "ebay"}, want="comes from")
refused("a negative minimum", W + "/assets", {"kind": "part", "field": "electronics", "name": "x", "min_stock": -1}, want="minimum")
st, r = owner.api("PATCH", f"/v1/assets/{wire['id']}", {"location": "Drawer 2", "min_stock": 4})
check("details are edited, the rest stays", st == 200 and (r["location"], r["min_stock"], r["unit"], r["quantity"]) == ("Drawer 2", 4, "m", 10), r)
st, r = owner.api("PATCH", f"/v1/assets/{wire['id']}", {"min_stock": None})
check("a minimum is taken off", st == 200 and "min_stock" not in r, r)
found = lambda q: [a["id"] for a in owner.api("GET", f"{W}/assets?kind=part&q={q}")[1]["assets"]]
check("parts are found by number, equivalent and place", found(NUMBER) == [cap["id"]] and found("TX-46") == [oil["id"]] and found("B3") == [oil["id"]], (found(NUMBER), found("TX-46"), found("B3")))

# --- stock with decimals ---------------------------------------------------------------------
st, r = owner.api("POST", f"/v1/assets/{wire['id']}/stock", {"delta": 2.5, "cost": 600, "shop": "Secret Supplies"})
check("2.5 m more", st == 200 and r["quantity"] == 12.5, r)
refused("taking more than there is", f"/v1/assets/{wire['id']}/stock", {"delta": -12.75}, want="Only 12.5 m in stock")

# --- an entry: what came out, what went in, where ---------------------------------------------
radio = add(kind="device", name="Philips B5X", brand="Philips", model="B5X42A", status="received")
D = f"/v1/assets/{radio['id']}"
lines = [
    {"part_id": cap["id"], "quantity": 2, "place": "C12, C13", "removed": "50 uF, bulging"},
    {"part_id": cap["id"], "quantity": 1, "place": "C21"},
    {"part_id": wire["id"], "quantity": 1.5, "place": "Dial lamps"},
    {"name": "Knob, brown bakelite", "quantity": 1, "origin": "donor", "place": "Volume", "removed": "Cracked knob"},
    {"removed": "Mains filter capacitor", "place": "C1"},
]
st, e = owner.api("POST", D + "/log", {"title": "Supply recapped", "body": "New capacitors.", "parts": lines})
ps = e["parts"]
check("an entry lists a line per place", st == 201 and len(ps) == 5 and ps[0]["place"] == "C12, C13" and ps[0]["removed"] == "50 uF, bulging" and ps[0]["part_number"] == NUMBER, e)
check("...from the stock or not", ps[2]["quantity"] == 1.5 and ps[2]["unit"] == "m" and ps[3]["part_name"].startswith("Knob") and ps[3]["origin"] == "donor" and "part_id" not in ps[3], ps)
check("...and what only came out", ps[4]["part_name"] == "" and ps[4]["removed"] == "Mains filter capacitor", ps[4])
stock = lambda part: owner.api("GET", f"/v1/assets/{part['id']}")[1]
c = stock(cap)
check("both places come out of the stock, in one movement", c["quantity"] == 5 and c["stock_total"] == 2 and c["stock"][0]["delta"] == -3, (c["quantity"], c["stock"]))
check("1.5 m of wire too", stock(wire)["quantity"] == 11, stock(wire)["quantity"])
check("the movement says where it went", stock(wire)["stock"][0]["reason"] == "Supply recapped", stock(wire)["stock"][0])
d = owner.api("GET", D)[1]
# 12.5 m bought for 26.00: 1.5 m is 3.12
check("the job costs its share of the metres bought", any(u["part_id"] == wire["id"] and u["cost"]["amount"] == 312 and u["unit"] == "m" for u in d["parts_used"]), d["parts_used"])
st, r = owner.api("PATCH", f"{D}/log/{e['id']}", {"body": "New capacitors.", "parts": [lines[0], {**lines[2], "quantity": 0.5}, lines[3]]})
c, wq = stock(cap), stock(wire)
check("editing the lines moves the stock by the difference", st == 200 and c["quantity"] == 6 and wq["quantity"] == 12 and wq["stock"][0]["delta"] == -0.5 and wq["stock_total"] == 3, (st, c["quantity"], wq["quantity"]))
owner.api("PATCH", f"{D}/log/{e['id']}", {"body": "New capacitors, 105 C."})
check("an edit without parts leaves them", len(owner.api("GET", D)[1]["log"][0]["parts"]) == 3)
for name, line in {"nothing named": {"place": "C1"}, "none of it": {"part_id": cap["id"], "quantity": 0}, "a unit that is not one": {"name": "x", "unit": "bag"},
                   "an origin that is not one": {"name": "x", "origin": "ebay"}, "another workshop's part": {"part_id": 1, "quantity": 1}, "a place too long": {"name": "x", "place": "x" * 201}}.items():
    refused(name, D + "/log", {"body": "x", "parts": [line]})
refused("51 lines", D + "/log", {"body": "x", "parts": [{"name": f"Part {i}"} for i in range(51)]}, want="50")

# --- visitors: what was fitted and where, never stock, prices or shops ---------------------------
see = lambda path, viewer=None: (viewer.api("GET", path) if viewer else call("GET", API + path))[1]
SECRET = ["stock", "price", "cost", "shop", "Secret Supplies", "part_id", "location", "Shelf B3", "Drawer 2", "min_stock", "parts_used", "bom"]
for who, viewer in {"a visitor": None, "another member": stranger}.items():
    item = see(D, viewer)
    fitted = item.get("fitted", [])
    check(f"{who} sees what was fitted, where, and what came out", len(fitted) == 3 and fitted[0]["part_name"] == "Capacitor 47 uF 450 V" and fitted[0]["place"] == "C12, C13"
          and fitted[0]["removed"] == "50 uF, bulging" and fitted[0]["quantity"] == 2 and fitted[1]["unit"] == "m", fitted)
    check(f"...in the logbook too", len(item["log"][0].get("parts", [])) == 3, item["log"][0])
    for path in [D, D + "/log", f"{W}/logbook", f"{W}/feed", "/v1/feed", "/v1/models/philips/b5x42a", f"/v1/search?q={NUMBER}"]:
        st, body = (viewer.api("GET", path) if viewer else call("GET", API + path))
        if st == 404 or st == 401:
            continue

        def keys(x):
            if isinstance(x, dict):
                for k, v in x.items():
                    yield k
                    yield from keys(v)
            elif isinstance(x, list):
                for v in x:
                    yield from keys(v)
            elif isinstance(x, str):
                yield x
        ours = json.dumps(body)
        found_keys = set(keys(body))
        leaks = [s for s in SECRET if s in found_keys or (" " in s and s in ours)]
        check(f"...and nothing of the stock in {path.split('?')[0].replace(slug, '<slug>').replace(str(radio['id']), '<id>')}", not leaks, leaks)
    check(f"...and no part's page", (viewer.api("GET", f"/v1/assets/{cap['id']}") if viewer else call("GET", API + f"/v1/assets/{cap['id']}"))[0] in (403, 404))
entries = lambda q, viewer=None: [x["id"] for x in see(f"/v1/search?type=entries&q={q}", viewer)["entries"]]
check("an entry is found by the part fitted in it", entries(NUMBER) == [e["id"]], entries(NUMBER))
check("...and by what came out", e["id"] in entries("bulging+uF"), entries("bulging+uF"))

st, r = owner.api("PATCH", W, {"show_parts": False})
check("the workshop can keep its parts to itself", st == 200 and r["show_parts"] is False, r)
item = see(D)
check("...then visitors see none", "fitted" not in item and "parts" not in item["log"][0], item.get("fitted"))
check("...nor find them", entries(NUMBER) == [], entries(NUMBER))
check("...its own people still do", len(owner.api("GET", D)[1]["fitted"]) == 3)
owner.api("PATCH", W, {"show_parts": True})
check("...and shown again", entries(NUMBER) == [e["id"]])

# --- a part renamed, a part deleted ------------------------------------------------------------
owner.api("PATCH", f"/v1/assets/{cap['id']}", {"name": "Nichicon 47 uF 450 V"})
check("a part renamed is renamed where it was fitted", see(D)["fitted"][0]["part_name"] == "Nichicon 47 uF 450 V")
owner.api("DELETE", f"/v1/assets/{cap['id']}")
check("a part deleted keeps its name there", see(D)["fitted"][0]["part_name"] == "Nichicon 47 uF 450 V" and see(D)["fitted"][0]["part_number"] == NUMBER, see(D)["fitted"][0])

# --- needed, the shopping list, minimum stock -----------------------------------------------------
st, r = owner.api("POST", D + "/bom", {"lines": [{"part_id": oil["id"], "quantity": 4.25, "note": "Tank"}]})
b = next(x for x in r["bom"] if x["part_id"] == oil["id"])
check("4.25 L needed, 3.5 in stock: 0.75 missing", st == 200 and (b["needed"], b["stock"], b["missing"], b["unit"]) == (4.25, 3.5, 0.75, "L"), b)
check("...at the last price: 10.50", b["estimate"]["amount"] == 1050, b)
shop = owner.api("GET", W + "/shopping")[1]["items"]
o = next(x for x in shop if x["part_id"] == oil["id"])
check("the shopping list adds the minimum to keep: 2.25 L", o["to_buy"] == 2.25 and o["min_stock"] == 1.5 and o["for"][0]["short"] == 4.25, o)
owner.api("PATCH", D + f"/bom/{b['id']}", {"quantity": 0.5})
check("enough for the job and the shelf: off the list", all(x["part_id"] != oil["id"] for x in owner.api("GET", W + "/shopping")[1]["items"]))
owner.api("POST", f"/v1/assets/{oil['id']}/stock", {"delta": -2.25, "reason": "Spilled"})
low = owner.api("GET", W + "/assets?kind=part&low=true")[1]
check("below its minimum: in the list of parts running low", [a["id"] for a in low["assets"]] == [oil["id"]] and low["total"] == 1, low["assets"])

# --- receipts and invoices ------------------------------------------------------------------------
st, rc = owner.api("POST", W + "/receipts", {"bought_on": "2026-12-20", "shop": "Secret Supplies", "lines": [{"part_id": oil["id"], "quantity": 3.5, "cost": 5250}, {"part_id": wire["id"], "quantity": 1.5, "cost": 300}]})
check("a receipt with 3.5 L and 1.5 m", st == 201 and [(x["quantity"], x["unit"]) for x in rc["lines"]] == [(3.5, "L"), (1.5, "m")] and rc["total"]["totals"][0]["amount"] == 5550, rc)
check("...into the stock", stock(oil)["quantity"] == 4.75 and stock(wire)["quantity"] == 13.5, (stock(oil)["quantity"], stock(wire)["quantity"]))
draft = owner.api("GET", D + "/invoice-draft")[1]
units = {x["description"]: (x["quantity"], x["unit"]) for x in draft["lines"]}
check("an invoice starts with the parts, also those not from the stock", units.get("Cloth wire") == (0.5, "m") and units.get("Knob, brown bakelite") == (1, ""), units)
st, inv = owner.api("POST", W + "/invoices", {"repair": radio["id"], "issued_on": "2026-12-31", "customer": {"name": "Ana"}, "lines": [
    {"kind": "work", "description": "Recapping", "quantity": 2.25, "unit": "h", "unit_price": 4000}, {"kind": "part", "description": "Oil", "quantity": 3.5, "unit": "L", "unit_price": 1299}]})
check("an invoice of 2.25 h and 3.5 L: 135.47", st == 201 and inv["subtotal"] == 9000 + 4547 and inv["lines"][1]["unit"] == "L", inv)
lst = owner.api("GET", W + "/invoices")[1]
check("...the same in the list", (lst["invoices"][0]["total"]["amount"] if isinstance(lst["invoices"][0]["total"], dict) else lst["invoices"][0]["total"]) == 13547, lst["invoices"][0])

print("All good.")
