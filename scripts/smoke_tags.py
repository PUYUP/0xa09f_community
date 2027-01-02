#!/usr/bin/env python3
"""
End-to-end check of hashtags: #tags written in notes, logbook entries and
comments, tags picked by hand on items, and the pages that list them.

  python3 scripts/smoke_tags.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys
import urllib.parse

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

a, b = Member("tga"), Member("tgb")
u = secrets.token_hex(3)
T = f"smps{u}"            # the tag under test (unique per run)
P = f"secret{u}"          # one used only in a private workshop
st, wa = a.api("POST", "/v1/workshops", {"name": f"Tag Bench {u}", "description": "", "visibility": "public"})
st, wp = a.api("POST", "/v1/workshops", {"name": f"Tag Private {u}", "description": "", "visibility": "private"})

st, d = a.api("POST", f"/v1/workshops/{wa['slug']}/assets", {
    "kind": "device", "name": "Bench supply", "notes": f"Old #{T.upper()} board, see `#{'notatag'}{u}`.",
    "tags": ["Audio", f"#vintage{u}"], "first_entry": f"Opened it. #{T} again, C# and #2 are not tags."})
check("an item with tags is added", st == 201, (st, d))
st, item = call("GET", API + f"/v1/assets/{d['id']}")
tags = {t["name"]: t for t in item.get("tags", [])}
check("its notes' #tags count, once, whatever the case", T in tags and not tags[T].get("manual"), item.get("tags"))
check("...code is not read for tags", f"notatag{u}" not in tags, list(tags))
check("...and the hand-picked ones show as such", tags.get("audio", {}).get("manual") and tags.get(f"vintage{u}", {}).get("manual"), item.get("tags"))

st, _ = a.api("PATCH", f"/v1/assets/{d['id']}", {"name": "Bench supply", "notes": "No tags now.", "tags": ["audio"]})
st, item = call("GET", API + f"/v1/assets/{d['id']}")
names = [t["name"] for t in item.get("tags", [])]
check("editing replaces them (notes and hand-picked)", st == 200 and names == ["audio"], names)

st, e = a.api("POST", f"/v1/assets/{d['id']}/log", {"body": f"Replaced the caps. #{T} #recap{u}"})
check("a logbook entry with tags is written", st in (200, 201), (st, e))
st, c = b.api("POST", f"/v1/assets/{d['id']}/comments", {"body": f"Check the optocoupler too #{T}"})
check("a comment with a tag is written", st in (200, 201), (st, c))
st, x = a.api("POST", f"/v1/workshops/{wp['slug']}/assets", {"kind": "device", "name": "Hidden one", "notes": f"#{T} #{P}"})

st, r = call("GET", API + f"/v1/tags/{T}")
kinds = sorted(i["kind"] for i in r.get("items", []))
check("a tag lists the entries and discussions using it", st == 200 and r["tag"]["name"] == T and "entry" in kinds and "comment" in kinds, (st, kinds))
check("...never what is in private workshops", not any((i.get("item") or {}).get("name") == "Hidden one" for i in r["items"]) and r["counts"]["items"] == 0, r["counts"])
st, r2 = a.api("GET", f"/v1/tags/{T}")
check("...their people see theirs too", r2["counts"]["items"] == 1, r2["counts"])
st, r = call("GET", API + f"/v1/tags/{T}?kind=comment")
check("...filtered by kind", st == 200 and [i["kind"] for i in r["items"]] == ["comment"] and "#comment-" in r["items"][0]["comment"]["url"], r.get("items"))
st, r = call("GET", API + f"/v1/tags/{P}")
check("a tag used only where the reader may not look is not found", st == 404, st)

st, _ = a.api("PATCH", f"/v1/assets/{d['id']}/log/{e['id']}", {"body": "Replaced the caps."})
st, r = call("GET", API + f"/v1/tags/recap{u}")
check("editing an entry drops its tags", st == 404, st)
st, _ = b.api("PATCH", f"/v1/comments/{c['id']}", {"body": "Check the optocoupler too."})
st, r = call("GET", API + f"/v1/tags/{T}?kind=comment")
check("...and so does editing a comment", r.get("items") == [], r)

st, r = call("GET", API + f"/v1/tags?q={T[:6].upper()}")
check("suggestions while typing, by prefix", any(t["name"] == T and t["uses"] >= 1 for t in r["tags"]), r)
st, r = call("GET", API + "/v1/tags")
uses = [t["uses"] for t in r["tags"]]  # a database full of test tags may have more popular ones
check("trending tags, the most used first", st == 200 and uses == sorted(uses, reverse=True) and (any(t["name"] == T for t in r["tags"]) or uses[-1] >= 1), (st, uses))

web = Browser()
st, _, html = web.get(f"/tags/{T}")
check("web: the tag's page, for visitors too", st == 200 and f"#{T}" in html and "Opened it." in html, st)
st, loc, _ = web.get(f"/tags/{T.upper()}")
check("web: one address per tag (lower case)", st in (301, 308) and loc.endswith(f"/tags/{T}"), (st, loc))
st, _, html = web.get("/tags")
check("web: the tags index", st == 200 and all(f"/tags/{urllib.parse.quote(t['name'])}" in html for t in r["tags"][:5]), st)
st, _, html = web.get(f"/w/{wa['slug']}/repairs/{d['id']}")
check("web: an item shows its tags as links", st == 200 and 'href="/tags/audio"' in html, st)
st, _, body = web.get(f"/tag-suggestions?q={T[:5]}")
check("web: suggestions for the #… list", st == 200 and T in body, st)

mb = Browser()
mb.login(a)
st, loc, _ = mb.post(f"/w/{wa['slug']}/repairs/{d['id']}/edit?/save", name="Bench supply", brand="", model="", year="", serial="", notes="",
                     status="in_repair", owner_name="", owner_address="", owner_contact="", tags=f"#bench{u}, Audio  linear{u}")
st, item = call("GET", API + f"/v1/assets/{d['id']}")
check("web: tags edited from the form, spaces or commas, # or not", sorted(t["name"] for t in item.get("tags", [])) == sorted(["audio", f"bench{u}", f"linear{u}"]), item.get("tags"))

# what goes away takes its tags with it (contents and taggings cascade)
st, c2 = b.api("POST", f"/v1/assets/{d['id']}/comments", {"body": f"Gone soon #gone{u}"})
st, r = call("GET", API + f"/v1/tags/gone{u}")
check("a new comment's tag is listed", st == 200 and r["counts"]["comments"] == 1, (st, r.get("counts")))
st, _ = b.api("DELETE", f"/v1/comments/{c2['id']}")
st, r = call("GET", API + f"/v1/tags/gone{u}")
check("...and not once the comment is removed", st == 404, st)
st, _ = a.api("DELETE", f"/v1/assets/{d['id']}")
st, r = call("GET", API + f"/v1/tags/bench{u}")
check("deleting an item drops its tags, and those of its logbook", st == 404 and call("GET", API + f"/v1/tags/{T}")[0] == 404, st)

print("all tag checks passed")
