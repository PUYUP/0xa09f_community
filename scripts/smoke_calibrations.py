"""Calibrations of a tool's units: recorded, corrected and removed, what is
overdue and what is soon, where it shows, who is told, and who may.
Run with the dev stack up: python scripts/smoke_calibrations.py"""
import csv
import io
import json
import re
import secrets
import time
import urllib.request
import zipfile
from datetime import datetime, timedelta, timezone

from testkit import API, Browser, Member, check

owner, mate, viewer, stranger = Member("calown"), Member("calmate"), Member("calview"), Member("calother")
tag = secrets.token_hex(3)
TODAY = datetime.now(timezone.utc).date()
day = lambda n: (TODAY + timedelta(days=n)).isoformat()
words = lambda s: (lambda d: d.strftime("%b ") + str(d.day) + d.strftime(", %Y"))(datetime.fromisoformat(s))


def shop(name, **k):
    st, w = owner.api("POST", "/v1/workshops", {"name": f"{name} {tag}", "visibility": "public", **k})
    assert st == 201, (st, w)
    return w


w, second = shop("Standards bench"), shop("Second standards")
slug, W = w["slug"], f"/v1/workshops/{w['slug']}"
for who, role in ((mate, "member"), (viewer, "viewer")):
    st, r = owner.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    assert st in (200, 201), (st, r)
    who.api("POST", f"/v1/invitations/{who.api('GET', '/v1/invitations')[1]['invitations'][0]['id']}/accept")


def add(**k):
    st, r = owner.api("POST", W + "/assets", {"field": "electronics", **k})
    assert st == 201, (st, r)
    return r


def refused(name, got, status, want=""):
    check(f"refused: {name}", got[0] == status and want in got[1].get("message", ""), got)


meter, scope, plain, radio = add(kind="tool", name="Fluke 87V"), add(kind="tool", name="Tek 2465B"), add(kind="tool", name="Screwdriver"), add(kind="device", name="Radio")
T, P, R = (f"/v1/assets/{x['id']}" for x in (meter, scope, radio))
item = lambda at=T, who=owner: who.api("GET", at)[1]
unit = lambda label, at=T: next(u for u in item(at)["units"] if u["label"] == label)
first = item()["units"][0]["id"]
owner.api("PATCH", f"{T}/units/{first}", {"label": "Bench", "serial": "B-100", "condition": "needs_calibration", "condition_note": ""})
owner.api("POST", f"{T}/units", {"label": "Field bag", "serial": "", "condition": "working", "condition_note": ""})
bench, bag, trace = unit("Bench")["id"], unit("Field bag")["id"], item(P)["units"][0]["id"]
check("a tool that never was calibrated is as before", "calibrations" not in item() and "calibration_state" not in unit("Bench"))
listed = lambda who=owner, **q: who.api("GET", f"{W}/assets?kind=tool" + "".join(f"&{k}={v}" for k, v in q.items()))[1]
named = lambda r: sorted(a["name"] for a in r["assets"])


def calibrate(u, who=owner, at=T, **k):
    return who.api("POST", f"{at}/units/{u}/calibrations", {"calibrated_on": day(0), **k})


# --- recording one -----------------------------------------------------------------------------------
st, sheet = owner.api("POST", T + "/readings", {"name": "DC volts", "rows": [{"label": "10 V", "unit": "V", "min": 9.99, "max": 10.01, "before": "10.03", "after": "10.00"}]})
assert st == 201, (st, sheet)
st, one = calibrate(bench, mate, due_on=day(365), by=" Ourselves ", reference="10 V reference", certificate="C-77", found="outside", adjusted=True, note="DC only.", sheet_id=sheet["id"], log=True)
check("recorded, with all of it", st == 201 and {k: one.get(k) for k in ("unit_id", "calibrated_on", "due_on", "by", "reference", "certificate", "found", "adjusted", "note", "sheet")}
      == {"unit_id": bench, "calibrated_on": day(0), "due_on": day(365), "by": "Ourselves", "reference": "10 V reference", "certificate": "C-77", "found": "outside", "adjusted": True, "note": "DC only.",
          "sheet": {"id": sheet["id"], "name": "DC volts"}}, (st, one))
u = unit("Bench")
check("the unit has its dates, and works again", (u["calibrated_on"], u["calibration_due"], u.get("calibration_state"), u["condition"]) == (day(0), day(365), None, "working"), u)
entry = item()["log"][0]
check("the logbook has it too", entry["id"] == one["entry_id"] and entry["title"] == "Calibrated: Bench" and "Calibrated by Ourselves against 10 V reference." in entry["body"]
      and "Found outside its limits, and adjusted." in entry["body"] and "Certificate C-77." in entry["body"] and f"Next calibration due {words(day(365))}." in entry["body"], entry)
n = item()["log_total"]
st, quiet = calibrate(bag, due_on="")
check("one with only its day, and not in the logbook", st == 201 and "due_on" not in quiet and "entry_id" not in quiet and item()["log_total"] == n, quiet)
check("the other unit keeps its own", [c["unit_id"] for c in item()["calibrations"]].count(bench) == 1 and unit("Bench")["calibration_due"] == day(365))

