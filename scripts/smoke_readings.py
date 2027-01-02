"""Readings (what was measured, before and after) and checklists: what members
change, what visitors see, and what a finished checklist writes.
Run with the dev stack up: python scripts/smoke_readings.py"""
import secrets

from testkit import API, Member, call, check

owner, stranger = Member("readings"), Member("readview")
st, w = owner.api("POST", "/v1/workshops", {"name": "Readings bench", "visibility": "public"})
slug, W = w["slug"], f"/v1/workshops/{w['slug']}"
WORD = "zq" + secrets.token_hex(4)  # a word nobody else has, for the search


def add(**kw):
    st, r = owner.api("POST", W + "/assets", {"field": "electronics", **kw})
    assert st == 201, (st, r)
    return r


def refused(name, path, body, method="POST", want="", status=400, who=owner):
    st, r = who.api(method, path, body)
    check(f"refused: {name}", st == status and want in r.get("message", ""), (st, r))


amp = add(kind="device", name="Receiver SX-780")
meter = add(kind="tool", name="Fluke 87V")
part = add(kind="part", name="Relay 24 V")
D, T = f"/v1/assets/{amp['id']}", f"/v1/assets/{meter['id']}"
sheets = lambda who=owner, at=D: who.api("GET", at + "/readings")[1]["sheets"]
lists = lambda who=owner: who.api("GET", D + "/checklists")[1]["checklists"]
item = lambda who=owner: who.api("GET", D)[1]
check("an item without readings is as before", sheets() == [] and lists() == [] and "readings_total" not in item())
st, job = owner.api("POST", D + "/jobs", {"name": "Power supply"})

# --- readings: starting a sheet -----------------------------------------------------------------
st, r = owner.api("GET", D + "/readings/start")
ids = [t["id"] for t in r["templates"]]
check("ready sheets are for the field and the kind", st == 200 and "supply-rails" in ids and "tube-voltages" in ids and r["own"] == []
      and all(t["field"] == "electronics" and "device" in t["kinds"] for t in r["templates"]), ids)
st, r = owner.api("POST", D + "/readings", {"template": "tube-voltages", "places": ["V1", "V4"], "job_id": job["id"], "tool_id": meter["id"]})
tubes = sheets()[0]
check("a ready sheet, for this item's own tubes", st == 201 and tubes["id"] == r["id"] and tubes["name"] == "Tube voltages" and len(tubes["rows"]) == 10
      and [x["place"] for x in tubes["rows"]] == ["V1"] * 5 + ["V4"] * 5, (st, r, tubes))
check("...with its job and what it was measured with", tubes["job"] == {"id": job["id"], "name": "Power supply"} and tubes["tool"]["tool_name"] == "Fluke 87V", tubes)
refused("a ready sheet there is none of", D + "/readings", {"template": "compression"}, want="this kind of item")

rows = [{"place": "", "label": " +5 V  rail ", "unit": "V", "min": 4.75, "max": 5.25, "before": "4,2", "after": "5.02", "reference": "Service manual, p. 12"},
        {"label": "-12 V rail", "unit": "V", "min": -12.6, "max": -11.4, "before": "OL"},
        {"label": "Ripple", "unit": "mV", "max": 50, "before": "220", "after": "61"}]
st, r = owner.api("POST", D + "/readings", {"name": "Rails", "rows": rows, "before_on": "2026-11-03"})
rails = sheets()[1]
line = {x["label"]: x for x in rails["rows"]}
check("a sheet of one's own", st == 201 and list(line) == ["+5 V rail", "-12 V rail", "Ripple"] and rails["before_on"] == "2026-11-03" and rails["after_on"], rails)
check("each value is held against its limits", (line["+5 V rail"]["before_state"], line["+5 V rail"]["after_state"]) == ("low", "ok") and line["Ripple"]["after_state"] == "high", rails)
check("...kept as it was written, also when it is not a number", line["+5 V rail"]["before"] == "4,2" and line["-12 V rail"]["before"] == "OL" and "before_state" not in line["-12 V rail"], rails)
check("one line is still out of its limits", rails["out"] == 1, rails)

refused("a sheet without lines", D + "/readings", {"name": "x"}, want="at least one line")
refused("limits the wrong way round", D + "/readings", {"name": "x", "rows": [{"label": "x", "min": 2, "max": 1}]}, want="above the highest")
refused("measured in the future", D + "/readings", {"name": "x", "rows": [{"label": "x"}], "after_on": "2099-01-01"}, want="future")
refused("measured with a part", D + "/readings", {"name": "x", "rows": [{"label": "x"}], "tool_id": part["id"]}, want="tool")
refused("readings on a part", f"/v1/assets/{part['id']}/readings", {"name": "x", "rows": [{"label": "x"}]}, want="Parts have no readings")
refused("more lines than a sheet holds", D + "/readings", {"name": "x", "rows": [{"label": "x"}] * 201}, want="at most 200")

