"""Jobs inside a repair or project, hours, and every cost: what members see,
what visitors see, and that the totals are the money spent.
Run with the dev stack up: python scripts/smoke_jobs.py"""
import json
import secrets

from testkit import API, Browser, Member, call, check

owner, stranger = Member("jobs"), Member("jobsview")
st, w = owner.api("POST", "/v1/workshops", {"name": "Jobs bench", "visibility": "public"})
slug, W = w["slug"], f"/v1/workshops/{w['slug']}"
check("a new workshop shows its hours", w.get("show_hours") is True, w)
WORD = "zq" + secrets.token_hex(4)  # a word nobody else has, for the search


def add(**kw):
    st, r = owner.api("POST", W + "/assets", {"field": "electronics", **kw})
    assert st == 201, (st, r)
    return r


def refused(name, path, body, method="POST", want="", status=400):
    st, r = owner.api(method, path, body)
    check(f"refused: {name}", st == status and want in r.get("message", ""), (st, r))


amp = add(kind="device", name="Receiver SX-780", brand="Pioneer", model="SX-780")
D = f"/v1/assets/{amp['id']}"
item = lambda who=owner: who.api("GET", D)[1]
d = item()
check("an item without jobs is as before", d["jobs_total"] == 0 and d["jobs"] == [] and d["minutes"] == 0 and d["costs"]["total"]["totals"] == [], d.get("costs"))

b = Browser()
b.login(owner)
page = f"/w/{slug}/repairs/{amp['id']}"
html = b.get(page + "?tab=jobs")[2]
check("its page offers the first job, a list to start from and a checklist", all(x in html for x in ("Start from a list", "Add a job", "Ready checklists")))
check("...and how long an entry took", 'name="spent_hours"' in b.get(page)[2])
html = Browser().get(page)[2]
check("a visitor is not shown an empty Jobs tab", "tab=jobs" not in html and "Logbook" in html)

# --- a list to start from ---------------------------------------------------------------------
st, r = call("GET", API + "/v1/job-templates?field=electronics&kind=device")
names = [t["id"] for t in r["templates"]]
check("lists to start from are for the field and the kind", st == 200 and "audio-restoration" in names and "electronics-build" not in names
      and all(t["field"] == "electronics" and "device" in t["kinds"] for t in r["templates"]), names)
refused("a list for projects on a repair", D + "/jobs/template", {"template": "electronics-build"}, want="this kind of item")
st, r = owner.api("POST", D + "/jobs/template", {"template": "audio-restoration", "jobs": [0, 1, 7]})
check("three jobs of a list are added", st == 201 and len(r["ids"]) == 3, (st, r))
refused("the same ones again", D + "/jobs/template", {"template": "audio-restoration", "jobs": [0, 1]}, want="not on this item yet")
jobs = lambda who=owner: {j["name"]: j for j in item(who)["jobs"]}
check("...with their tasks, to do", jobs()["Power supply"]["status"] == "todo" and len(jobs()["Power supply"]["tasks"]) == 4, jobs())

