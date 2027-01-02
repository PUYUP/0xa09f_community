#!/usr/bin/env python3
"""
End-to-end check of hiding parts of a photo (a number plate, a face): on an
item, in an entry, in a note not posted yet and on a post. The photo keeps its
place and caption, every old file is deleted, and only who may change the
photo may do it. What the painted picture looks like is tested in Go
(internal/imaging/redact_test.go).

  python3 scripts/smoke_hide_parts.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import json
import os
import sys
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, WEB, Browser, Member, call, check, fetch, gone, png, put  # noqa: E402

with ThreadPoolExecutor(4) as pool:
    a, mate, viewer, other = pool.map(Member, ("hide", "hidemate", "hideview", "hideother"))
AREAS = [{"x": 0.1, "y": 0.6, "w": 0.3, "h": 0.1}]
SCENE = json.dumps({"type": "excalidraw", "version": 2, "elements": [], "appState": {}, "files": {}}).encode()

st, w = a.api("POST", "/v1/workshops", {"name": "Plates covered", "description": "", "visibility": "public", "fields": ["electronics", "vehicle"]})
assert st == 201, (st, w)
W = f"/v1/workshops/{w['slug']}"
for who, role in ((mate, "member"), (viewer, "viewer")):
    st, inv = a.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, car = a.api("POST", f"{W}/assets", {"kind": "device", "field": "vehicle", "vehicle_type": "car", "name": "Blue saloon"})
assert st == 201, (st, car)
P = f"/v1/assets/{car['id']}"


def upload(who, path, data=None, kind="image/png"):
    data = data or png(400, 300)
    st, up = who.api("POST", path, {"content_type": kind, "size": len(data)})
    assert st == 200, (st, up)
    assert put(up["url"], data, up["headers"]) == 200
    return up["key"]


def files(photo):
    base = photo["url"][: -len(".jpg")]
    return [photo["url"], photo["thumb_url"], base + "-md.jpg", base + "-sm.jpg"]


def hide(who, photo_id, areas=AREAS):
    return who.api("POST", f"/v1/photos/{photo_id}/redact", {"areas": areas})


def replaced(label, before, after, extra=()):
    check(f"{label}: new files in every size", before["url"] != after["url"] and all(fetch(u)[0] == 200 for u in files(after)), after)
    with ThreadPoolExecutor(6) as pool:
        left = [u for u, g in zip([*files(before), *extra], pool.map(gone, [*files(before), *extra])) if not g]
    check(f"{label}: the old ones are deleted, all of them", not left, left)


# ---- on an item
for i in range(2):
    st, photo = a.api("POST", f"{P}/photos", {"key": upload(a, f"{P}/photos/upload"), "caption": f"Front {i}"})
    assert st == 201, (st, photo)
before = a.api("GET", P)[1]["photos"]
second = before[1]
for label, areas in (("nothing marked", []), ("too many parts", AREAS * 21), ("beside the photo", [{"x": 1.5, "y": 0, "w": 0.1, "h": 0.1}]), ("no size", [{"x": 0.1, "y": 0.1, "w": 0, "h": 0.1}])):
    st, r = hide(a, second["id"], areas)
    check(f"{label} is refused", st == 400 and r["message"], (st, r))
check("...and the photo is as it was", a.api("GET", P)[1]["photos"] == before)
check("signed out: no", call("POST", f"{API}/v1/photos/{second['id']}/redact", {"areas": AREAS})[0] == 401)
check("a viewer of the workshop may not", hide(viewer, second["id"])[0] == 403)
check("nor someone else who sees it", hide(other, second["id"])[0] == 403)
st, r = hide(mate, second["id"])
check("someone who may edit the item may", st == 200 and r["id"] == second["id"] and (r["width"], r["height"]) == (400, 300), (st, r))
after = a.api("GET", P)[1]["photos"]
check("the photo keeps its place and caption", [(p["id"], p["caption"]) for p in after] == [(p["id"], p["caption"]) for p in before] and after[0] == before[0], after)
replaced("an item's photo", second, after[1])
check("no such photo", hide(a, 10**15)[0] == 404)

# ---- in a note that is not posted yet, which is a drawing
L = P + "/log"
st, note = mate.api("POST", f"{P}/notes", {"body": "Plate to cover", "photo_key": upload(mate, f"{L}/photos/upload"), "scene_key": upload(mate, f"{L}/scenes/upload", SCENE, "application/json")})
check("a note's photo says which one it is", st == 201 and note["photo"]["id"] > 0 and note["photo"]["scene"], (st, note))
check("nobody else may change it, not even the owner", hide(a, note["photo"]["id"])[0] == 404)
st, r = hide(mate, note["photo"]["id"])
check("who wrote it may", st == 200, (st, r))
draft = mate.api("GET", P)[1]["drafts"][0]["notes"][0]
check("the note has the new photo, and it is no drawing any more", draft["photo"]["url"] == r["url"] and not draft["photo"].get("scene"), draft)
replaced("a note's photo", note["photo"], draft["photo"], [note["photo"]["url"][: -len(".jpg")] + ".excalidraw"])
check("...so its scene cannot be read", mate.api("GET", f"/v1/notes/{note['id']}/scene")[0] == 404)
st, e = mate.api("POST", L, {"body": "Came in on a trailer.", "draft_id": mate.api("GET", P)[1]["drafts"][0]["id"]})
check("posted, the entry has it", st == 201 and [p["url"] for p in e["photos"]] == [draft["photo"]["url"]], (st, e))

# ---- in an entry
photo = e["photos"][0]
check("another person's entry: not by who only reads it", hide(other, photo["id"])[0] == 403 and hide(viewer, photo["id"])[0] == 403)
st, r = hide(mate, photo["id"])
check("its author may", st == 200, (st, r))
st, r2 = hide(a, photo["id"])
check("so may an admin", st == 200 and r2["url"] != r["url"], (st, r2))
replaced("an entry's photo", r, r2)
st, mine = a.api("POST", L, {"body": "Sills.", "photo_keys": [upload(a, f"{L}/photos/upload")]})
check("a member may not in someone else's", hide(mate, mine["photos"][0]["id"])[0] == 403)

# ---- handed over: what was written stays, a plate can still be covered
st, g = other.api("POST", "/v1/workshops", {"name": "Their garage", "description": "", "visibility": "public", "fields": ["vehicle"]})
st, offer = a.api("POST", f"{P}/handover", {"to": "@" + other.handle})
st, r = other.api("POST", f"/v1/handovers/{offer['id']}/accept", {"workshop": g["slug"]})
assert st == 200, (st, r)
pid = mine["photos"][0]["id"]
check("an entry from before cannot be edited", other.api("PATCH", f"{L}/{mine['id']}", {"body": "Mine now"})[0] == 403)
check("...but a part of its photo can be hidden", hide(other, pid)[0] == 200)
check("...by its new people only", hide(a, pid)[0] == 403)
b = Browser()
b.login(other)
page = b.get(f"/w/{g['slug']}/repairs/{car['id']}")[2]
check("...and its page offers that", "Hide parts of its photos" in page)

# ---- posts
st, loose = a.api("POST", "/v1/posts/photos", {"key": upload(a, "/v1/posts/photos/upload")})
check("a photo uploaded for a post: not by others", st == 201 and hide(other, loose["id"])[0] == 404, (st, loose))
st, r = hide(a, loose["id"])
check("...by who uploaded it", st == 200, (st, r))
st, post = a.api("POST", "/v1/posts", {"caption": "Out for a drive", "workshop": "", "photo_ids": [loose["id"]]})
shown = a.api("GET", f"/v1/posts/{post['id']}")[1]
check("the post takes it as it is now", st == 201 and shown["photos"][0]["url"] == r["url"], (st, shown))
check("a post's photo: not by others", hide(other, loose["id"])[0] == 404)
st, r2 = hide(a, loose["id"])
check("...by its author", st == 200, (st, r2))
replaced("a post's photo", r, r2)

# ---- the page's own address


def page_hide(browser, photo_id, **headers):
    req = urllib.request.Request(f"{WEB}/photos/{photo_id}/redact", data=json.dumps({"areas": AREAS}).encode(), method="POST",
                                 headers={"Content-Type": "application/json", "Origin": WEB, **headers})
    try:
        with (browser.opener if browser else urllib.request.build_opener()).open(req) as res:
            return res.status, json.loads(res.read())
    except urllib.error.HTTPError as err:
        return err.code, {}


mark = {"x-a09f-upload": "1"}
ab = Browser()
ab.login(a)
check("the site asks for a sign-in", page_hide(None, loose["id"], **mark)[0] == 401)
check("...and for its own request", page_hide(ab, loose["id"])[0] == 403)
st, r = page_hide(ab, loose["id"], **mark)
check("...then hides it", st == 200 and r["url"] != r2["url"], (st, r))

print("\nAll checks of hiding parts of a photo passed.")
