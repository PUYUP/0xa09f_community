#!/usr/bin/env python3
"""
Estimates and warranty: what a repair is going to cost, filled in from the
repair, sent, approved or refused, and made into an invoice without typing it
again; the hours of the logbook on an invoice; until when it is under warranty.
  python3 scripts/smoke_estimates.py
"""

import concurrent.futures
import datetime
import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import WEB, Browser, Member, check  # noqa: E402

owner, member, viewer, outsider = Member("eowner"), Member("emember"), Member("eviewer"), Member("eoutsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Estimate Bench", "description": "", "visibility": "public"})
slug = w["slug"]
W = f"/v1/workshops/{slug}"
E, V = f"{W}/estimates", f"{W}/invoices"
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, w2 = outsider.api("POST", "/v1/workshops", {"name": "Other Estimates", "description": "", "visibility": "public"})
add = lambda kind, name, **k: member.api("POST", f"{W}/assets", {"kind": kind, "name": name, **k})[1]
today = datetime.datetime.now(datetime.timezone.utc).date()
day = lambda ahead: (today + datetime.timedelta(days=ahead)).isoformat()
work = lambda text, price, n=1, unit="": {"kind": "work", "description": text, "quantity": n, "unit": unit, "unit_price": price * 100}
part = lambda text, price, n=1: {"kind": "part", "description": text, "quantity": n, "unit_price": price * 100}

radio = add("device", "Philips B5X42A", brand="Philips", model="B5X42A", owner={"name": "Budi Santoso", "address": "Jalan Mawar 1", "contact": "0812 3456 7890"})
amp = add("project", "Headphone amp")
tube, cap = add("part", "EL84", quantity=0), add("part", "Capacitor 47 µF", quantity=0)
R = f"/v1/assets/{radio['id']}"
member.api("POST", f"/v1/assets/{tube['id']}/stock", {"delta": 4, "reason": "", "cost": 40000000, "currency": "IDR"})
jobs = [member.api("POST", f"{R}/jobs", {"name": n})[1] for n in ("Power supply", "Alignment", "Cabinet")]
member.api("PATCH", f"{R}/jobs/{jobs[2]['id']}", {"status": "not_needed"})
member.api("POST", f"{R}/bom", {"lines": [{"part_id": tube["id"], "quantity": 2}, {"part_id": cap["id"], "quantity": 3}]})

# --- filled in from the repair ---------------------------------------------------------------------
st, d = member.api("GET", f"{R}/estimate-draft")
lines = {x["description"]: x for x in d["lines"]}
check("a new one is filled in: whose it is, and the jobs it takes", st == 200 and d["customer"]["name"] == "Budi Santoso" and d["item"] == "Philips B5X42A"
      and [x["description"] for x in d["lines"] if x["kind"] == "work"] == ["Power supply", "Alignment"], (st, d))
check("...and the parts it needs, at what one cost (not known: said so)", (lines["EL84"]["quantity"], lines["EL84"]["cost_each"]) == (2, 10000000)
      and (lines["Capacitor 47 µF"]["quantity"], lines["Capacitor 47 µF"]["cost_each"]) == (3, None), d["lines"])
check("only a repair has one, and only for those who can write it", [member.api("GET", f"/v1/assets/{amp['id']}/estimate-draft")[0], viewer.api("GET", f"{R}/estimate-draft")[0],
      outsider.api("GET", f"{R}/estimate-draft")[0]] == [400, 403, 403])

# --- made, numbered, changed ---------------------------------------------------------------------------
new = {"repair": radio["id"], "issued_on": day(0), "valid_until": day(30), "customer": d["customer"], "item": d["item"],
       "lines": [work("Power supply", 250000), work("Alignment", 100000, 1.5, "h"), part("EL84", 150000, 2)], "discount": 5000000, "note": "Two weeks"}
for body, why in (({"lines": []}, "no lines"), ({"valid_until": day(-1)}, "a last day before it is made"), ({"valid_until": "soon"}, "no such day"), ({"repair": amp["id"]}, "a project"), ({"repair": 999999999}, "no such repair"),
                  ({"issued_on": day(5)}, "a date to come")):
    st, r = member.api("POST", E, new | body)
    check(f"refused: {why}", st == 400 and r.get("message"), (st, r))
st, a = member.api("POST", E, new)
check("an estimate is made: EST-0001, a draft, with its total", st == 201 and (a["number"], a["status"], a["expired"], a["currency"]) == ("EST-0001", "draft", False, "IDR")
      and (a["subtotal"], a["total"], a["valid_until"]) == (70000000, 65000000, day(30)) and a["repair"]["id"] == radio["id"], (st, a))
