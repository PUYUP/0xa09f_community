#!/usr/bin/env python3
"""
End-to-end check of device model pages (the same brand and model across
workshops):

  python3 scripts/smoke_models.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

a, b, outsider = Member("mda"), Member("mdb"), Member("mdo")
tag = secrets.token_hex(2)
model = f"CD-61{tag}"
key = f"cd61{tag}"
st, wa = a.api("POST", "/v1/workshops", {"name": f"Model Bench A {tag}", "description": "", "visibility": "public"})
st, wb = b.api("POST", "/v1/workshops", {"name": f"Model Bench B {tag}", "description": "", "visibility": "public"})
st, wp = b.api("POST", "/v1/workshops", {"name": f"Model Bench P {tag}", "description": "", "visibility": "private"})
st, d1 = a.api("POST", f"/v1/workshops/{wa['slug']}/assets", {"kind": "device", "name": "Mum's CD player", "brand": "Philips", "model": model, "first_entry": "Skips on every disc."})
st, d2 = b.api("POST", f"/v1/workshops/{wb['slug']}/assets", {"kind": "device", "name": "Flea market find", "brand": "PHILIPS", "model": model.replace("-", " ").lower(), "first_entry": "No disc detected."})
st, d3 = b.api("POST", f"/v1/workshops/{wp['slug']}/assets", {"kind": "device", "name": "Private one", "brand": "philips", "model": model})
M = f"/v1/models/philips/{key}"

st, m = call("GET", API + M)
check("one model across workshops, whatever its spelling", st == 200 and m["repairs"] == 2 and m["workshops"] == 2 and m["brand"] and len(m["items"]) == 2, (st, m.get("repairs")))
check("...never what is in private workshops", not any(i["name"] == "Private one" for i in m["items"]), [i["name"] for i in m["items"]])
check("...their people see theirs too", b.api("GET", M)[1]["repairs"] == 3, b.api("GET", M)[1]["repairs"])
check("...with the latest logbook entries", len(m["entries"]) == 2 and all(e.get("workshop_slug") for e in m["entries"]), len(m["entries"]))

st, item = call("GET", API + f"/v1/assets/{d1['id']}")
mp = item.get("model_page") or {}
check("an item links to its model, with how many others there are", mp.get("brand_key") == "philips" and mp.get("model_key") == key and mp.get("others") == 1, mp)

# a problem and its solution show on the model page
st, h = a.api("POST", f"/v1/assets/{d1['id']}/help", {"note": "Laser current fine, still skips."})
th = call("GET", API + f"/v1/assets/{d1['id']}/comments")[1]
first = th["comments"][0]["id"]
st, ans = outsider.api("POST", f"/v1/assets/{d1['id']}/comments", {"parent_id": first, "body": "Clean and grease the sled rails."})
st, m = call("GET", API + M)
check("open problems show, waiting for an answer", any(p["open"] and p["note"].startswith("Laser current") for p in m["problems"]), m["problems"])
a.api("POST", f"/v1/comments/{ans['id']}/helped")
st, m = call("GET", API + M)
solved = [p for p in m["problems"] if not p["open"]]
check("...and solved ones with the answer that fixed it", solved and solved[0]["helped"]["body"].startswith("Clean and grease") and "#comment-" in solved[0]["helped"]["url"], m["problems"])

st, r = call("GET", API + "/v1/models/philips/nosuchmodel123")
check("an unknown model is not found", st == 404, st)
st, r = call("GET", API + "/v1/sitemap")
check("models have a sitemap", any(s["name"] == "models" and s["files"] >= 1 for s in r["sections"]), r)
st, r = call("GET", API + "/v1/sitemap/models/1")
check("...listing this one", any(p["path"] == f"/models/philips/{key}" for p in r["pages"]), st)

web = Browser()
st, _, html = web.get(f"/models/philips/{key}")
check("web: the model page, for visitors too", st == 200 and "Problems and solutions" in html and "Clean and grease the sled rails." in html and "Flea market find" in html, st)
st, _, html = web.get(f"/w/{wb['slug']}/repairs/{d2['id']}")
check("web: an item says how many more there are", st == 200 and f"/models/philips/{key}" in html and "1 more" in html, st)

print("all model checks passed")