# --- jobs of one's own -------------------------------------------------------------------------
st, r = owner.api("POST", D + "/jobs", {"name": f" Cabinet   {WORD} ", "note": "Walnut veneer", "budget": 50_000, "currency": "USD", "tasks": ["Strip", "", "Oil"]})
check("a job with a note, a budget and tasks", st == 201, (st, r))
cab = jobs()[f"Cabinet {WORD}"]
check("...tidied", [t["text"] for t in cab["tasks"]] == ["Strip", "Oil"] and cab["budget"] == {"amount": 50_000, "currency": "USD"}, cab)
check("the first budget chose the workshop's currency", owner.api("GET", W)[1]["currency"] == "USD")
refused("a job without a name", D + "/jobs", {"name": "  "}, want="name")
refused("a status that is not one", D + "/jobs", {"name": "x", "status": "paused"}, want="status")
part = add(kind="part", name="Relay 24 V", quantity=10, price={"cost": 5000, "shop": "Secret Supplies"})
refused("jobs on a part", f"/v1/assets/{part['id']}/jobs", {"name": "x"}, want="Only repairs and projects")
power = jobs()["Power supply"]
J = f"{D}/jobs/{power['id']}"
t0 = power["tasks"][0]
st, _ = owner.api("PATCH", f"{J}/tasks/{t0['id']}", {"done": True})
p = jobs()["Power supply"]
check("the first task ticked starts the job", st == 204 and p["tasks"][0]["done"] and p["status"] == "in_progress", p)
owner.api("PATCH", f"{J}/tasks/{t0['id']}", {"text": "Measure the big filter capacitors"})
check("a task is reworded and stays done", jobs()["Power supply"]["tasks"][0] == {**t0, "text": "Measure the big filter capacitors", "done": True}, jobs()["Power supply"]["tasks"])
st, r = owner.api("POST", J + "/tasks", {"text": "Fit a fuse\n\nFit a cord"})
check("several tasks at once, one per line", st == 201 and len(r["ids"]) == 2, r)
ids = [t["id"] for t in jobs()["Power supply"]["tasks"]]
st, _ = owner.api("PUT", J + "/tasks/order", {"ids": ids[::-1]})
check("tasks are put in another order", st == 204 and [t["id"] for t in jobs()["Power supply"]["tasks"]] == ids[::-1])
refused("an order that leaves one out", J + "/tasks/order", {"ids": ids[1:]}, "PUT", "changed meanwhile", 409)
owner.api("DELETE", f"{J}/tasks/{ids[-1]}")
check("a task is removed", ids[-1] not in [t["id"] for t in jobs()["Power supply"]["tasks"]])
order = [j["id"] for j in item()["jobs"]]
st, _ = owner.api("PUT", D + "/jobs/order", {"ids": order[1:] + order[:1]})
check("jobs are put in another order", st == 204 and [j["id"] for j in item()["jobs"]] == order[1:] + order[:1])

# --- entries: the job, the hours, done with it --------------------------------------------------
st, e = owner.api("POST", D + "/log", {"body": "New capacitors in.", "job_id": power["id"], "minutes": 150, "parts": [{"part_id": part["id"], "quantity": 2}]})
check("an entry for a job, with its hours", st == 201 and e["job"]["id"] == power["id"] and e["minutes"] == 150, (st, e))
st, e2 = owner.api("POST", D + "/log", {"finished_job": True, "job_id": cab["id"], "worked_on": "2026-11-03"})
c = jobs()[f"Cabinet {WORD}"]
check("an entry finishes a job, on the day of the work", st == 201 and c["status"] == "done" and c["done_at"].startswith("2026-11-03"), (st, e2, c))
d = item()
check("1 of 4 jobs done, 2.5 hours in all", (d["jobs_done"], d["jobs_total"], d["minutes"]) == (1, 4, 150) and jobs()["Power supply"]["minutes"] == 150 and jobs()["Power supply"]["entries"] == 1, d)
owner.api("PATCH", f"{D}/jobs/{jobs()['As found']['id']}", {"status": "not_needed"})
check("what is not needed is not counted", (item()["jobs_done"], item()["jobs_total"]) == (1, 3))
st, r = owner.api("GET", f"{W}/assets?kind=device")
check("the list of repairs says so too", (r["assets"][0]["jobs_done"], r["assets"][0]["jobs_total"]) == (1, 3), r["assets"][0])
st, r = owner.api("GET", f"{D}/log?job={power['id']}")
check("the logbook of one job", st == 200 and [x["id"] for x in r["entries"]] == [e["id"]] and r["total"] == 1 and r["entries"][0]["job"]["name"] == "Power supply", r)
owner.api("PATCH", f"{D}/log/{e2['id']}", {"body": "Oiled.", "job_id": cab["id"], "finished_job": False})
check("an entry that no longer finishes it opens the job again", jobs()[f"Cabinet {WORD}"]["status"] == "in_progress")
owner.api("PATCH", f"{D}/log/{e2['id']}", {"body": "Oiled twice."})
got = owner.api("GET", f"{D}/log/{e2['id']}")[1]["entry"]
check("editing the text leaves the job alone", got["job"]["id"] == cab["id"], got)
radio = add(kind="device", name="Another radio")
refused("another item's job", f"/v1/assets/{radio['id']}/log", {"body": "x", "job_id": power["id"]}, want="this item's jobs")
refused("more hours than there are", D + "/log", {"body": "x", "minutes": 60_001}, want="hours")
st, r = owner.api("PUT", D + "/draft", {"body": "Half written", "job_id": power["id"], "minutes": 45})
dr = item()["drafts"][0]
check("a draft keeps the job and the hours", st == 200 and dr["job_id"] == power["id"] and dr["minutes"] == 45, dr)
owner.api("DELETE", f"/v1/drafts/{dr['id']}")

