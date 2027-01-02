#!/usr/bin/env python3
"""
An item goes to another workshop with its history: moved to another one of
one's own, or handed over to someone else. What goes along, what stays with
the old workshop, what is deleted, and who may.
  python3 scripts/smoke_handovers.py
"""
import json
import os
import re
import secrets
import sys
import time

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, count_mails, gone, png, put, unique_email, wait_for_mail  # noqa: E402

giver, mate, taker, other = Member("hgive"), Member("hmate"), Member("htake"), Member("hother")
handle = lambda m: m.api("GET", "/v1/me")[1]["handle"]
tag = secrets.token_hex(4)
WORD = f"zq{tag}"
EUR = lambda n: {"amount": n, "currency": "EUR"}


def shop(who, name, **k):
    st, w = who.api("POST", "/v1/workshops", {"name": f"{name} {tag}", "description": "", "visibility": "public", **k})
    assert st == 201, (st, w)
    return w


def refused(name, got, status, want=""):
    check(f"refused: {name}", got[0] == status and want in got[1].get("message", ""), got)


old, home, new = shop(giver, "Old bench"), shop(giver, "Second bench"), shop(taker, "New bench")
garage = shop(taker, "Garage", fields=["vehicle"])
W = f"/v1/workshops/{old['slug']}"
giver.api("POST", f"{W}/invitations", {"email": mate.email, "role": "member"})
mate.api("POST", f"/v1/invitations/{mate.api('GET', '/v1/invitations')[1]['invitations'][0]['id']}/accept")


def add(**k):
    st, r = giver.api("POST", f"{W}/assets", {"field": "electronics", **k})
    assert st == 201, (st, r)
    return r


PDF = b"%PDF-1.4\n" + b"x" * 400 + b"\n%%EOF"


def document(item, title):
    at = f"/v1/assets/{item['id']}/documents"
    st, up = giver.api("POST", f"{at}/upload", {"content_type": "application/pdf", "size": len(PDF), "name": "manual.pdf"})
    assert st == 200, (st, up)
    put(up["url"], PDF, up.get("headers") or {})
    st, d = giver.api("POST", at, {"title": title, "key": up["key"]})
    assert st == 201, (st, d)
    return d


def photo(item):
    at = f"/v1/assets/{item['id']}/photos"
    data = png(300, 200)
    st, up = giver.api("POST", f"{at}/upload", {"content_type": "image/png", "size": len(data)})
    put(up["url"], data, up.get("headers") or {})
    st, p = giver.api("POST", at, {"key": up["key"]})
    assert st == 201, (st, p)
    return p


