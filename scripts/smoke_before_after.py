#!/usr/bin/env python3
"""
A repair finished with a photo shows before and after (its first photo and
this one) in the Feed and the logbook:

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
check("a repair finished with a photo shows before and after", by[e3["id"]].get("before_after") and by[e3["id"]]["before_after"]["before"]["url"] != by[e3["id"]]["before_after"]["after"]["url"], by[e3["id"]].get("before_after"))
check("...the before is its first photo, the after this entry's", by[e3["id"]]["before_after"]["after"]["url"] == by[e3["id"]]["photos"][0]["url"] and by[e3["id"]]["before_after"]["before"]["url"] == by[e1["id"]]["photos"][0]["url"], by[e3["id"]]["before_after"])
check("...not on entries that did not finish it", not by[e2["id"]].get("before_after"), by[e2["id"]].get("before_after"))
st, dev2 = m.api("POST", f"/v1/workshops/{w['slug']}/assets", {"kind": "device", "name": "Telefunken Opus"})
st, f1 = m.api("POST", f"/v1/assets/{dev2['id']}/log", {"body": "Fixed.", "status": "done"})
st, d2 = call("GET", API + f"/v1/assets/{dev2['id']}")
check("...nor without a photo of it done", not any(e.get("before_after") for e in d2["log"]), d2["log"])
check("...nor on the entry with the before photo", not by[e1["id"]].get("before_after"), by[e1["id"]].get("before_after"))
st, feed = call("GET", API + f"/v1/workshops/{w['slug']}/feed")
fe = [i for i in feed["items"] if i["type"] == "entry" and i["entry"]["id"] == e3["id"]]
check("...in the Feed too", fe and fe[0]["entry"].get("before_after"), fe)
print("all before/after checks passed")