# --- changing a sheet -----------------------------------------------------------------------------
R = f"{D}/readings/{rails['id']}"
change = {"name": "Rails, warm", "note": "After one hour", "rows": [rails["rows"][2] | {"after": "12"}, rails["rows"][0]], "version": rails["version"], "before_on": rails["before_on"], "after_on": rails["after_on"]}
st, r = owner.api("PUT", R, change)
now = sheets()[1]
check("a sheet is saved as a whole", st == 200 and now["name"] == "Rails, warm" and [x["label"] for x in now["rows"]] == ["Ripple", "+5 V rail"] and now["out"] == 0, now)
refused("an older copy saved over a newer one", R, change, "PUT", "meanwhile", 409)
check("...and the newer one is still there", sheets()[1]["version"] == r["version"] == now["version"])
refused("a sheet that is not on this item", f"{D}/readings/999999999", change, "PUT", status=404)

radio = add(kind="device", name="Another radio")
B = f"/v1/assets/{radio['id']}"
st, r = owner.api("GET", B + "/readings/start")
check("the workshop's own sheets can be used again", [(o["name"], o["rows"], o["item"]) for o in r["own"]] == [("Rails, warm", 2, "Receiver SX-780"), ("Tube voltages", 10, "Receiver SX-780")], r["own"])
st, r = owner.api("POST", B + "/readings", {"name": "Rails", "copy_id": rails["id"]})
copy = sheets(at=B)[0]
check("...with their limits and without their values", st == 201 and copy["rows"][1]["min"] == 4.75 and not any("before" in x or "after" in x for x in copy["rows"]) and "before_on" not in copy, copy)
st, r = owner.api("POST", T + "/readings", {"name": "Against the reference", "rows": [{"label": "10 V", "unit": "V", "min": 9.99, "max": 10.01, "before": "10.003"}]})
check("a tool has readings too", st == 201 and sheets(at=T)[0]["rows"][0]["before_state"] == "ok" and owner.api("GET", T)[1]["readings_total"] == 1, r)

# --- checklists -------------------------------------------------------------------------------------
st, r = owner.api("GET", D + "/checklists/start")
ids = [t["id"] for t in r["templates"]]
check("ready checklists are for the field and the kind", "audio-final" in ids and "build-final" not in ids and all(t["field"] == "electronics" for t in r["templates"]), ids)
refused("a checklist for projects on a repair", D + "/checklists", {"template": "build-final"}, want="this kind of item")
refused("a checklist on a tool", T + "/checklists", {"name": "x", "items": [{"text": "x"}]}, want="Only repairs and projects")
refused("a checklist with nothing to check", D + "/checklists", {"name": "x", "items": [{"text": "  "}]}, want="at least one")
st, r = owner.api("POST", D + "/checklists", {"template": "audio-final", "job_id": job["id"]})
audio = lists()[0]
check("a ready checklist", st == 201 and audio["name"] == "Final test, audio" and audio["items"][0]["section"] == "Sound" and audio["checked"] == 0 and audio["job"]["name"] == "Power supply", audio)
st, r = owner.api("POST", D + "/checklists", {"name": f"Before it leaves {WORD}", "note": "On the bench", "items": [
    {"section": "Sound", "text": "Both channels"}, {"section": "Sound", "text": "No hum"}, {"section": "Inputs", "text": "Phono"}, {"section": "Inputs", "text": "Tape"}], "job_id": job["id"]})
mine = next(k for k in lists() if k["id"] == r["id"])
L = f"{D}/checklists/{mine['id']}"
at = {i["text"]: f"{L}/items/{i['id']}" for i in mine["items"]}
refused("finishing a list nothing is checked on", L + "/finish", {}, want="Nothing on this checklist")
owner.api("PATCH", at["Both channels"], {"result": "pass"})
owner.api("PATCH", at["No hum"], {"result": "fail", "value": "4 mV"})
st, _ = owner.api("PATCH", at["No hum"], {"note": f"Gone with the cover on {WORD}"})
owner.api("PATCH", at["Phono"], {"result": "na"})
mine = next(k for k in lists() if k["id"] == mine["id"])
hum = mine["items"][1]
check("results, a value and a note", st == 204 and (mine["checked"], mine["failed"]) == (3, 1) and (hum["result"], hum["value"]) == ("fail", "4 mV") and hum["note"].startswith("Gone"), mine)
refused("a result that is not one", at["Tape"], {"result": "maybe"}, "PATCH", "passed, failed")
refused("another list's item", f"{D}/checklists/{audio['id']}/items/{hum['id']}", {"result": "pass"}, "PATCH", status=404)

items = [mine["items"][1], {"section": "Sound", "text": "No crackle"}, mine["items"][0], {**mine["items"][2], "text": "Phono, both channels"}, mine["items"][3]]
st, r = owner.api("PUT", L, {"name": mine["name"], "note": mine["note"], "job_id": job["id"], "items": items, "version": mine["version"]})
now = next(k for k in lists() if k["id"] == mine["id"])
check("what is checked can change, results stay", st == 200 and [(i["text"], i["result"]) for i in now["items"]] ==
      [("No hum", "fail"), ("No crackle", ""), ("Both channels", "pass"), ("Phono, both channels", "na"), ("Tape", "")], now)