check("nothing on it says what the parts cost", "cost" not in str(a), a)
with concurrent.futures.ThreadPoolExecutor(4) as ex:
    made = [x[1] for x in ex.map(lambda _: member.api("POST", E, new), range(4))]
check("four at once get four numbers", sorted(x["number"] for x in made) == [f"EST-{n:04d}" for n in range(2, 6)], [x.get("number") for x in made])
I = f"{E}/{a['id']}"
st, r = member.api("PUT", I, new | {"discount": 0, "valid_until": ""})
check("it is changed; the number stays", st == 200 and (r["number"], r["total"], r["valid_until"]) == ("EST-0001", 70000000, ""), r)
st, old = member.api("POST", E, new | {"issued_on": day(-40), "valid_until": day(-10)})
check("nobody answered in time: expired", st == 201 and old["expired"] and old["status"] == "draft", old)

# --- sent, and answered ------------------------------------------------------------------------------------
status = lambda e, s, on=None, who=member: who.api("PUT", f"{E}/{e['id']}/status", {"status": s} | ({"on": on} if on else {}))
get = lambda e, who=member: who.api("GET", f"{E}/{e['id']}")[1]
check("an invoice cannot be made from one the customer has not approved", member.api("GET", f"{R}/invoice-draft?estimate={a['id']}")[0] == 400
      and member.api("POST", V, new | {"estimate": a["id"]})[1]["error"] == "unknown_estimate")
check("it is sent", status(a, "sent", day(-1))[0] == 204 and (get(a)["status"], get(a)["sent_on"], get(a)["answered_on"]) == ("sent", day(-1), ""), get(a))
check("...not on a day to come, nor to no such status", status(a, "sent", day(5))[0] == 400 and status(a, "lost")[0] == 400)
check("the customer approves it", status(a, "approved")[0] == 204 and (get(a)["status"], get(a)["sent_on"], get(a)["answered_on"]) == ("approved", day(-1), day(0)), get(a))
st, r = member.api("PUT", I, new)
check("what they agreed to cannot be changed", st == 409 and r["error"] == "answered" and get(a)["discount"] == 0, (st, r))
check("...unless the answer is taken back", status(a, "sent")[0] == 204 and member.api("PUT", I, new)[0] == 200 and status(a, "approved", day(0))[0] == 204)
check("another is refused", status(made[0], "refused")[0] == 204 and get(made[0])["status"] == "refused" and member.api("GET", f"{R}/invoice-draft?estimate={made[0]['id']}")[0] == 400)
st, l = member.api("GET", E)
check("the list: the newest first", [x["number"] for x in l["estimates"]] == [f"EST-{n:04d}" for n in range(6, 0, -1)] and (l["count"], l["open"]) == (6, 4), l)
check("...those not answered yet", {x["status"] for x in member.api("GET", f"{E}?open=1")[1]["estimates"]} == {"draft"})
check("...and older ones", [x["number"] for x in member.api("GET", f"{E}?before={old['id']}")[1]["estimates"]][0] == "EST-0005")
st, r = member.api("GET", W)
check("the workshop counts them for its menu", (r["estimate_count"], r["open_estimate_count"], r["invoice_count"]) == (6, 4, 0), r)
check("the repair lists them", len(member.api("GET", R)[1]["estimates"]) == 6)

# --- an invoice from it, with the hours and a warranty -------------------------------------------------------
for job, minutes in ((jobs[0], 90), (jobs[0], 45), (None, 20)):
    member.api("POST", f"{R}/log", {"body": "Work", "minutes": minutes} | ({"job_id": job["id"]} if job else {}))
st, d = member.api("GET", f"{R}/invoice-draft?estimate={a['id']}")
check("the invoice starts as the estimate says", st == 200 and d["estimate"] == {"id": a["id"], "number": "EST-0001"} and (d["discount"], d["note"]) == (5000000, "Two weeks")
      and [(x["description"], x["quantity"], x["unit"], x["unit_price"]) for x in d["lines"]] == [(x["description"], x["quantity"], x.get("unit", ""), x["unit_price"]) for x in new["lines"]], d)