# --- refusals ----------------------------------------------------------------------------------------
refused("a day to come", calibrate(bench, calibrated_on=day(3)), 400, "not in the future")
refused("no day", calibrate(bench, calibrated_on=""), 400, "Enter the day")
refused("the next one before this one", calibrate(bench, due_on=day(0)), 400, "comes after")
refused("another word for how it was found", calibrate(bench, found="fine"), 400, "within its limits")
refused("much too long a name", calibrate(bench, by="x" * 121), 400, "120")
st, other = owner.api("POST", P + "/readings", {"name": "Gain", "rows": [{"label": "CH1"}]})
refused("the readings of another tool", calibrate(bench, sheet_id=other["id"]), 400, "not one of this tool")
refused("a unit of another tool", calibrate(trace), 404)
refused("a repair", calibrate(1, at=R), 404 if calibrate(1, at=R)[0] == 404 else 400)
C = f"{T}/calibrations/{one['id']}"
full = {"calibrated_on": day(-1), "due_on": day(200), "by": "Lab", "found": "within"}
for who, name in ((viewer, "a viewer"), (stranger, "a stranger")):
    check(f"refused: {name} records, changes and removes nothing", all(x[0] in (403, 404) for x in (calibrate(bench, who), who.api("PATCH", C, full), who.api("DELETE", C))))
refused("one of another tool", owner.api("PATCH", f"{P}/calibrations/{one['id']}", full), 404)
check("whoever sees the tool sees them", [c["id"] for c in item(who=stranger)["calibrations"]] == [c["id"] for c in item()["calibrations"]])

# --- corrected, older ones, removed ------------------------------------------------------------------
st, r = mate.api("PATCH", C, full)
check("corrected as a whole", st == 200 and (r["calibrated_on"], r["due_on"], r["by"], r["found"]) == (day(-1), day(200), "Lab", "within") and not {"adjusted", "note", "certificate", "sheet"} & set(r)
      and r["entry_id"] == one["entry_id"] and unit("Bench")["calibration_due"] == day(200), r)
st, old = calibrate(bench, calibrated_on=day(-700), due_on=day(-335))
check("an older one changes nothing about now", st == 201 and unit("Bench")["calibration_due"] == day(200) and [c["id"] for c in item()["calibrations"] if c["unit_id"] == bench] == [one["id"], old["id"]])
st, _ = owner.api("DELETE", C)
u = unit("Bench")
check("without the latest the one before counts again: overdue", st == 204 and (u["calibration_due"], u["calibration_state"]) == (day(-335), "overdue"), u)
check("its logbook entry stays", any(e["id"] == one["entry_id"] for e in item()["log"]))

# --- overdue, soon, and the list ---------------------------------------------------------------------
calibrate(trace, at=P, calibrated_on=day(-340), due_on=day(25))
check("within 30 days: soon", item(P)["units"][0]["calibration_state"] == "soon")
r = listed()
by = {a["name"]: a for a in r["assets"]}
check("the list says so, each in its way", by["Fluke 87V"]["units_overdue"] == 1 and "calibration_due" not in by["Fluke 87V"] and by["Tek 2465B"]["calibration_due"] == day(25)
      and not {"units_overdue", "calibration_due"} & set(by["Screwdriver"]) and r["calibrations_overdue"] == 1, by)
check("those to calibrate, on their own", named(listed(due="true")) == ["Fluke 87V", "Tek 2465B"] and listed(due="true")["total"] == 2)
check("past its date: it needs attention", named(listed(attention="true")) == ["Fluke 87V"])
check("visitors are not told how many", stranger.api("GET", f"{W}/assets?kind=tool")[1]["calibrations_overdue"] == 0)
owner.api("PATCH", f"{T}/units/{bench}", {"label": "Bench", "serial": "B-100", "condition": "retired", "condition_note": ""})
check("a retired one needs none", "calibration_state" not in unit("Bench") and listed()["calibrations_overdue"] == 0 and named(listed(due="true")) == ["Tek 2465B"])
owner.api("PATCH", f"{T}/units/{bench}", {"label": "Bench", "serial": "B-100", "condition": "needs_calibration", "condition_note": ""})
st, off = calibrate(bench, calibrated_on=day(-10), found="outside")
check("found off and left so: it still needs it", st == 201 and unit("Bench")["condition"] == "needs_calibration")

# --- who is told, two weeks ahead --------------------------------------------------------------------
told = lambda who: [n for n in who.api("GET", "/v1/notifications?filter=unread")[1]["notifications"] if n["kind"] == "tool.calibration_due"]


def wait_told(who, n=1):
    for _ in range(40):
        if len(told(who)) >= n:
            break
        time.sleep(0.25)
    return told(who)