def full_item(name):
    """A repair with something of everything hanging on it."""
    tube, cap, knob, used_up = (add(kind="part", name=f"{n} {tag}", quantity=q, part_number=pn, price={"cost": c, "currency": "EUR", "shop": "Secret Supplies"}, location="Drawer 3", notes="secret note")
                                for n, q, pn, c in (("EL84", 10, "EL84M", 100_00), ("Capacitor 47 µF", 20, "", 20_00), ("Knob", 1, "", 3_00), ("Fuse", 5, "", 5_00)))
    meter = add(kind="tool", name=f"Meter {tag}")
    it = add(kind="device", name=name, brand="Grundig", model=f"H{tag}", notes=f"Hums. #h{tag}", first_entry=f"Came in. {WORD}",
             owner={"name": "Mrs Secret", "address": "1 Secret Lane", "contact": "secret@example.com"})
    D = f"/v1/assets/{it['id']}"
    api = lambda m, p, b=None, who=giver, ok=(200, 201, 204): (lambda r: r[1] if r[0] in ok else sys.exit(f"{m} {p}: {r}"))(who.api(m, D + p, b))
    job = api("POST", "/jobs", {"name": "Power supply", "budget": 500_00, "currency": "EUR", "tasks": ["Measure"]})["id"]
    photo(it)
    doc = document(it, "Service manual")
    e = api("POST", "/log", {"body": f"New tubes. {WORD}", "title": "Tubes", "job_id": job, "minutes": 90, "tool_ids": [meter["id"]],
                             "parts": [{"part_id": tube["id"], "quantity": 2, "place": "V1, V2", "removed": "Worn EL84"}], "needed": [{"part_id": knob["id"], "quantity": 3}]})
    api("POST", "/bom", {"lines": [{"part_id": used_up["id"], "quantity": 2}]})
    api("POST", "/bom", {"lines": [{"part_id": cap["id"], "quantity": 6}], "job_id": job})
    st, r = giver.api("POST", f"/v1/assets/{cap['id']}/stock", {"delta": -4, "device_id": it["id"], "job_id": job, "reason": ""})
    assert st in (200, 201), (st, r)
    giver.api("POST", f"/v1/assets/{used_up['id']}/stock", {"delta": -2, "device_id": it["id"], "reason": "blown twice"})
    api("POST", "/costs", {"kind": "outside_work", "description": "Rewound transformer", "vendor": "Winder", "paid_on": "2026-11-02", "amount": 80_00})
    st, rec = giver.api("POST", f"{W}/receipts", {"shop": "Secret Supplies", "bought_on": "2026-11-05", "shipping": 7_00, "currency": "EUR", "asset_id": it["id"], "lines": [{"part_id": tube["id"], "quantity": 1, "cost": 10_00}]})
    assert st == 201, (st, rec)
    st, inv = giver.api("POST", f"{W}/invoices", {"repair": it["id"], "issued_on": "2026-11-09", "customer": {"name": "Mrs Secret"}, "item": name, "currency": "EUR", "lines": [{"kind": "work", "description": "Work", "quantity": "1", "price": 100_00}]})
    assert st == 201, (st, inv)
    api("POST", "/readings", {"name": "Rails", "tool_id": meter["id"], "rows": [{"label": "+5 V", "before": "4.2", "after": "5.0"}], "job_id": job})
    api("POST", "/checklists", {"name": "Safety", "items": [{"text": "Earth"}]})
    api("POST", "/help", {"note": "Where does the hum come from?"})
    other.api("POST", f"{D}/comments", {"body": "Check the ground."})
    other.api("POST", f"{D}/follow")
    mate.api("PUT", f"{D}/draft", {"body": "Half a thought"})
    return {"item": it, "D": D, "job": job, "doc": doc, "entry": e, "tube": tube, "cap": cap, "knob": knob, "fuse": used_up, "meter": meter, "receipt": rec, "invoice": (st, inv)}


get = lambda who, path: who.api("GET", path)[1]
quiet = lambda r: json.dumps(r, ensure_ascii=False).lower()

# ---- handed over to someone else, by @handle ---------------------------------------------------------------
x = full_item(f"Grundig {tag}")
D, it = x["D"], x["item"]
costs_before = get(giver, D)["costs"]["total"]["totals"]
check("it has costs", len(costs_before) == 1 and costs_before[0]["amount"] > 80_00, costs_before)
offer = {"to": f"@{handle(taker)}", "note": "All yours, enjoy.", "documents": True, "costs": False}
refused("someone who may not change it", other.api("POST", f"{D}/handover", offer), 403)
refused("someone who did not add it", mate.api("POST", f"{D}/handover", offer), 403, "admin")
refused("nobody", giver.api("POST", f"{D}/handover", {"to": " "}), 400, "@handle or email")
refused("a handle nobody has", giver.api("POST", f"{D}/handover", {"to": "@nobody-here-x"}), 400, "Nobody")
refused("oneself", giver.api("POST", f"{D}/handover", {"to": handle(giver)}), 400, "That is you")
refused("one's own email", giver.api("POST", f"{D}/handover", {"to": giver.email.upper()}), 400, "That is you")
refused("an address that is none", giver.api("POST", f"{D}/handover", {"to": "a@b"}), 400, "valid email")
refused("a part", giver.api("POST", f"/v1/assets/{x['tube']['id']}/handover", offer), 400, "Parts stay")
st, h = giver.api("POST", f"{D}/handover", offer)
check("offered", st == 201 and handle(taker) in h["to"] and h["documents"] and not h["costs"], (st, h))
refused("to two people at once", giver.api("POST", f"{D}/handover", {"to": f"@{handle(other)}"}), 409, "already")
check("its people see that it is on offer, others do not", get(mate, D)["handover"]["id"] == h["id"] and "handover" not in get(other, D) and "handover" not in get(taker, D))
H = f"/v1/handovers/{h['id']}"
told = [n for n in get(taker, "/v1/notifications?filter=unread")["notifications"] if n["kind"] == "handover.offered"]
check("who it is offered to is told, in the app and by email", len(told) == 1 and told[0]["url"] == f"/handovers/{h['id']}" and it["name"] in told[0]["text"], told)
check("...", it["name"] in wait_for_mail(taker.email, 0, "hand").get("Text", ""))
mine = get(taker, "/v1/handovers")["handovers"]
check("...and has it in their list", [(m["id"], m["item"], m["workshop"], m["by_handle"]) for m in mine] == [(h["id"], it["name"], old["name"], handle(giver))], mine)
refused("someone else looking at the offer", other.api("GET", H), 404)
refused("someone else accepting it", other.api("POST", f"{H}/accept", {"workshop": new["slug"]}), 404)
o = get(taker, H)
check("the offer says what there is", (o["entries"], o["photos"], o["documents"], o["costs"], o["note"]) == (2, 1, 1, False, offer["note"]) and o["cover_url"] and o["url"].endswith(str(it["id"])), o)
ways = {w["slug"]: w.get("refused", "") for w in o["workshops"]}
check("...and where it can go: not where only vehicles are worked on", ways[new["slug"]] == "" and "does not work on electronics" in ways[garage["slug"]], ways)
check("looking at it is having read the notification", not [n for n in get(taker, "/v1/notifications?filter=unread")["notifications"] if n["kind"] == "handover.offered"])
refused("into a workshop of vehicles", taker.api("POST", f"{H}/accept", {"workshop": garage["slug"]}), 400, "does not work on electronics")
refused("into someone else's workshop", taker.api("POST", f"{H}/accept", {"workshop": old["slug"]}), 400, "one of your workshops")

