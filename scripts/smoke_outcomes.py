#!/usr/bin/env python3
"""
End-to-end check of how repairs end (outcomes, symptom / cause / fix) and of
logbook entries about earlier work (their date, title and milestones):

  python3 scripts/smoke_outcomes.py

Needs auth, api and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Member, call, check  # noqa: E402

a, visitor = Member("oca"), Member("ocv")
tag = secrets.token_hex(3)
word = f"flyback{tag}"
st, w = a.api("POST", "/v1/workshops", {"name": f"Outcome Bench {tag}", "description": "", "visibility": "public"})
shop = f"/v1/workshops/{w['slug']}"


def add(**body):
    st, r = a.api("POST", f"{shop}/assets", {"kind": "device", "brand": "Sonora", "model": f"TV{tag}", **body})
    assert st == 201, (st, r)
    return r


def log(item, **body):
    return a.api("POST", f"/v1/assets/{item['id']}/log", {"body": "", **body})


def get(item, who=None):
    st, r = (who or a).api("GET", f"/v1/assets/{item['id']}")
    assert st == 200, (st, r)
    return r


# ---- done is not fixed
tv = add(name="Television")
st, r = a.api("PUT", f"/v1/assets/{tv['id']}/outcome", {"outcome": "fixed"})
check("no outcome before the work is over", st == 400 and "Done" in r["message"], (st, r))
st, r = a.api("PUT", f"/v1/assets/{tv['id']}/outcome", {"symptom": "No picture, high whistle"})
check("...its symptom can be written at once", st == 200 and r["symptom"].startswith("No picture") and r["outcome"] == "", (st, r))
st, r = log(tv, body="Gave up for now", status="done")
check("done without saying how", st == 201 and "outcome" not in get(tv), (st, get(tv).get("outcome")))

M = f"/v1/models/sonora/tv{tag}"
st, m = call("GET", API + M)
check("...does not count as fixed", m["repairs"] == 1 and m["fixed"] == 0 and m["not_fixed"] == 0, m)
stats = lambda: call("GET", API + f"/v1/profiles/{a.handle}")[1]["stats"]["repairs_done"]  # noqa: E731
check("...nor on its maker's profile", stats() == 0, stats())
st, r = a.api("GET", f"{shop}/assets?kind=device&outcome=unrecorded")
check("...and is listed as not recorded", st == 200 and [x["id"] for x in r["assets"]] == [tv["id"]] and r["total"] == 1, (st, r.get("total")))

st, r = a.api("PUT", f"/v1/assets/{tv['id']}/outcome", {"outcome": "not_repairable", "reason": f"No spare {word} anywhere", "cause": "Shorted winding"})
check("how it ended, and why", st == 200 and r["reason"].startswith("No spare") and r["symptom"].startswith("No picture"), (st, r))
st, m = call("GET", API + M)
check("...counted as not fixed", m["fixed"] == 0 and m["not_fixed"] == 1, m)
check("everyone who may see it reads it", get(tv, visitor)["outcome"] == "not_repairable" and get(tv, visitor)["cause"] == "Shorted winding")
check("...only its people change it", visitor.api("PUT", f"/v1/assets/{tv['id']}/outcome", {"outcome": "fixed"})[0] == 403)
check("an unknown outcome is refused", a.api("PUT", f"/v1/assets/{tv['id']}/outcome", {"outcome": "exploded"})[0] == 400)

st, r = log(tv, body="A donor set turned up", status="in_repair")
check("taken up again: no outcome any more", "outcome" not in get(tv) and get(tv)["cause"] == "Shorted winding", get(tv).get("outcome"))
st, r = log(tv, title="Alive", body="Donor flyback in, picture steady.", status="done", outcome="fixed")
check("ended and fixed in one entry", st == 201 and get(tv)["outcome"] == "fixed" and get(tv)["status"] == "done", (st, r))
st, m = call("GET", API + M)
check("...now it counts", m["fixed"] == 1 and m["not_fixed"] == 0 and stats() == 1, (m["fixed"], stats()))
a.api("PUT", f"/v1/assets/{tv['id']}/outcome", {"fix": f"Flyback from a donor set ({word})"})
st, r = call("GET", API + f"/v1/search?q={word}")
check("the fix is found by search", [i["id"] for i in r["items"]] == [tv["id"]], r["items"])
st, r = log(add(name="Radio"), body="x", status="testing", outcome="fixed")
check("an entry cannot fix what is not done", st == 400, (st, r))
st, tool = a.api("POST", f"{shop}/assets", {"kind": "tool", "name": "Scope"})
check("tools have no outcome", a.api("PUT", f"/v1/assets/{tool['id']}/outcome", {"fix": "x"})[0] == 400)

# ---- work of another day
amp = add(name="Amplifier", started_on="2019-04-20", tz="Asia/Jakarta", first_entry="Found at a flea market.")
entries = lambda i: call("GET", API + f"/v1/assets/{i['id']}/log")[1]["entries"]  # noqa: E731
check("a repair that began years ago", entries(amp)[0]["worked_at"].startswith("2019-04-20"), entries(amp)[0])
st, e1 = log(amp, title="Recapped", body="All electrolytics replaced.", status="testing", worked_on="2019-06-01", milestone=True)
check("an entry about 2019, with a title, a milestone", st == 201 and e1["title"] == "Recapped" and e1["milestone"] and e1["worked_at"].startswith("2019-06-01"), (st, e1))
check("...written today", not e1["created_at"].startswith("2019"), e1["created_at"])
st, e2 = log(amp, body="Traced the hum.", status="diagnosing", worked_on="2019-05-01")
check("one about earlier work goes before it", [e["id"] for e in entries(amp)][:2] == [e1["id"], e2["id"]], [e["id"] for e in entries(amp)])
check("...and does not take the repair back", get(amp)["status"] == "testing", get(amp)["status"])
st, e3 = log(amp, title="Only a title")
check("a title alone is an entry", st == 201, (st, e3))
check("tomorrow has not been worked yet", log(amp, body="x", worked_on="2099-01-01")[0] == 400)
check("nor the year 1066", log(amp, body="x", worked_on="1066-01-01")[0] == 400)
check("nor no date at all", log(amp, body="x", worked_on="someday")[0] == 400)

st, part = a.api("POST", f"{shop}/assets", {"kind": "part", "name": "Capacitor", "quantity": 10, "price": {"cost": 1000, "currency": "USD"}})
st, e4 = log(amp, body="Two more", worked_on="2019-07-01", parts=[{"part_id": part["id"], "quantity": 2}])
used = get(amp)
check("parts used then are used then, and cost what they cost", used["parts_used"][0]["created_at"].startswith("2019-07-01") and used["parts_cost"]["totals"][0]["amount"] == 200, (used["parts_used"], used["parts_cost"]))
st, r = a.api("PATCH", f"/v1/assets/{amp['id']}/log/{e4['id']}", {"body": "Two more", "worked_on": "2019-08-15", "title": "Spares", "milestone": True})
check("its date, title and milestone can be changed", st == 200 and r["worked_at"].startswith("2019-08-15") and r["title"] == "Spares" and r["milestone"], (st, r))
check("...its parts go along", get(amp)["parts_used"][0]["created_at"].startswith("2019-08-15"))
st, r = a.api("PATCH", f"/v1/assets/{amp['id']}/log/{e4['id']}", {"body": "Two more spares"})
check("...and stay when not mentioned", r["worked_at"].startswith("2019-08-15") and r["title"] == "Spares" and r["milestone"], r)
st, r = a.api("PATCH", f"/v1/assets/{amp['id']}/log/{e2['id']}", {"body": "Traced the hum.", "worked_on": "2019-09-01"})
check("moved after the others, its status is the repair's", get(amp)["status"] == "diagnosing", get(amp)["status"])
st, r = call("GET", API + "/v1/search?type=entries&q=Recapped+electrolytics")
check("search looks at titles too", any(e["id"] == e1["id"] and e["title"] == "Recapped" for e in r["entries"]) or r["has_more"], r["counts"])

st, r = log(amp, body="x" * 19000)
check("a long entry", st == 201, st)
check("...not endless", log(amp, body="x" * 20001)[0] == 400)
st, r = a.api("PUT", f"/v1/assets/{amp['id']}/draft", {"body": "Half done", "title": "Output stage", "worked_on": "2019-10-02", "milestone": True})
d = (get(amp).get("drafts") or [{}])[0]
check("the draft keeps them", d.get("title") == "Output stage" and d.get("worked_on") == "2019-10-02" and d.get("milestone"), d)

print("\nAll outcome checks passed.")