check("nobody is told of what is far off, or past when written down", not told(owner) and not told(mate))
st, near = calibrate(bag, mate, calibrated_on=day(-350), due_on=day(9))  # older than the bag's latest
time.sleep(2.5)
check("...nor of one that was done again since", not told(owner), told(owner))
owner.api("DELETE", f"{T}/calibrations/{quiet['id']}")
st, r = mate.api("PATCH", f"{T}/calibrations/{near['id']}", {"calibrated_on": day(-350), "due_on": day(10)})
got = wait_told(owner)
check("the owner is told, which one and when", len(got) == 1 and got[0]["text"] == f"Fluke 87V (Field bag) in {w['name']} is due for calibration on {words(day(10))}." and got[0]["url"].endswith(f"/w/{slug}/tools/{meter['id']}"), got)
check("...and who wrote it down; a viewer is not", len(wait_told(mate)) == 1 and not told(viewer))
owner.api("POST", "/v1/notifications/read-all") if got else None
time.sleep(2.2)
check("once", not told(owner) or [n["id"] for n in told(owner)] == [got[0]["id"]], told(owner))

# --- exported, and handed on -------------------------------------------------------------------------
req = urllib.request.Request(f"{API}{T}/export?as=zip", headers={"Authorization": "Bearer " + owner.access})
with urllib.request.urlopen(req) as res:
    z = zipfile.ZipFile(io.BytesIO(res.read()))
files = {n.split("/", 1)[1]: z.read(n) for n in z.namelist()}
rows = list(csv.reader(io.StringIO(files["calibrations.csv"].decode("utf-8-sig"))))
check("exported as a table, the oldest first", [r[2] for r in rows[1:]] == sorted(r[2] for r in rows[1:]) and len(rows) == 4 and ["Bench", "B-100", day(-700), day(-335)] == rows[1][:4], rows)
check("...and in the data", len(json.loads(files["data.json"])["item"]["calibrations"]) == 3 and "calibrations.csv" in files["README.txt"].decode())

# --- on the web --------------------------------------------------------------------------------------
b, v = Browser(), Browser()
b.login(owner)
page = f"/w/{slug}/tools/{meter['id']}"
text = lambda html: re.sub(r"\s+", " ", re.sub(r"<[^>]+>", " ", re.sub(r"<(script|style)\b.*?</\1>", " ", html, flags=re.S)))
html = b.get(page)[2]
check("the tool's page: dates, a form for each unit, the sheet to choose", f"Next one due soon, {words(day(10))}" in text(html) and html.count('action="?/addCalibration"') == 2 and "DC volts" in html
      and "Write it in the logbook too" in html, text(html)[:3000])
st, _, html = b.post(page + "?/addCalibration", unit_id=bag, calibrated_on=day(0), due_on=day(0), by="Web lab")
check("refused on the page, in words", st == 400 and "comes after this one" in html, st)
st, _, html = b.post(page + "?/addCalibration", unit_id=bag, calibrated_on=day(0), due_on=day(730), by="Web lab", found="within", log="1")
last = next(c for c in item()["calibrations"] if c["unit_id"] == bag)
check("recorded from the page, in the logbook too", st in (200, 303) and last["by"] == "Web lab" and last["due_on"] == day(730) and last["found"] == "within" and last["entry_id"], (st, last))
st, _, _ = b.post(page + "?/updateCalibration", calibration_id=last["id"], calibrated_on=day(0), due_on=day(365), by="Web lab", adjusted="1")
check("corrected there", next(c for c in item()["calibrations"] if c["id"] == last["id"]).get("adjusted") is True)
st, _, _ = b.post(page + "?/deleteCalibration", calibration_id=last["id"])
check("removed there", all(c["id"] != last["id"] for c in item()["calibrations"]))
html = v.get(page)[2]
check("visitors read them, without a form", f"Calibrated {words(day(-350))}" in text(html) and "Calibration" not in re.findall(r'action="\?/(\w+)"', html) and "Record a calibration" not in html)
check("visitors see nothing where there is none", "alibrat" not in text(v.get(f"/w/{slug}/tools/{plain['id']}")[2]))
calibrate(trace, at=P, calibrated_on=day(-2), due_on=day(-1))
owner.api("DELETE", f"{P}/calibrations/{item(P)['calibrations'][0]['id']}")
st, r = owner.api("PATCH", f"{P}/calibrations/{item(P)['calibrations'][0]['id']}", {"calibrated_on": day(-340), "due_on": day(-3)})
html = b.get(f"/w/{slug}/tools")[2]
check("the list of tools says what is past its date", "One tool is past the calibration date." in text(html) and "Calibration overdue" in html and 'href="/w/%s/tools?due=1"' % slug in html, text(html)[:1500])
html = b.get(f"/w/{slug}/tools?due=1")[2]
check("...and lists what is due", "Calibration due" in html and "Tek 2465B" in html and "Screwdriver" not in html)
html = b.get(page + "?tab=readings")[2]
check("a tool is measured as found and as left", "As found" in html and "As left" in html and ">Before<" not in html)
st, _, body = b.get(f"/w/{slug}/inventory/tools?q=2465")
check("choosing a tool for an entry says so", json.loads(body)["tools"] == [{"id": scope["id"], "name": "Tek 2465B", "overdue": True}], body)

st, r = owner.api("POST", f"{T}/move", {"workshop": second["slug"]})
check("a tool that moves takes them along", st in (200, 201) and len(item()["calibrations"]) == 3 and item()["workshop"]["slug"] == second["slug"], (st, r))
