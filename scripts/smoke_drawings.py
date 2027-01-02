#!/usr/bin/env python3
"""
Drawings (Excalidraw): a sketch, or a photo drawn on, added to a draft as a
photo (shown everywhere photos are) with its scene kept beside it to edit it
again, on an item's draft and on a quick log. Only who drew it reads the
scene back; it goes into the entry with the photo and is removed with it.
  python3 scripts/smoke_drawings.py
"""

import json
import os
import sys
import time
import urllib.error
import urllib.request

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Member, check, fetch, gone, png, put  # noqa: E402

owner, member = Member("drawowner"), Member("drawmember")
st, w = owner.api("POST", "/v1/workshops", {"name": "Draw Bench", "description": "", "visibility": "public"})
slug = w["slug"]
st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": member.email, "role": "member"})
member.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, dev = owner.api("POST", f"/v1/workshops/{slug}/assets", {"kind": "device", "name": "Tek 465", "brand": "Tektronix"})
A = f"/v1/assets/{dev['id']}"

SCENE = json.dumps({"type": "excalidraw", "version": 2, "source": "https://a09f.com",
                    "elements": [{"type": "arrow", "id": "a1", "x": 10, "y": 10, "width": 80, "height": 40}],
                    "appState": {"viewBackgroundColor": "#ffffff"}, "files": {}}).encode()


def raw(m, path):
    req = urllib.request.Request(API + path, headers={"Authorization": "Bearer " + m.access})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.headers.get("Content-Type"), r.read()
    except urllib.error.HTTPError as e:
        return e.code, None, b""


def upload(m, presign_path, data, content_type):
    st, up = m.api("POST", presign_path, {"content_type": content_type, "size": len(data)})
    if st != 200:
        return st, up
    put(up["url"], data, up["headers"])
    return st, up["key"]


def drawing(m, photo_presign, scene_presign, notes_path, scene=SCENE):
    st, pk = upload(m, photo_presign, png(200, 150, (255, 255, 255)), "image/png")
    st2, sk = upload(m, scene_presign, scene, "application/json")
    if st != 200 or st2 != 200:
        return (st if st != 200 else st2), (pk if st != 200 else sk)
    return m.api("POST", notes_path, {"body": "", "photo_key": pk, "scene_key": sk})


# --- on an item's draft ------------------------------------------------------------------
st, r = owner.api("POST", f"{A}/log/scenes/upload", {"content_type": "image/png", "size": 100})
check("a scene is uploaded as JSON only", st == 400, (st, r))
st, r = owner.api("POST", f"{A}/log/scenes/upload", {"content_type": "application/json", "size": 26 << 20})
check("...of at most 25 MB", st == 400, (st, r))
st, n = drawing(owner, f"{A}/log/photos/upload", f"{A}/log/scenes/upload", f"{A}/notes")
check("a drawing joins one's draft as a photo marked as a drawing", st == 201 and n.get("photo", {}).get("scene") is True, (st, n))
st, ct, body = raw(owner, f"/v1/notes/{n['id']}/scene")
check("...its scene comes back to who drew it, as it was saved", st == 200 and json.loads(body) == json.loads(SCENE), (st, ct))
st, ct, body = raw(owner, f"/v1/notes/{n['id']}/image")
check("...and so does its picture (to draw on)", st == 200 and ct == "image/jpeg" and body[:2] == b"\xff\xd8", (st, ct))
st, _, _ = raw(member, f"/v1/notes/{n['id']}/scene")
check("another member cannot read it", st in (403, 404), st)
scene_url = n["photo"]["url"][: -len(".jpg")] + ".excalidraw"
check("the scene is stored beside the photo", fetch(scene_url)[0] == 200, scene_url)

st, plain = owner.api("POST", f"{A}/notes", {"body": "", "photo_key": upload(owner, f"{A}/log/photos/upload", png(120, 90), "image/png")[1]})
check("a plain photo is not a drawing", st == 201 and not plain["photo"].get("scene"), plain)
st, _, _ = raw(owner, f"/v1/notes/{plain['id']}/scene")
check("...and has no scene to read", st == 404, st)
st, _, body = raw(owner, f"/v1/notes/{plain['id']}/image")
check("...but its picture can be drawn on", st == 200 and body[:2] == b"\xff\xd8", st)

st, r = drawing(owner, f"{A}/log/photos/upload", f"{A}/log/scenes/upload", f"{A}/notes", scene=b'{"type":"not-a-drawing"}')
check("a scene that is not Excalidraw is refused (and its photo with it)", st == 400 and r.get("error") == "invalid_drawing", (st, r))
st, pk = upload(owner, f"{A}/log/photos/upload", png(120, 90), "image/png")
st, r = owner.api("POST", f"{A}/notes", {"body": "", "photo_key": pk, "scene_key": "tmp/log-photo/1/scene-elsewhere"})
check("a scene uploaded for something else is refused", st == 400, (st, r))
st, r = owner.api("POST", f"{A}/notes", {"body": "a line", "scene_key": "x"})
check("a scene needs its picture", st == 400, (st, r))

st, item = owner.api("GET", A)
d = next(x for x in item["drafts"] if x["mine"])
st, e = owner.api("POST", f"{A}/log", {"body": "Sketched the trigger path.", "draft_id": d["id"]})
check("posting the draft puts the drawing in the entry", st == 201 and len(e.get("photos", [])) == 2, (st, e.get("photos")))
check("...its scene still beside it", fetch(scene_url)[0] == 200, scene_url)