st, r = taker.api("POST", f"{H}/accept", {"workshop": new["slug"]})
check("accepted: it is in the new workshop", st == 200 and r["workshop_slug"] == new["slug"] and r["section"] == "repairs", (st, r))
refused("accepting it twice", taker.api("POST", f"{H}/accept", {"workshop": new["slug"]}), 404)
a = get(taker, D)
check("the new owner has it", a["workshop"]["slug"] == new["slug"] and a["can_edit"] and a["can_delete"] and a["photo_count"] == 1, (a["workshop"], a["can_edit"]))
g = get(giver, D)
check("...the old one only looks", not g["can_edit"] and not g["can_delete"] and "costs" not in g and "documents" not in g, g.get("costs"))
check("the customer stayed behind", a["owner"] == {"name": "", "address": "", "contact": ""} and "secret" not in quiet(a), a["owner"])
log = {e.get("title", ""): e for e in get(taker, f"{D}/log")["entries"]}
check("the whole logbook came along, and says where from", set(log) == {"", "Tubes", "Parts used", "Handed over"}, list(log))
check("...in the words of who gave it", log["Handed over"]["milestone"] and f"@{handle(taker)}" in log["Handed over"]["body"] and old["name"] in log["Handed over"]["body"] and handle(giver) in log["Handed over"]["by"], log["Handed over"])
t = log["Tubes"]
check("parts and tools stay in the logbook by name", [(p["part_name"], p.get("part_number"), p["quantity"], p.get("part_id", 0)) for p in t["parts"]] == [(x["tube"]["name"], "EL84M", 2, 0)]
      and [(u["tool_name"], u["tool_id"]) for u in t["tools"]] == [(x["meter"]["name"], 0)], (t.get("parts"), t.get("tools")))
