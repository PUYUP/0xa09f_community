#!/usr/bin/env python3
"""
What parts cost: the price of a purchase (all together, as on the receipt),
a part's last and average price, the parts cost of repairs and projects, what
the shopping list should come to, the workshop's currency, and who sees it.
  python3 scripts/smoke_prices.py
"""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

owner, member, viewer, outsider = Member("powner"), Member("pmember"), Member("pviewer"), Member("poutsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Price Bench", "description": "", "visibility": "public"})
slug = w["slug"]
W = f"/v1/workshops/{slug}"
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
add = lambda kind, name, **k: member.api("POST", f"{W}/assets", {"kind": kind, "name": name, **k})
get = lambda a: member.api("GET", f"/v1/assets/{a['id']}")[1]
move = lambda p, delta, who=member, **k: who.api("POST", f"/v1/assets/{p['id']}/stock", {"delta": delta, "reason": "", **k})
IDR = lambda n: {"amount": n * 100, "currency": "IDR"}

# --- the currency, and recording a price -------------------------------------------------
st, res = add("part", "Resistor 10k", quantity=0)
st, r = move(res, 10, cost=200000)
check("a first price asks for its currency, and nothing is added", st == 400 and r["error"] == "currency_needed" and get(res)["quantity"] == 0, (st, r))
st, r = move(res, 10, cost=200000, currency="XQQ")
check("an unknown currency is refused", st == 400, (st, r))
st, r = move(res, 10, cost=200000, currency="IDR", shop="Glodok")
check("a purchase keeps what was paid and where", st == 200 and get(res)["stock"][0]["cost"] == IDR(2000) and get(res)["stock"][0]["shop"] == "Glodok", (st, r))
st, r = member.api("GET", W)
check("the first price chose the workshop's currency", r.get("currency") == "IDR", r.get("currency"))
for body, why in (({"delta": -1, "cost": 100}, "a price for parts taken out"), ({"delta": 1, "cost": -1}, "a negative price"), ({"delta": 1, "shop": "x" * 121}, "a shop over 120 characters")):
    st, r = member.api("POST", f"/v1/assets/{res['id']}/stock", {"reason": "", **body})
    check(f"refused: {why}", st == 400, (st, r))
st, r = move(res, 10, who=viewer, cost=1)
check("a viewer cannot record a price", st == 403, st)

# --- jobs: the average paid by then, unchanged by later purchases -------------------------
st, radio = add("device", "Philips B5X")
move(res, -5, device_id=radio["id"])
check("a job's parts cost: 5 of 10 bought for 2,000 are 1,000", get(radio)["parts_cost"] == {"totals": [IDR(1000)], "unpriced": 0}, get(radio).get("parts_cost"))
move(res, 10, cost=600000)
d = get(radio)
check("a later, dearer purchase leaves the job's cost alone", d["parts_cost"]["totals"] == [IDR(1000)] and d["parts_used"][0]["cost"] == IDR(1000), d["parts_cost"])
p = get(res)["price"]
check("the part shows its last and average price", (p["last_cost"], p["last_quantity"], p["total_cost"], p["total_quantity"]) == (600000, 10, 800000, 20), p)
st, amp = add("project", "Headphone amp")
st, e = member.api("POST", f"/v1/assets/{amp['id']}/log", {"body": "Biasing.", "parts": [{"part_id": res["id"], "quantity": 2}]})
check("parts used in a logbook entry cost the average so far (400 each)", get(amp)["parts_cost"]["totals"] == [IDR(800)], get(amp)["parts_cost"])
member.api("PATCH", f"/v1/assets/{amp['id']}/log/{e['id']}", {"body": "Biasing.", "parts": [{"part_id": res["id"], "quantity": 4}]})
check("...and follow when the entry is changed", get(amp)["parts_cost"]["totals"] == [IDR(1600)], get(amp)["parts_cost"])