# --- on the posted entry (its author or an admin) -----------------------------------------
E = f"{A}/log/{e['id']}"
drawn = next(p for p in e["photos"] if p.get("scene"))
plain_in_entry = next(p for p in e["photos"] if not p.get("scene"))
check("the entry's photos say which one is a drawing", drawn and plain_in_entry, e["photos"])
st, _, body = raw(owner, f"{E}/photos/{drawn['id']}/scene")
check("its author reads the drawing's scene back from the entry", st == 200 and json.loads(body)["type"] == "excalidraw", st)
st, _, body = raw(owner, f"{E}/photos/{plain_in_entry['id']}/image")
check("...and a photo of it, to draw on", st == 200 and body[:2] == b"\xff\xd8", st)
st, _, _ = raw(owner, f"{E}/photos/{plain_in_entry['id']}/scene")
check("...a plain photo has no scene", st == 404, st)
st, _, _ = raw(member, f"{E}/photos/{drawn['id']}/scene")
check("another member (not an admin) cannot", st == 403, st)

NEW = json.dumps({"type": "excalidraw", "version": 2, "elements": [{"type": "ellipse", "id": "e1"}], "appState": {}, "files": {}}).encode()
pk = upload(owner, f"{A}/log/photos/upload", png(220, 160, (255, 255, 255)), "image/png")[1]
sk = upload(owner, f"{A}/log/scenes/upload", NEW, "application/json")[1]
st, changed = owner.api("POST", f"{E}/drawings", {"photo_key": pk, "scene_key": sk, "replace_id": drawn["id"]})
check("changing the entry's drawing keeps it in its place (same photo)", st == 200 and changed["id"] == drawn["id"] and changed["url"] != drawn["url"] and changed["scene"], (st, changed))
st, _, body = raw(owner, f"{E}/photos/{drawn['id']}/scene")
check("...its new scene is read back", st == 200 and json.loads(body)["elements"][0]["type"] == "ellipse", st)
for _ in range(20):
    if gone(scene_url) and gone(drawn["url"]):
        break
    time.sleep(0.25)
check("...the old picture and scene are removed", gone(scene_url) and gone(drawn["url"]), scene_url)
st, log = owner.api("GET", f"{A}/log")
entry = next(x for x in log["entries"] if x["id"] == e["id"])
check("...the entry still has its photos, in order", [p["id"] for p in entry["photos"]] == [p["id"] for p in e["photos"]], entry["photos"])

pk = upload(owner, f"{A}/log/photos/upload", png(220, 160, (255, 255, 255)), "image/png")[1]
sk = upload(owner, f"{A}/log/scenes/upload", NEW, "application/json")[1]
st, more = owner.api("POST", f"{E}/drawings", {"photo_key": pk, "scene_key": sk})
check("a new drawing joins the posted entry", st == 201 and more["scene"], (st, more))


def redraw(caption=None, **more):
    pk = upload(owner, f"{A}/log/photos/upload", png(220, 160, (255, 255, 255)), "image/png")[1]
    sk = upload(owner, f"{A}/log/scenes/upload", NEW, "application/json")[1]
    return owner.api("POST", f"{E}/drawings", {"photo_key": pk, "scene_key": sk, **more, **({} if caption is None else {"caption": caption})})


# What was marked on a vehicle comes as the caption.
st, marked = redraw("Rust (R) 2, filler (F) 1")
check("a new drawing takes its caption along", st == 201 and marked.get("caption") == "Rust (R) 2, filler (F) 1", (st, marked))
st, kept = redraw(replace_id=marked["id"])
check("changed without one, it keeps its caption", st == 200 and kept.get("caption") == "Rust (R) 2, filler (F) 1", (st, kept))
st, other = redraw("Rust (R) 3", replace_id=marked["id"])
check("...and takes another when one is sent", st == 200 and other.get("caption") == "Rust (R) 3", (st, other))
st, log = owner.api("GET", f"{A}/log")
entry = next(x for x in log["entries"] if x["id"] == e["id"])
check("...as the entry shows it", next(p for p in entry["photos"] if p["id"] == marked["id"])["caption"] == "Rust (R) 3", entry["photos"])
st, r = redraw("x" * 501)
check("a caption too long is refused", st == 400, (st, r))
st, r = owner.api("POST", f"{E}/drawings", {"photo_key": pk, "scene_key": sk, "replace_id": plain_in_entry["id"]})
check("a plain photo is not replaced as a drawing", st == 404, (st, r))
pk = upload(member, f"{A}/log/photos/upload", png(220, 160), "image/png")[1]
sk = upload(member, f"{A}/log/scenes/upload", NEW, "application/json")[1]
st, r = member.api("POST", f"{E}/drawings", {"photo_key": pk, "scene_key": sk})
check("another member (not an admin) cannot draw on someone's entry", st == 403, (st, r))

# --- on a quick log ----------------------------------------------------------------------
st, q = owner.api("POST", f"/v1/workshops/{slug}/quick-logs", {"body": ""})
Q = f"/v1/drafts/{q['id']}"
st, qn = drawing(owner, f"{Q}/photos/upload", f"{Q}/scenes/upload", f"{Q}/notes")
check("a quick log takes a drawing too", st == 201 and qn["photo"].get("scene") is True, (st, qn))
st, r = member.api("POST", f"{Q}/scenes/upload", {"content_type": "application/json", "size": 100})
check("...only from its author", st == 403, st)
q_scene = qn["photo"]["url"][: -len(".jpg")] + ".excalidraw"
st, r = owner.api("DELETE", f"/v1/notes/{qn['id']}")
# The files go in the background: give it a moment.
for _ in range(20):
    if gone(q_scene):
        break
    time.sleep(0.25)
check("removing the drawing removes its scene", st == 204 and gone(q_scene), (st, q_scene))
owner.api("DELETE", Q)

print("all drawing checks passed")