# --- parts needed, per job -----------------------------------------------------------------------
st, r = owner.api("POST", D + "/bom", {"job_id": power["id"], "lines": [{"part_id": part["id"], "quantity": 3}]})
st, r = owner.api("POST", D + "/bom", {"job_id": cab["id"], "lines": [{"part_id": part["id"], "quantity": 9}]})
line = lambda job: next((l for l in item()["bom"] if l.get("job_id", 0) == job), None)
check("a part needed for two jobs is on two lines, used where it was used", st == 200 and (line(power["id"])["used"], line(cab["id"])["used"]) == (2, 0), item()["bom"])
# 8 left: the first line takes 1, the second 7 of its 9
check("the stock is not counted twice", sorted(l["missing"] for l in item()["bom"]) == [0, 2], item()["bom"])
shop = owner.api("GET", W + "/shopping")[1]["items"]
check("the shopping list adds them up", shop[0]["needed"] == 10 and shop[0]["to_buy"] == 2 and len(shop[0]["for"]) == 1, shop)
owner.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -1, "device_id": amp["id"], "job_id": cab["id"]})
check("taken from the stock for a job", line(cab["id"])["used"] == 1 and line(power["id"])["used"] == 2, item()["bom"])
owner.api("POST", f"/v1/assets/{part['id']}/stock", {"delta": -1, "device_id": amp["id"]})
check("taken for the item only: it fills what is still short", line(power["id"])["used"] == 3, item()["bom"])
st, n = owner.api("POST", D + "/log", {"body": "Needs one more", "job_id": power["id"], "needed": [{"part_id": part["id"], "quantity": 2}]})
check("an entry's parts needed go to its job", line(power["id"])["needed"] == 5, item()["bom"])
owner.api("PATCH", f"{D}/log/{n['id']}", {"body": "Needs one more", "job_id": cab["id"]})
check("...and move with it", (line(power["id"])["needed"], line(cab["id"])["needed"]) == (3, 11), item()["bom"])
refused("a line moved onto another", f"{D}/bom/{line(power['id'])['id']}", {"job_id": cab["id"]}, "PATCH", "already", 409)

# --- costs -----------------------------------------------------------------------------------------
refused("a cost of no kind", D + "/costs", {"description": "x", "paid_on": "2026-12-01", "amount": 1}, want="kind")
refused("a cost still to come", D + "/costs", {"kind": "other", "description": "x", "paid_on": "2099-12-01", "amount": 1}, want="future")
cost = lambda **kw: owner.api("POST", D + "/costs", {"paid_on": "2026-12-01", **kw})
st, plating = cost(kind="outside_work", description="Faceplate engraving", vendor="Secret Engraver", amount=120_00, job_id=cab["id"])
check("outside work is added", st == 201, plating)
cost(kind="item", description="Bought at the flea market", amount=80_00)
cost(kind="shipping", description="Customs", amount=30_00, currency="EUR")
cost(kind="money_back", description="Sold the spare knobs", amount=15_00)
st, rec = owner.api("POST", W + "/receipts", {"shop": "Secret Supplies", "bought_on": "2026-12-05", "shipping": 9_50, "asset_id": amp["id"],
                                             "lines": [{"part_id": part["id"], "quantity": 10, "cost": 50_00}]})
check("a receipt says which item it was for", st == 201 and rec["for"]["id"] == amp["id"], rec)
k = item()["costs"]
spent = {t["currency"]: t["amount"] for t in k["total"]["totals"]}
# 4 relays of 5.00, 120, 80, 9.50 shipping, 15 back; 30 in euros
check("the total is the money spent, per currency", spent == {"USD": 20_00 + 120_00 + 80_00 + 9_50 - 15_00, "EUR": 30_00}, k)
check("...by kind, in order", [x["kind"] for x in k["kinds"]] == ["stock", "outside_work", "shipping", "item", "money_back"], k["kinds"])
kinds = {}
for x in k["kinds"]:
    for t in x["total"]["totals"]:
        kinds[t["currency"]] = kinds.get(t["currency"], 0) + t["amount"]
parts_of = [j["cost"] for j in item()["jobs"]] + [k["no_job"]]
byjob = {}
for s in parts_of:
    for t in s["totals"]:
        byjob[t["currency"]] = byjob.get(t["currency"], 0) + t["amount"]