refused("an older copy saved over a newer one", L, {"name": "x", "items": items, "version": mine["version"]}, "PUT", "meanwhile", 409)
d = item()
check("the item says how many there are", (d["readings_total"], d["checklists_total"], d["checklists_open"]) == (2, 2, 2), d)

# --- finishing ----------------------------------------------------------------------------------------
st, r = owner.api("POST", L + "/finish", {"minutes": 30, "finished_job": True})
entry = owner.api("GET", f"{D}/log/{r['entry_id']}")[1]["entry"]
check("finishing writes an entry that counts the results", st == 201 and entry["title"] == f"Before it leaves {WORD}: 1 passed, 1 failed, 1 not needed, 2 not checked", entry)
check("...what failed first, then everything", entry["body"].startswith(f"On the bench\n\n**Failed**\n- ✗ Sound: No hum (4 mV). Gone with the cover on {WORD}\n\n**Sound**\n- ○ No crackle (not checked)\n- ✓ Both channels"), entry["body"])
d = item()
check("...with the time it took, for the job, which is done", entry["minutes"] == 30 and entry["job"]["id"] == job["id"] and d["jobs"][0]["status"] == "done" and d["minutes"] == 30 and d["checklists_open"] == 1, (entry, d["jobs"]))
done = lists()[-1]
check("the list is closed, after the open ones, and knows its entry", done["id"] == mine["id"] and done["finished_at"] and done["entry_id"] == r["entry_id"] and done["finished_by_handle"] == owner.handle, done)
refused("checking on a finished list", at["Tape"], {"result": "pass"}, "PATCH", "finished", 409)
refused("changing a finished list", L, {"name": "x", "items": items, "version": now["version"]}, "PUT", "finished", 409)
refused("finishing it twice", L + "/finish", {}, want="finished", status=409)
st, r = call("GET", API + f"/v1/search?type=entries&q={WORD}")
check("what was found can be searched for", st == 200 and WORD in str(r), (st, r))
st, r = owner.api("POST", D + "/checklists", {"name": mine["name"], "copy_id": mine["id"], "job_id": job["id"]})
again = next(k for k in lists() if k["id"] == r["id"])
check("it is run again: the same things, nothing checked", st == 201 and [i["text"] for i in again["items"]] == [i["text"] for i in now["items"]] and again["checked"] == 0, again)
owner.api("DELETE", f"{D}/log/{entry['id']}")
check("without its entry a finished list still says what was found", lists()[-1]["failed"] == 1 and "entry_id" not in lists()[-1], lists()[-1])

# --- who sees and changes them --------------------------------------------------------------------------
check("visitors read them", [s["name"] for s in sheets(stranger)] == ["Tube voltages", "Rails, warm"] and len(lists(stranger)) == 3)
refused("a visitor adding readings", D + "/readings", {"name": "x", "rows": rows}, status=403, who=stranger)
refused("a visitor checking", at["Tape"], {"result": "pass"}, "PATCH", status=403, who=stranger)
refused("a visitor finishing", f"{D}/checklists/{again['id']}/finish", {}, status=403, who=stranger)
other = stranger.api("POST", "/v1/workshops", {"name": "Other bench", "visibility": "public"})[1]
theirs = stranger.api("POST", f"/v1/workshops/{other['slug']}/assets", {"kind": "device", "name": "Theirs", "field": "electronics"})[1]
refused("another workshop's sheet copied", f"/v1/assets/{theirs['id']}/readings", {"name": "x", "copy_id": rails["id"]}, want="not in this workshop", who=stranger)
refused("another workshop's checklist copied", f"/v1/assets/{theirs['id']}/checklists", {"name": "x", "copy_id": mine["id"]}, want="not in this workshop", who=stranger)
refused("another workshop's tool", f"/v1/assets/{theirs['id']}/readings", {"name": "x", "rows": rows, "tool_id": meter["id"]}, want="tool of this workshop", who=stranger)
owner.api("PATCH", W, {"visibility": "private"})
check("a private workshop's are not read", stranger.api("GET", D + "/readings")[0] == 404 and stranger.api("GET", D + "/checklists")[0] == 404)
owner.api("PATCH", W, {"visibility": "public"})

# --- removing ---------------------------------------------------------------------------------------------
st, _ = owner.api("DELETE", f"{D}/jobs/{job['id']}")
check("a job removed leaves its sheets and lists", st == 204 and "job" not in sheets()[0] and len(lists()) == 3 and not any("job" in k for k in lists()))
st, _ = owner.api("DELETE", T)
check("the tool removed: the sheet stays, and says what it was measured with", sheets()[0].get("tool") == {"tool_id": 0, "tool_name": "Fluke 87V"}, sheets()[0].get("tool"))
st, _ = owner.api("DELETE", f"{D}/readings/{tubes['id']}")
st2, _ = owner.api("DELETE", L)
check("a sheet and a checklist are removed", (st, st2) == (204, 204) and len(sheets()) == 1 and len(lists()) == 2)
refused("...only once", L, None, "DELETE", status=404)
print("All good.")