check("...also parts that were in no entry", sorted((p["part_name"], p["quantity"]) for e in get(taker, f"{D}/log")["entries"] if e.get("title") == "Parts used" for p in e["parts"]) == sorted([(x["cap"]["name"], 4), (x["fuse"]["name"], 2)]), log["Parts used"])
check("...with the job, the hours and its tasks", t["job"]["name"] == "Power supply" and t["minutes"] == 90 and [j["name"] for j in a["jobs"]] == ["Power supply"] and "budget" not in a["jobs"][0], a["jobs"])
check("what it cost stayed behind", a["costs"]["total"] == {"totals": []} or a["costs"]["total"]["totals"] == [], a["costs"])
bom = {b["part_name"]: (b["needed"], b["used"], b["stock"]) for b in a["bom"]}
check("what is still missing is missing here too, as many", bom == {x["cap"]["name"]: (2, 0, 0), x["knob"]["name"]: (3, 0, 0)}, a["bom"])
parts = {p["name"]: p for p in get(taker, f"/v1/workshops/{new['slug']}/assets?kind=part")["assets"]}
check("...as parts of its own, none in stock, without the old one's notes and places", set(parts) == set(bom) and all(p["quantity"] == 0 and not p.get("location") and not p["notes"] for p in parts.values()), parts)
need = [n for n in t.get("needed", [])]
check("...also where the entry says so", [(n["part_name"], n["quantity"]) for n in need] == [(x["knob"]["name"], 3)], t)
r = get(taker, f"{D}/readings")["sheets"][0]
check("readings came along, by the tool's name", r["rows"][0]["after"] == "5.0" and r["tool"]["tool_name"] == x["meter"]["name"] and r["tool"]["tool_id"] == 0, r)
check("checklists, help and the discussion too", a["checklists_total"] == 1 and len(a["help_open"]) == 1 and a["discussion"] >= 1 and a["follow"]["followers"] == 1, a.get("help_open"))
check("the manual came along", [d["title"] for d in a["documents"]] == ["Service manual"])
check("it is found in its new workshop, by everything in it", it["id"] in {e["asset_id"] for e in call("GET", API + f"/v1/workshops/{new['slug']}/logbook")[1]["entries"]}
      and it["id"] not in {e["asset_id"] for e in call("GET", API + f"{W}/logbook")[1]["entries"]} and {i["workshop"]["slug"] for i in call("GET", API + f"/v1/search?q={WORD}")[1]["items"]} <= {new["slug"]})

# the history given stays as it was given
refused("rewriting what was handed over", taker.api("PATCH", f"{D}/log/{t['id']}", {"body": "I did this."}), 403, "before the item was handed over")
check("...the page knows", not t["can_edit"] and t["can_delete"] and not log["Handed over"]["can_edit"], t)
st, e = taker.api("POST", f"{D}/log", {"body": "On my bench now.", "title": "Mine"})
check("...new entries are theirs as always", st == 201 and taker.api("PATCH", f"{D}/log/{e['id']}", {"body": "On my bench."})[0] == 200)
check("...an old one can still be taken out", taker.api("DELETE", f"{D}/log/{log['Parts used']['id']}")[0] == 204)

# the old workshop's books
mv = get(giver, f"/v1/assets/{x['tube']['id']}/stock")["stock"]
check("the old stock stays used, by the item's name", get(giver, f"/v1/assets/{x['tube']['id']}")["quantity"] == 9 and any(it["name"] in m["reason"] and m["delta"] == -2 for m in mv) and not any(m.get("device_id") or m.get("device") for m in mv), mv)
check("...reasons are kept", any(m["reason"] == f"blown twice (used on {it['name']})" for m in get(giver, f"/v1/assets/{x['fuse']['id']}/stock")["stock"]))
check("its receipt and invoice stay", giver.api("GET", f"{W}/receipts/{x['receipt']['id']}")[0] == 200 and "for" not in get(giver, f"{W}/receipts/{x['receipt']['id']}")
      and [i["item"] for i in get(giver, f"{W}/invoices")["invoices"]] == [it["name"]], get(giver, f"{W}/invoices"))
un = get(mate, f"{W}/unfinished")
check("notes not posted went back to their writer, without an item", any("Half a thought" in q["body"] for q in un["quick_logs"]), un)
hist = get(mate, f"{W}/handovers")["handovers"]
check("its people see where it went", [(q["item"], q["status"], q["to_workshop"], q["url"]) for q in hist] == [(it["name"], "accepted", new["name"], f"/w/{new['slug']}/repairs/{it['id']}")] and get(mate, W)["handed_over_count"] == 1, hist)
refused("visitors looking at that list", other.api("GET", f"{W}/handovers"), 403)
ok = [n for n in get(giver, "/v1/notifications?filter=unread")["notifications"] if n["kind"] == "handover.accepted"]
check("who gave it hears that it was accepted", len(ok) == 1 and ok[0]["url"] == f"/w/{old['slug']}/handed-over", ok)
taker.api("PATCH", f"/v1/workshops/{new['slug']}", {"visibility": "private"})
hist = get(mate, f"{W}/handovers")["handovers"]
check("a private workshop is not named to them", "to_workshop" not in hist[0] and "url" not in hist[0] and new["name"] not in quiet(hist), hist)
taker.api("PATCH", f"/v1/workshops/{new['slug']}", {"visibility": "public"})

