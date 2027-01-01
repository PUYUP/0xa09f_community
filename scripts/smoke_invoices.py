#!/usr/bin/env python3
"""
Invoices: what a customer pays for a repair, filled in from the repair, with
its number, whether it is paid, its PDF, who sees it, and its pages.
  python3 scripts/smoke_invoices.py
"""

import concurrent.futures
import datetime
import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import WEB, Browser, Member, check  # noqa: E402

owner, member, viewer, outsider = Member("iowner"), Member("imember"), Member("iviewer"), Member("ioutsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Invoice Bench", "description": "", "visibility": "public"})
slug = w["slug"]
W = f"/v1/workshops/{slug}"
V = f"{W}/invoices"
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, w2 = outsider.api("POST", "/v1/workshops", {"name": "Other Bench", "description": "", "visibility": "public"})
add = lambda kind, name, **k: member.api("POST", f"{W}/assets", {"kind": kind, "name": name, **k})[1]
stock = lambda p, delta, **k: member.api("POST", f"/v1/assets/{p['id']}/stock", {"delta": delta, "reason": "", **k})
today = datetime.datetime.now(datetime.timezone.utc).date()
day = lambda ago: (today - datetime.timedelta(days=ago)).isoformat()
work = lambda text, price, n=1: {"kind": "work", "description": text, "quantity": n, "unit_price": price * 100}
part = lambda text, price, n=1: {"kind": "part", "description": text, "quantity": n, "unit_price": price * 100}

st, svc = owner.api("POST", f"{W}/services", {"category": "repair", "name": "Radio repair", "description": "", "price": ""})
radio = add("device", "Philips B5X42A", brand="Philips", model="B5X42A", serial="4711", service_id=svc["id"],
            owner={"name": "Budi Santoso", "address": "Jalan Mawar 1\nBandung", "contact": "0812 3456 7890"})
amp = add("project", "Headphone amp")
res, tube = add("part", "Resistor 10k", quantity=0), add("part", "EL84", quantity=5)
R = f"/v1/assets/{radio['id']}"

# --- currency, and refusals ------------------------------------------------------------------
new = {"repair": radio["id"], "issued_on": day(0), "customer": {"name": "Budi Santoso", "address": "Jalan Mawar 1", "contact": "0812"}, "item": "Philips B5X42A, serial 4711",
       "lines": [work("Recapping and alignment", 250000), part("Resistor 10k", 500, 10)], "discount": 1000000, "note": "Warranty 30 days"}
st, r = member.api("POST", V, new)
check("the first price asks for its currency", st == 400 and r["error"] == "currency_needed", (st, r))
stock(res, 100, cost=2000000, currency="IDR")
stock(res, -10, device_id=radio["id"])
stock(tube, -2, device_id=radio["id"])
stock(res, -5, device_id=amp["id"])
for body, why in (({"customer": {"name": " "}}, "no customer"), ({"lines": []}, "no lines"), ({"lines": [work("", 1)]}, "nothing described"), ({"lines": [work("x", -1)]}, "a negative price"),
                  ({"lines": [work("x", 1, 0)]}, "none of it"), ({"lines": [{**work("x", 1), "kind": "tax"}]}, "another kind of line"), ({"discount": 99999999999}, "a discount over the total"),
                  ({"issued_on": day(-3)}, "a date to come"), ({"repair": amp["id"]}, "a project"), ({"repair": 999999999}, "no such repair")):
    st, r = member.api("POST", V, new | body)
    check(f"refused: {why}", st == 400 and r.get("message"), (st, r))

# --- filled in from the repair --------------------------------------------------------------------
st, d = member.api("GET", f"{R}/invoice-draft")
check("a new one is filled in: owner, device, service", st == 200 and d["customer"]["name"] == "Budi Santoso" and d["item"] == "Philips B5X42A, serial 4711"
      and d["lines"][0] == {"kind": "work", "description": "Radio repair", "quantity": 1, "unit": "", "cost_each": None}, (st, d))
check("...and the parts used on it, with what they cost (not known: said so)", d["lines"][1:] == [{"kind": "part", "description": "Resistor 10k", "quantity": 10, "unit": "", "cost_each": 20000},
      {"kind": "part", "description": "EL84", "quantity": 2, "unit": "", "cost_each": None}], d["lines"])
check("only a repair has one, and only for those who can write it", [member.api("GET", f"/v1/assets/{amp['id']}/invoice-draft")[0], viewer.api("GET", f"{R}/invoice-draft")[0],
      outsider.api("GET", f"{R}/invoice-draft")[0]] == [400, 403, 403])

