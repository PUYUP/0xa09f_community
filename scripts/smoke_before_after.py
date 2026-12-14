#!/usr/bin/env python3
"""
Before and after (a finished repair's first photo next to its last) is off
for now: this checks that it stays off, and that the photos still show:

  python3 scripts/smoke_before_after.py
"""
import os
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Member, call, check, png, put  # noqa: E402

m = Member("bfa")
st, w = m.api("POST", "/v1/workshops", {"name": "Before After Bench", "description": "", "visibility": "public"})
st, dev = m.api("POST", f"/v1/workshops/{w['slug']}/assets", {"kind": "device", "name": "Grundig RTV 1040", "first_entry": "Dead on arrival."})
L = f"/v1/assets/{dev['id']}/log"


def photo(rgb):
    img = png(320, 240, rgb)
    st, up = m.api("POST", f"{L}/photos/upload", {"content_type": "image/png", "size": len(img)})
    put(up["url"], img, up["headers"])
    return up["key"]


st, e1 = m.api("POST", L, {"body": "Burnt resistor R412.", "status": "in_repair", "photo_keys": [photo((120, 40, 20))]})
st, e2 = m.api("POST", L, {"body": "Replaced R412, testing overnight."})
st, e3 = m.api("POST", L, {"body": "Back in its case.", "status": "done", "photo_keys": [photo((20, 140, 60))]})
st, log = call("GET", API + f"/v1/assets/{dev['id']}")
by = {e["id"]: e for e in log["log"]}
# Off for now (beforeAfterShown in asset_log.go): it showed on its own, unasked.
check("a finished repair does not pair photos as before and after (off)", not any(e.get("before_after") for e in log["log"]), [e.get("before_after") for e in log["log"]])
check("...its own photos still show", by[e3["id"]]["photos"] and by[e1["id"]]["photos"], "")
st, feed = call("GET", API + f"/v1/workshops/{w['slug']}/feed")
fe = [i for i in feed["items"] if i["type"] == "entry" and i["entry"]["id"] == e3["id"]]
check("...nor in the Feed", fe and not fe[0]["entry"].get("before_after") and fe[0]["entry"]["photos"], fe)
print("all before/after checks passed")