check("...with the hours of the logbook beside it, by job", d["hours"] == [{"job": "Power supply", "hours": 2.25}, {"job": "", "hours": 0.33}], d.get("hours"))
check("...those come without an estimate too", member.api("GET", f"{R}/invoice-draft")[1]["hours"] == d["hours"])
bill = new | {"estimate": a["id"], "warranty_until": day(90), "warranty_note": "The work and the parts fitted"}
check("refused: a warranty over before it starts", member.api("POST", V, bill | {"warranty_until": day(-1)})[0] == 400)
st, v = member.api("POST", V, bill)
check("an invoice is made from it, under warranty", st == 201 and v["estimate"] == {"id": a["id"], "number": "EST-0001"} and (v["warranty_until"], v["warranty_note"]) == (day(90), "The work and the parts fitted")
      and v["total"] == 65000000, (st, v))
check("the estimate says so", get(a)["invoices"] == [{"id": v["id"], "number": "INV-0001"}] and member.api("GET", E)[1]["estimates"][-1]["invoiced"])
st, r = status(a, "draft")
check("...and its answer stays while the invoice is there", st == 409 and "INV-0001" in r["message"], (st, r))
check("the repair says until when", member.api("GET", R)[1]["invoices"][0]["warranty_until"] == day(90))
st, r = member.api("PUT", f"{V}/{v['id']}", new | {"warranty_until": "", "warranty_note": ""})
check("the warranty can be taken off; the estimate stays named", st == 200 and "warranty_until" not in r and r["estimate"]["number"] == "EST-0001", r)
member.api("PUT", f"{V}/{v['id']}", bill)

# --- who sees them --------------------------------------------------------------------------------------------
st, r = viewer.api("GET", I)
check("a viewer sees it, without changing it", st == 200 and not r["can_edit"], st)
check("a viewer cannot write, answer or delete", [viewer.api("POST", E, new)[0], viewer.api("PUT", I, new)[0], status(a, "sent", who=viewer)[0], viewer.api("DELETE", I)[0]] == [403] * 4)
check("outsiders see none, even in a public workshop", [outsider.api("GET", E)[0], outsider.api("GET", I)[0], outsider.api("GET", f"{I}/pdf")[0]] == [403] * 3)
O = f"/v1/workshops/{w2['slug']}/estimates/{a['id']}"
check("...nor through their own workshop", [outsider.api("GET", O)[0], outsider.api("PUT", O, new)[0], outsider.api("PUT", f"{O}/status", {"status": "sent"})[0], outsider.api("DELETE", O)[0], outsider.api("GET", f"{O}/pdf")[0]] == [404] * 5)
st, r = outsider.api("GET", R)
st2, r2 = outsider.api("GET", W)
check("...nor on the public repair or workshop", st == 200 and "estimates" not in r and st2 == 200 and "estimate_count" not in r2, (st, st2))

# --- web --------------------------------------------------------------------------------------------------------
text = lambda html: re.sub(r"\s+", " ", re.sub(r"<[^>]+>", " ", re.sub(r"(?s)<script.*?</script>", "", html))).replace("\u00a0", " ")
mb, vb, anon = Browser(), Browser(), Browser()
mb.login(member)
vb.login(viewer)
lamp = add("device", "Table lamp", owner={"name": "Tono", "address": "", "contact": "tono@example.com"})
D, B, C = f"/w/{slug}/repairs/{lamp['id']}", f"/w/{slug}/estimates", f"/w/{slug}/invoices"
check("web: a repair offers Create estimate, to those who can", f'href="{B}/new?repair={lamp["id"]}"' in mb.get(D)[2] and "Create estimate" not in vb.get(D)[2] and "Create estimate" not in anon.get(D)[2])
st, _, html = mb.get(f"{B}/new?repair={lamp['id']}")
check("web: the form is filled in, valid for thirty days", st == 200 and 'value="Tono"' in html and f'value="{day(30)}"' in html and "Warranty" not in text(html), st)
form = {"customer_name": "Tono", "customer_contact": "", "customer_address": "", "item": "Table lamp", "issued_on": day(0), "valid_until": day(14), "discount": "", "note": "",
        "line_kind": "work", "line_text": "New cord", "line_qty": "1", "line_price": "75.000", "line_cost": ""}