# ---- with its costs, without the manual; a part of the same name; to an email address nobody has yet ------------
y = full_item(f"Saba {tag}")
D2 = y["D"]
want = get(giver, D2)["costs"]["total"]["totals"]
email = unique_email("hlate")
sent = count_mails(email)
st, h = giver.api("POST", f"{D2}/handover", {"to": email, "documents": False, "costs": True, "note": "For the collection"})
check("offered to an email address", st == 201 and h["to"] == email, (st, h))
check("...only who may hand it over sees which", get(mate, D2)["handover"]["to"] == "someone by email" and get(giver, D2)["handover"]["to"] == email)
body = wait_for_mail(email, sent, "handed over").get("Text", "")
check("...the email says what, by whom, and how to accept", y["item"]["name"] in body and f"@{handle(giver)}" in body and "For the collection" in body and f"/handovers/{h['id']}" in body, body)
late = Member("hlate", email=email)
mine = shop(late, "Late bench")
st, same = late.api("POST", f"/v1/workshops/{mine['slug']}/assets", {"kind": "part", "name": y["knob"]["name"].upper(), "quantity": 1})
check("whoever signs up with it finds the offer", [m["id"] for m in get(late, "/v1/handovers")["handovers"]] == [h["id"]])
st, r = late.api("POST", f"/v1/handovers/{h['id']}/accept", {"workshop": mine["slug"], "people_only": True})
b = get(late, D2)
check("accepted, only for its people", st == 200 and b["people_only"] is True and call("GET", API + D2)[0] == 404, (st, r))
check("what it cost came along, to the cent", b["costs"]["total"]["totals"] == want and b["jobs"][0]["budget"] == EUR(500_00), (b["costs"], want))
check("...with no word of the shops' parts being secret", "drawer" not in quiet(b) and "mrs secret" not in quiet(b))
check("without the manual, and its file is gone", b["documents"] == [] and gone(y["doc"]["url"]), b["documents"])
check("a part it knows already is used, not doubled", {l["part_id"] for l in b["bom"] if l["part_name"].upper() == y["knob"]["name"].upper()} == {same["id"]}, b["bom"])
hist = get(giver, f"{W}/handovers")["handovers"][0]
check("the old workshop is told who, not where", handle(late) in hist["to"] and "url" not in hist, hist)

# ---- moved to one's own other workshop --------------------------------------------------------------------------
z = full_item(f"Revox {tag}")
D3 = z["D"]
want = get(giver, D3)["costs"]["total"]["totals"]
giver.api("PUT", f"{D3}/draft", {"body": "My own half thought"})
p = get(giver, f"{D3}/handover")
check("one's other workshops to choose from", home["slug"] in [w["slug"] for w in p["workshops"]] and old["slug"] not in [w["slug"] for w in p["workshops"]] and p["documents"] == 1 and p["costs"] and p["owner"] and p["offer"] is None, p)
refused("into a workshop one is not in", giver.api("POST", f"{D3}/move", {"workshop": new["slug"]}), 400, "one of your workshops")
refused("to where it is", giver.api("POST", f"{D3}/move", {"workshop": old["slug"]}), 400, "already")
refused("by someone who did not add it", mate.api("POST", f"{D3}/move", {"workshop": home["slug"]}), 403)
st, h3 = giver.api("POST", f"{D3}/handover", {"to": f"@{handle(taker)}"})
st, r = giver.api("POST", f"{D3}/move", {"workshop": home["slug"]})
c = get(giver, D3)
check("moved at once", st == 200 and c["workshop"]["slug"] == home["slug"] and c["can_edit"], (st, r))
check("...with the customer, the costs, the manual and one's own draft", c["owner"]["name"] == "Mrs Secret" and c["costs"]["total"]["totals"] == want and len(c["documents"]) == 1 and [d["body"] for d in c["drafts"]] == ["My own half thought"], c.get("drafts"))
check("...its entries are not locked", all(e["can_edit"] for e in get(giver, f"{D3}/log")["entries"]) and "Handed over" not in {e.get("title") for e in get(giver, f"{D3}/log")["entries"]})
check("an offer that was out is taken back", taker.api("GET", f"/v1/handovers/{h3['id']}")[0] == 404 and not [n for n in get(taker, "/v1/notifications?filter=all")["notifications"] if n["url"] == f"/handovers/{h3['id']}"])