# --- parts from before prices: recorded and corrected afterwards ----------------------------
st, tube = add("part", "EL84", quantity=4)
move(tube, -2, device_id=radio["id"])
check("a part without a price is said to be left out, not counted as free", get(radio)["parts_cost"] == {"totals": [IDR(1000)], "unpriced": 1}, get(radio)["parts_cost"])
hist = get(tube)["stock"]
first, used = hist[-1]["id"], hist[0]["id"]
T = f"/v1/assets/{tube['id']}/stock"
st, _ = member.api("PATCH", f"{T}/{first}", {"cost": 40000000, "shop": "Pasar Senen"})
check("a price recorded later counts for the job too", st == 204 and get(radio)["parts_cost"] == {"totals": [IDR(201000)], "unpriced": 0}, (st, get(radio)["parts_cost"]))
member.api("PATCH", f"{T}/{first}", {"cost": 20000000, "shop": "Pasar Senen"})
check("correcting a price corrects the job", get(radio)["parts_cost"]["totals"] == [IDR(101000)], get(radio)["parts_cost"])
st, _ = member.api("PATCH", f"{T}/{used}", {"cost": 100})
check("parts taken out have no price", st == 404, st)
st, _ = member.api("PATCH", f"/v1/assets/{res['id']}/stock/{first}", {"cost": 100})
check("a price is only set through its own part", st == 404, st)
st, _ = viewer.api("PATCH", f"{T}/{first}", {"cost": 100})
check("a viewer cannot change a price", st == 403, st)
st, _ = outsider.api("PATCH", f"{T}/{first}", {"cost": 100})
check("...nor find it from outside", st == 404, st)

# --- what is still to buy ---------------------------------------------------------------------
st, cap = add("part", "Capacitor 47uF")
member.api("POST", f"/v1/assets/{amp['id']}/bom", {"lines": [{"part_id": tube["id"], "quantity": 5}, {"part_id": cap["id"], "quantity": 1}]})
d = get(amp)
line = next(x for x in d["bom"] if x["part_id"] == tube["id"])
check("a project's missing parts: 3 EL84 at the last price, one part without", line["missing"] == 3 and line["estimate"] == IDR(150000) and d["bom_estimate"] == {"totals": [IDR(150000)], "unpriced": 1}, d.get("bom_estimate"))
st, sh = member.api("GET", f"{W}/shopping")
check("the shopping list comes to the same", sh["estimate"] == {"totals": [IDR(150000)], "unpriced": 1}, sh.get("estimate"))

# --- another currency: kept apart, never converted ----------------------------------------------
st, r = member.api("PATCH", W, {"currency": "USD"})
check("a member cannot change the workshop's currency", st == 403, st)
st, r = owner.api("PATCH", W, {"currency": "USD"})
check("its settings change the currency", st == 200 and r["currency"] == "USD", (st, r.get("currency")))
st, r = owner.api("PATCH", W, {"description": "Prices."})
check("...which other changes leave alone", r["currency"] == "USD", r.get("currency"))
move(cap, 2, cost=300)
move(cap, -1, device_id=radio["id"])
check("totals are per currency", get(radio)["parts_cost"]["totals"] == [IDR(101000), {"amount": 150, "currency": "USD"}], get(radio)["parts_cost"])

# --- who sees it --------------------------------------------------------------------------------
check("a viewer of the workshop sees costs", viewer.api("GET", f"/v1/assets/{radio['id']}")[1].get("parts_cost") is not None)
for who, r in (("visitors", call("GET", f"{API}/v1/assets/{radio['id']}")[1]), ("other members", outsider.api("GET", f"/v1/assets/{radio['id']}")[1])):
    check(f"{who} see the public repair without any price", r.get("name") == "Philips B5X" and not any(k in r for k in ("parts_cost", "bom_estimate", "parts_used", "price")), list(r))
check("...nor the workshop's currency", "currency" not in outsider.api("GET", W)[1])