# --- made, numbered, changed, paid ------------------------------------------------------------------
st, a = member.api("POST", V, new)
check("an invoice is made: INV-0001, not paid, with its total (refusals used no number)", st == 201 and a["number"] == "INV-0001" and a["paid_on"] == "" and a["currency"] == "IDR"
      and (a["subtotal"], a["discount"], a["total"]) == (25500000, 1000000, 24500000) and a["repair"]["id"] == radio["id"], (st, a))
check("nothing on it says what the parts cost", "cost" not in str(a), a)
with concurrent.futures.ThreadPoolExecutor(4) as ex:
    made = [x[1] for x in ex.map(lambda _: member.api("POST", V, new), range(4))]
check("four at once get four numbers", sorted(x["number"] for x in made) == [f"INV-{n:04d}" for n in range(2, 6)], [x.get("number") for x in made])
last = max(made, key=lambda x: x["number"])
st, _ = member.api("DELETE", f"{V}/{last['id']}")
st2, b = member.api("POST", V, new)
check("a deleted one's number is not used again", st == 204 and st2 == 201 and b["number"] == "INV-0006", (st, b.get("number")))
I = f"{V}/{a['id']}"
st, r = member.api("PUT", I, new | {"customer": {"name": "Siti", "address": "", "contact": ""}, "lines": [work("Alignment", 100000)], "discount": 0, "note": ""})
check("it is changed; the number and the repair stay", st == 200 and r["number"] == "INV-0001" and r["customer"]["name"] == "Siti" and r["total"] == 10000000 and len(r["lines"]) == 1 and r["repair"]["id"] == radio["id"], r)
st, _ = member.api("PUT", f"{I}/paid", {"paid_on": day(1)})
check("it is marked as paid", st == 204 and member.api("GET", I)[1]["paid_on"] == day(1), st)
check("...not on a day to come", member.api("PUT", f"{I}/paid", {"paid_on": day(-5)})[0] == 400)
st, l = member.api("GET", V)
check("the list: the newest first, and what is still to be paid", [x["number"] for x in l["invoices"]] == ["INV-0006", "INV-0004", "INV-0003", "INV-0002", "INV-0001"] and (l["count"], l["unpaid"]) == (5, 4)
      and l["to_pay"] == [{"amount": 4 * 24500000, "currency": "IDR"}], l)
check("...those not paid only", [x["number"] for x in member.api("GET", f"{V}?unpaid=1")[1]["invoices"]][-1] == "INV-0002")
kept = next(x for x in made if x is not last)
check("...and older ones", [x["number"] for x in member.api("GET", f"{V}?before={kept['id']}")[1]["invoices"]][0] < kept["number"])
st, r = member.api("GET", W)
check("the workshop counts them for its menu", (r["invoice_count"], r["unpaid_count"]) == (5, 4), r)
check("the repair lists them", len(member.api("GET", R)[1]["invoices"]) == 5)

# --- who sees them --------------------------------------------------------------------------------------
st, r = viewer.api("GET", I)
check("a viewer sees it, without changing it", st == 200 and not r["can_edit"], st)
check("a viewer cannot write, pay or delete", [viewer.api("POST", V, new)[0], viewer.api("PUT", I, new)[0], viewer.api("PUT", f"{I}/paid", {"paid_on": ""})[0], viewer.api("DELETE", I)[0]] == [403] * 4)
check("outsiders see none, even in a public workshop", [outsider.api("GET", V)[0], outsider.api("GET", I)[0], outsider.api("GET", f"{I}/pdf")[0]] == [403] * 3)
O = f"/v1/workshops/{w2['slug']}/invoices/{a['id']}"
check("...nor through their own workshop", [outsider.api("GET", O)[0], outsider.api("PUT", O, new)[0], outsider.api("PUT", f"{O}/paid", {"paid_on": ""})[0], outsider.api("DELETE", O)[0], outsider.api("GET", f"{O}/pdf")[0],
      outsider.api("POST", f"/v1/workshops/{w2['slug']}/invoices", new | {"currency": "IDR"})[0]] == [404] * 5 + [400])
st, r = outsider.api("GET", R)
st2, r2 = outsider.api("GET", W)
check("...nor on the public repair or workshop", st == 200 and "invoices" not in r and st2 == 200 and "invoice_count" not in r2, (st, st2))