# ---- a tool ----------------------------------------------------------------------------------------------------------
user = add(kind="device", name=f"Amp {tag}")
M = f"/v1/assets/{x['meter']['id']}"
giver.api("POST", f"/v1/assets/{user['id']}/log", {"body": "Measured.", "tool_ids": [x["meter"]["id"]]})
st, r = giver.api("POST", f"{M}/move", {"workshop": home["slug"]})
e = get(giver, f"/v1/assets/{user['id']}/log")["entries"][0]
check("a tool moves with its units; where it was used it stays by name", st == 200 and get(giver, M)["unit_count"] == 1 and e["tools"] == [{"tool_id": 0, "tool_name": x["meter"]["name"]}] and get(giver, M)["used_in_total"] == 0, e.get("tools"))

# ---- declined, taken back, blocked, gone ----------------------------------------------------------------------------------
v = add(kind="project", name=f"Clock {tag}")
V = f"/v1/assets/{v['id']}"
st, h = giver.api("POST", f"{V}/handover", {"to": taker.email})
check("an email of someone here: told the same way", [m["id"] for m in get(taker, "/v1/handovers")["handovers"]] == [h["id"]], h)
check("declined", taker.api("POST", f"/v1/handovers/{h['id']}/decline")[0] == 204 and "handover" not in get(giver, V) and get(giver, V)["workshop"]["slug"] == old["slug"])
check("...and heard", [n["url"] for n in get(giver, "/v1/notifications?filter=unread")["notifications"] if n["kind"] == "handover.declined"] == [f"/w/{old['slug']}/projects/{v['id']}"])
st, h = giver.api("POST", f"{V}/handover", {"to": f"@{handle(taker)}"})
check("taken back", giver.api("DELETE", f"{V}/handover")[0] == 204 and taker.api("POST", f"/v1/handovers/{h['id']}/accept", {"workshop": new["slug"]})[0] == 404 and get(taker, "/v1/handovers")["handovers"] == [])
st, h = giver.api("POST", f"{V}/handover", {"to": f"@{handle(taker)}"})
giver.api("DELETE", V)
check("deleted while on offer: nothing to accept", taker.api("GET", f"/v1/handovers/{h['id']}")[0] == 404 and get(taker, "/v1/handovers")["handovers"] == [])
# someone who is not in the workshop any more cannot give away what is its
st, mine2 = mate.api("POST", f"{W}/assets", {"kind": "device", "field": "electronics", "name": f"Mate's radio {tag}"})
st, h = mate.api("POST", f"/v1/assets/{mine2['id']}/handover", {"to": f"@{handle(taker)}"})
check("a member hands over what they added", st == 201 and taker.api("GET", f"/v1/handovers/{h['id']}")[0] == 200)
uid = next(m["user_id"] for m in get(giver, f"{W}/members")["members"] if m["handle"] == handle(mate))
giver.api("DELETE", f"{W}/members/{uid}")
check("...not once they have left", taker.api("POST", f"/v1/handovers/{h['id']}/accept", {"workshop": new["slug"]})[0] == 404 and get(taker, "/v1/handovers")["handovers"] == [])

# ---- vehicles only go where vehicles are worked on -----------------------------------------------------------------------------
both = shop(giver, "Both", fields=["electronics", "vehicle"])
st, car = giver.api("POST", f"/v1/workshops/{both['slug']}/assets", {"kind": "device", "field": "vehicle", "vehicle_type": "car", "name": f"Beetle {tag}"})
refused("a vehicle into an electronics workshop", giver.api("POST", f"/v1/assets/{car['id']}/move", {"workshop": home["slug"]}), 400, "does not work on vehicles")
st, h = giver.api("POST", f"/v1/assets/{car['id']}/handover", {"to": f"@{handle(taker)}"})
o = get(taker, f"/v1/handovers/{h['id']}")
ways = {w["slug"]: w.get("refused", "") for w in o["workshops"]}
check("the offer is marked a vehicle, and only the garage can take it", o["field"] == "vehicle" and ways[garage["slug"]] == "" and "does not work on vehicles" in ways[new["slug"]], o)
st, r = taker.api("POST", f"/v1/handovers/{h['id']}/accept", {"workshop": garage["slug"]})
check("...it does, and stays a vehicle", st == 200 and get(taker, f"/v1/assets/{car['id']}")["field"] == "vehicle", (st, r))
st, jack = giver.api("POST", f"/v1/workshops/{both['slug']}/assets", {"kind": "tool", "field": "both", "name": f"Lamp {tag}"})
giver.api("POST", f"/v1/assets/{jack['id']}/move", {"workshop": home["slug"]})
check("a tool for both is for electronics in an electronics workshop", get(giver, f"/v1/assets/{jack['id']}")["field"] == "electronics")