# --- web (without JavaScript) ---------------------------------------------------------------------
mb, ob, anon = Browser(), Browser(), Browser()
mb.login(member)
ob.login(owner)
text = lambda html: re.sub(r"\s+", " ", re.sub(r"<[^>]*>", "", re.sub(r"<!--.*?-->", "", html))).replace("\u00a0", " ").replace("&nbsp;", " ")
ob.post(f"/w/{slug}/settings?/update", name="Price Bench", description="", visibility="public", currency="IDR", fields=["electronics"])
check("web: the currency is chosen in the settings", member.api("GET", W)[1]["currency"] == "IDR")
st, loc, _ = mb.post(f"/w/{slug}/parts/new?/save", kind="part", name="Fuse 1A", quantity="5", price="20.000", shop="Glodok")
st2, _, html = mb.get(loc)
check("web: a part is added with what its stock cost (20.000 is twenty thousand)", st == 303 and "/parts/" in loc and "IDR 20,000" in text(html) and "IDR 4,000 each" in text(html), (st, loc))
fuse = {"id": int(loc.rsplit("/", 1)[1])}
st, _, html = mb.post(f"/w/{slug}/parts/new?/save", kind="part", name="Fuse 2A", quantity="5", price="cheap", shop="")
check("web: something that is not an amount is refused, keeping what was typed", st == 400 and "Enter what you paid as an amount" in html and 'value="cheap"' in html, st)
F = f"/w/{slug}/parts/{fuse['id']}"
st, _, html = mb.post(f"{F}?/stock", amount="2", direction="in", reason="", price="0.125", shop="")
check("web: ...on the part's page too, and nothing is added", st == 400 and get(fuse)["quantity"] == 5, st)
mb.post(f"{F}?/stock", amount="5", direction="in", reason="", price="30,000", shop="Online")
check("web: adding on the part's page records the price", get(fuse)["price"]["last_cost"] == 3000000 and get(fuse)["price"]["last_shop"] == "Online", get(fuse)["price"])
mb.post(f"{F}?/stock", amount="1", direction="out", reason="", price="99", shop="", device_id=str(radio["id"]))
check("web: Use ignores a price left in the form", get(fuse)["quantity"] == 9, get(fuse)["quantity"])
last = next(m["id"] for m in get(fuse)["stock"] if m.get("shop") == "Online")
mb.post(f"{F}?/setPrice", movement_id=str(last), price="25000.50", shop="Online")
check("web: a price is corrected in the history", get(fuse)["price"]["last_cost"] == 2500050, get(fuse)["price"])
st, _, html = mb.post(f"{F}?/setPrice", movement_id=str(last), price="", shop="")
check("web: ...but not emptied by accident", st == 400 and get(fuse)["price"]["last_cost"] == 2500050, st)
mb.post(f"{F}?/removePrice", movement_id=str(last))
check("web: ...and removed", get(fuse)["price"]["last_cost"] == 2000000, get(fuse)["price"])
st, _, html = mb.get(f"/w/{slug}/repairs/{radio['id']}?tab=parts")
check("web: a repair shows its parts cost, per currency", "Parts cost" in text(html) and re.search(r"IDR 1\d\d,\d{3} \+ \$1\.50", text(html)) is not None, st)
st, _, html = anon.get(f"/w/{slug}/repairs/{radio['id']}?tab=parts")
check("web: visitors never see it", st == 200 and "Philips B5X" in html and "Parts cost" not in html
      and re.search(r'parts_cost|IDR[\s\u00a0"]|\bEL84\b', html) is None, st)
st, _, html = mb.get(f"/w/{slug}/shopping")
check("web: the shopping list says about how much", "About IDR" in text(html) and "at the last prices" in text(html), st)
st, _, _ = mb.post(f"/w/{slug}/shopping?/partStock", part_id=str(tube["id"]), amount="3", direction="in", reason="", price="150.000", shop="Pasar Senen")
check("web: Bought on the shopping list records the price", get(tube)["price"]["last_cost"] == 15000000, get(tube)["price"])

owner.api("DELETE", W, {"confirm_name": "Price Bench"})
print("all price checks passed")