# --- web ----------------------------------------------------------------------------------------------------
text = lambda html: re.sub(r"\s+", " ", re.sub(r"<[^>]+>", " ", re.sub(r"(?s)<script.*?</script>", "", html))).replace("\u00a0", " ")
mb, vb, anon = Browser(), Browser(), Browser()
mb.login(member)
vb.login(viewer)
B = f"/w/{slug}/invoices"
lamp = add("device", "Table lamp", owner={"name": "Tono", "address": "", "contact": "tono@example.com"})
stock(res, -4, device_id=lamp["id"])
D = f"/w/{slug}/repairs/{lamp['id']}"
check("web: a repair offers Create invoice, to those who can", f'href="{B}/new?repair={lamp["id"]}"' in mb.get(D)[2] and "Create invoice" not in vb.get(D)[2] and "Create invoice" not in anon.get(D)[2])
st, _, html = mb.get(f"{B}/new?repair={lamp['id']}")
check("web: the form is filled in, with what a part cost beside it", st == 200 and 'value="Tono"' in html and 'value="Resistor 10k"' in html and 'value="200"' in html and "cost you IDR 200 each" in text(html), st)
form = {"customer_name": "Tono", "customer_contact": "", "customer_address": "", "item": "Table lamp", "issued_on": day(0), "discount": "", "note": "",
        "line_kind": "work", "line_text": "New cord", "line_qty": "1", "line_price": "75.000", "line_cost": ""}
st, _, html = mb.post(f"{B}/new?/save&repair={lamp['id']}", **(form | {"line_price": "cheap"}))
check("web: something that is not an amount is refused, keeping what was typed", st == 400 and "New cord: enter the price as an amount" in text(html) and 'value="cheap"' in html, st)
st, _, html = mb.post(f"{B}/new?/save&repair={lamp['id']}", **(form | {"line_price": ""}))
check("web: ...a price left out too: free has to be said", st == 400 and "New cord: enter the price, 0 when it is free" in text(html), st)
st, loc, _ = mb.post(f"{B}/new?/save&repair={lamp['id']}", **form)
check("web: an invoice is made and opens (75.000 is seventy-five thousand)", st == 303 and re.search(r"/invoices/\d+$", loc) is not None, (st, loc))
page = f"{B}/{loc.rsplit('/', 1)[1]}"
st, _, html = mb.get(page)
check("web: its page says what is billed, and that it is not paid", all(s in text(html) for s in ("INV-0007", "Tono", "New cord", "IDR 75,000", "Not paid", "Mark as paid")), text(html)[-900:])
check("web: a viewer reads it and exports it, without the ways to change it", "Export PDF" in vb.get(page)[2] and "Mark as paid" not in vb.get(page)[2] and vb.get(f"{page}/edit")[0] == 303)
mb.post(f"{page}?/paid", paid="1")
check("web: Mark as paid", "Paid on" in text(mb.get(page)[2]) and "Mark as not paid" in text(mb.get(page)[2]))
mb.post(f"{page}?/paid", paid="0")
check("web: ...and not after all", "Mark as paid" in text(mb.get(page)[2]))
mb.post(f"{page}/edit?/save", **(form | {"line_price": "80000", "discount": "5.000"}))
check("web: Edit changes it", "IDR 75,000" in text(mb.get(page)[2]) and "IDR 80,000" in text(mb.get(page)[2]))
check("web: the repair shows it, visitors do not", "INV-0007" in mb.get(D)[2] and "INV-0007" not in anon.get(D)[2] and "tono@example.com" not in anon.get(D)[2])
check("web: Invoices is in the menu once there is one, for its people", f'href="{B}"' in mb.get(f"/w/{slug}")[2] and f'href="{B}"' not in anon.get(f"/w/{slug}")[2])
st, _, html = mb.get(f"{B}?unpaid=1")
check("web: the list, those not paid", st == 200 and "still to be paid" in text(html) and "INV-0007" in html and "INV-0001" not in html, st)
check("web: visitors get none of its pages", [anon.get(p)[0] for p in (B, page, f"{page}/edit", f"{page}/pdf", f"{B}/new?repair={lamp['id']}")] == [404] * 5)

res_ = mb.opener.open(WEB + f"{page}/pdf")
body = res_.read()
check("pdf: named after its number and day", body.startswith(b"%PDF-") and res_.headers["Content-Disposition"] == f'attachment; filename="inv-0007-{day(0)}.pdf"' and "no-store" in res_.headers["Cache-Control"], dict(res_.headers))

# --- the repair deleted, the workshop deleted -----------------------------------------------------------------
owner.api("DELETE", f"/v1/assets/{lamp['id']}")
st, r = member.api("GET", f"{V}/{page.rsplit('/', 1)[1]}")
check("an invoice stays when its repair is deleted", st == 200 and r["item"] == "Table lamp" and "repair" not in r and r["total"] == 7500000, r)
st, loc, _ = mb.post(f"{page}?/delete")
check("web: deleting it goes back to the list", st == 303 and loc.endswith("/invoices") and mb.get(page)[0] == 404, (st, loc))
check("the workshop goes, with its invoices", owner.api("DELETE", W, {"confirm_name": "Invoice Bench"})[0] == 204 and member.api("GET", V)[0] == 404)
outsider.api("DELETE", f"/v1/workshops/{w2['slug']}", {"confirm_name": "Other Bench"})
print("all invoice checks passed")