check("the kinds add up to it, and so do the jobs", kinds == spent and byjob == spent, (kinds, byjob, spent))
check("the cabinet: one relay and the engraving", jobs()[f"Cabinet {WORD}"]["cost"]["totals"] == [{"amount": 125_00, "currency": "USD"}], jobs()[f"Cabinet {WORD}"]["cost"])
check("the receipt is listed with its shipping", k["receipts"][0]["id"] == rec["id"] and k["receipts"][0]["shipping"]["amount"] == 9_50, k["receipts"])
st, _ = owner.api("PUT", f"{D}/costs/{plating['id']}", {"kind": "outside_work", "description": "Faceplate engraving", "vendor": "Secret Engraver", "paid_on": "2026-12-02", "amount": 100_00})
l = next(x for x in item()["costs"]["lines"] if x["id"] == plating["id"])
check("a cost is corrected, and taken off its job", st == 204 and l["cost"]["amount"] == 100_00 and "job_id" not in l and l["paid_on"] == "2026-12-02", l)
st, _ = owner.api("PUT", D + "/budget", {"budget": 500_00})
check("the item has a budget, in the workshop's currency", st == 204 and item()["costs"]["budget"] == {"amount": 500_00, "currency": "USD"}, item()["costs"].get("budget"))
owner.api("PUT", D + "/budget", {"budget": None})
check("...and none again", "budget" not in item()["costs"])
owner.api("PATCH", f"{D}/jobs/{cab['id']}", {"budget": None})
check("a job's budget is taken off, the rest stays", "budget" not in jobs()[f"Cabinet {WORD}"] and jobs()[f"Cabinet {WORD}"]["note"] == "Walnut veneer")
st, r = owner.api("PUT", f"{W}/receipts/{rec['id']}", {"shop": "Secret Supplies", "bought_on": "2026-12-05", "shipping": 9_50, "lines": [{"part_id": part["id"], "quantity": 10, "cost": 50_00}]})
check("a receipt is for no item any more", st == 200 and "for" not in r and item()["costs"]["receipts"] == [], r)

# --- what visitors see ------------------------------------------------------------------------------
v = item(stranger)
text = json.dumps(v)
check("visitors see jobs, tasks and hours", v["jobs_total"] == 3 and v["minutes"] == 150 and len(next(j for j in v["jobs"] if j["name"] == "Power supply")["tasks"]) == 5, v["jobs"])
check("...never costs, budgets, shops or who was paid", not any(x in text for x in ("Secret", '"costs"', '"cost"', '"budget"', "flea market", '"bom"')), text[:400])
check("...nor change anything", all(stranger.api(m, D + p, b)[0] == 403 for m, p, b in (
    ("POST", "/jobs", {"name": "x"}), ("PATCH", f"/jobs/{cab['id']}", {"name": "x"}), ("DELETE", f"/jobs/{cab['id']}", None), ("PATCH", f"/jobs/{power['id']}/tasks/{ids[1]}", {"done": True}),
    ("POST", "/costs", {"kind": "other"}), ("DELETE", f"/costs/{plating['id']}", None), ("PUT", "/budget", {"budget": 1}))))
owner.api("PATCH", W, {"show_hours": False})
v = item(stranger)
check("hours are hidden when the workshop says so", "minutes" not in v and '"minutes"' not in json.dumps(v) and item()["minutes"] == 150, v.get("minutes"))
st, r = stranger.api("GET", f"{D}/log/{e['id']}")
check("...on the entry too", r["entry"].get("minutes") is None and r["entry"]["job"]["name"] == "Power supply", r["entry"])
st, r = call("GET", f"{API}/v1/search?type=entries&q={WORD}")
check("an entry is found by its job's name", st == 200 and e2["id"] in [x["id"] for x in r["entries"]], r)

# --- a job removed ------------------------------------------------------------------------------------
before = {t["currency"]: t["amount"] for t in item()["costs"]["total"]["totals"]}
st, _ = owner.api("DELETE", f"{D}/jobs/{cab['id']}")
d = item()
after = {t["currency"]: t["amount"] for t in d["costs"]["total"]["totals"]}
check("a job goes; its entries, parts needed and costs stay", st == 204 and after == before and d["log_total"] == 4 and line(0)["needed"] == 11, (after, before, d["bom"]))
got = next(x for x in d["log"] if x["id"] == e2["id"])
check("...in no job", "job" not in got, got)
st, _ = owner.api("DELETE", D)
check("the item goes with its jobs and costs", st == 204 and owner.api("GET", D)[0] == 404)
print("All good.")