st, _, html = mb.post(f"{B}/new?/save&repair={lamp['id']}", **(form | {"valid_until": day(-3)}))
check("web: a last day already over is refused, keeping what was typed", st == 400 and "valid until its own day or later" in text(html) and 'value="New cord"' in html, st)
st, loc, _ = mb.post(f"{B}/new?/save&repair={lamp['id']}", **form)
check("web: an estimate is made and opens", st == 303 and re.search(r"/estimates/\d+$", loc) is not None, (st, loc))
page = f"{B}/{loc.rsplit('/', 1)[1]}"
html = mb.get(page)[2]
check("web: its page says what it costs, and what comes next", all(s in text(html) for s in ("EST-0007", "Tono", "New cord", "IDR 75,000", "Draft", "Valid until", "Mark as sent", "Customer approved")), text(html)[-900:])
check("web: a viewer reads and exports it, without the ways to change it", "Export PDF" in vb.get(page)[2] and "Mark as sent" not in vb.get(page)[2] and vb.get(f"{page}/edit")[0] == 303)
mb.post(f"{page}?/status", status="sent")
check("web: Mark as sent", "Sent on" in text(mb.get(page)[2]) and "Mark as sent" not in text(mb.get(page)[2]))
mb.post(f"{page}/edit?/save", **(form | {"line_price": "80000"}))
check("web: Edit changes it", "IDR 80,000" in text(mb.get(page)[2]))
mb.post(f"{page}?/status", status="approved")
html = mb.get(page)[2]
check("web: approved: no Edit any more, Create invoice instead", "Approved on" in text(html) and f'href="{page}/edit"' not in html and f'href="{C}/new?repair={lamp["id"]}&amp;estimate={page.rsplit("/", 1)[1]}"' in html
      and mb.get(f"{page}/edit")[0] == 303, text(html)[-900:])
check("web: ...on the repair's page too", f'estimate={page.rsplit("/", 1)[1]}"' in mb.get(D)[2] and "EST-0007" in mb.get(D)[2] and "EST-0007" not in anon.get(D)[2])
Q = f"repair={lamp['id']}&estimate={page.rsplit('/', 1)[1]}"
html = mb.get(f"{C}/new?{Q}")[2]
check("web: the invoice is filled in with what was approved", 'value="New cord"' in html and 'value="80000"' in html and "As approved in estimate EST-0007" in text(html), text(html)[:900])
st, loc, _ = mb.post(f"{C}/new?/save&{Q}", **(form | {"line_price": "80000", "warranty_until": day(30), "warranty_note": "The cord"}))
ipage = f"{C}/{loc.rsplit('/', 1)[1]}"
html = text(mb.get(ipage)[2])
check("web: the invoice names its estimate and its warranty", st == 303 and "Estimate EST-0007" in html and "Warranty until" in html and "The cord" in html, html[-900:])
html = mb.get(D)[2]
check("web: the repair says until when it is under warranty, to its people", "Warranty until" in text(html) and "Warranty until" not in text(anon.get(D)[2]))
check("web: Estimates is in the menu once there is one, for its people", f'href="{B}"' in mb.get(f"/w/{slug}")[2] and f'href="{B}"' not in anon.get(f"/w/{slug}")[2])
st, _, html = mb.get(f"{B}?open=1")
html = text(html)
check("web: the list, those not answered", st == 200 and "EST-0005" in html and "Expired" in html and "EST-0007" not in html, (st, html[-1500:]))
check("web: visitors get none of its pages", [anon.get(p)[0] for p in (B, page, f"{page}/edit", f"{page}/pdf", f"{B}/new?repair={lamp['id']}")] == [404] * 5)
res = mb.opener.open(WEB + f"{page}/pdf")
body = res.read()
check("pdf: named after its number and day", body.startswith(b"%PDF-") and res.headers["Content-Disposition"] == f'attachment; filename="est-0007-{day(0)}.pdf"' and "no-store" in res.headers["Cache-Control"], dict(res.headers))

# --- deleted -----------------------------------------------------------------------------------------------------
st, loc, _ = mb.post(f"{page}?/delete")
check("web: deleting it goes back to the list; the invoice made from it stays", st == 303 and loc.endswith("/estimates") and mb.get(page)[0] == 404 and "EST-0007" not in mb.get(ipage)[2] and "New cord" in mb.get(ipage)[2], (st, loc))
owner.api("DELETE", R)
st, r = member.api("GET", I)
check("an estimate stays when its repair is deleted", st == 200 and r["item"] == "Philips B5X42A" and "repair" not in r, r)
check("the workshop goes, with its estimates", owner.api("DELETE", W, {"confirm_name": "Estimate Bench"})[0] == 204 and member.api("GET", E)[0] == 404)
outsider.api("DELETE", f"/v1/workshops/{w2['slug']}", {"confirm_name": "Other Estimates"})
print("all estimate checks passed")