# ---- on the site ---------------------------------------------------------------------------------------------------------------
site, theirs, anon = Browser(), Browser(), Browser()
site.login(giver)
theirs.login(taker)
new_at = f"/w/{new['slug']}/repairs/{it['id']}"
for p in ("", "/story", f"/log/{t['id']}", "?tab=readings"):
    st, loc, _ = anon.get(f"/w/{old['slug']}/repairs/{it['id']}{p}")
    check(f"web: its old address leads to the new one ({p or 'its page'})", st == 302 and loc.endswith(new_at + p), (st, loc))
giver.api("PATCH", W, {"visibility": "private"})
st, loc, _ = anon.get(f"/w/{old['slug']}/repairs/{it['id']}")
check("web: ...also when the old workshop is closed to them (a printed label)", st == 302 and loc.endswith(new_at), (st, loc))
check("web: ...what they may not see is not found", anon.get(f"/w/{old['slug']}/repairs/{user['id']}")[0] == 404 and anon.get(f"/w/{new['slug']}/repairs/{user['id']}")[0] == 404)
st, _, html = theirs.get(new_at)
check("web: the item, with tools and parts by name and what cannot be changed", st == 200 and x["meter"]["name"] in html and x["tube"]["name"] in html and "Came with the handover" in html and f"/tools/{x['meter']['id']}" not in html, st)
last = add(kind="device", name=f"Last radio {tag}")
at = f"/w/{old['slug']}/repairs/{last['id']}"
st, _, html = site.get(f"{at}/hand-over")
check("web: the page to move it or hand it over", st == 200 and "Goes along" in html and home["name"] in html and f"{at}/export" in html, st)
check("web: ...only for who may", theirs.get(f"{at}/hand-over")[0] == 404)
st, _, html = site.post(f"{at}/hand-over?/offer", to="@nobody-here-x", note="Keep this text")
check("web: a mistake is said, what was typed stays", st in (200, 400) and "Nobody has that handle." in html and "Keep this text" in html, st)
st, loc, _ = site.post(f"{at}/hand-over?/offer", to=f"@{handle(taker)}", note="Enjoy", documents="1")
html = site.get(f"{at}/hand-over")[2]
check("web: offered", st == 303 and f"@{handle(taker)}" in html and "Take the offer back" in html, (st, loc))
check("web: the item says so", "Offered to" in site.get(at)[2] and "On offer" in site.get(f"/w/{old['slug']}/handed-over")[2])
hid = get(taker, "/v1/handovers")["handovers"][0]["id"]
html = theirs.get("/workshops")[2]
check("web: it is with their workshops", "Handed over to you" in html and f"/handovers/{hid}" in html)
st, _, html = theirs.get(f"/handovers/{hid}")
check("web: what it is, and where it can go", st == 200 and last["name"] in html and new["name"] in html and "does not work on electronics" in html and "Enjoy" in html, st)
check("web: signed out: sign in first", anon.get(f"/handovers/{hid}")[:2][0] == 303 and "/login?next=" in anon.get(f"/handovers/{hid}")[1])
st, _, html = site.get(f"/handovers/{hid}")
check("web: someone else is told that it is not open to them", st == 200 and "This offer is not open" in html and last["name"] not in html, st)
st, loc, _ = theirs.post(f"/handovers/{hid}?/accept", workshop=new["slug"], people_only="0")
check("web: accepted, and there", st == 303 and loc.endswith(f"/w/{new['slug']}/repairs/{last['id']}") and theirs.get(f"/w/{new['slug']}/repairs/{last['id']}")[0] == 200, (st, loc))
html = site.get(f"/w/{old['slug']}/handed-over")[2]
check("web: the old workshop's list", last["name"] in html and "Accepted by" in html and new["name"] in html)
one = add(kind="project", name=f"Lamp {tag}")
at = f"/w/{old['slug']}/projects/{one['id']}"
st, loc, _ = site.post(f"{at}/hand-over?/move", workshop=home["slug"], people_only="1", documents="1", costs="1", owner="1")
check("web: moved, and only for its people there", st == 303 and loc.endswith(f"/w/{home['slug']}/projects/{one['id']}") and get(giver, f"/v1/assets/{one['id']}").get("people_only") is True, (st, loc))

print("\nAll handover checks passed.")
