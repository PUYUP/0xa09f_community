#!/usr/bin/env python3
"""
Profile photos: upload the way the browser does it (presign -> PUT straight
to storage -> confirm), the photo on every person in responses (comments,
the feed, messages, members, the profile), and removing it.
  python3 scripts/smoke_avatar.py
"""

import os
import struct
import sys
import time

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Browser, Member, check, fetch, gone, png, put  # noqa: E402


def upload(m, data, content_type="image/png"):
    st, up = m.api("POST", "/v1/me/avatar/upload", {"content_type": content_type, "size": len(data)})
    assert st == 200, (st, up)
    assert put(up["url"], data, up["headers"]) in (200, 204), "upload failed"
    return up["key"]


def size_of(url):
    st, ctype, body = fetch(url)
    w, h = struct.unpack(">II", body[16:24]) if body[:8] == b"\x89PNG\r\n\x1a\n" else (0, 0)
    return st, ctype, (w, h)


ana, ben = Member("avatar-ana"), Member("avatar-ben")
_, me = ana.api("GET", "/v1/me")
check("a new member has no photo", "avatar_url" not in me, me)

st, r = ana.api("POST", "/v1/me/avatar/upload", {"content_type": "image/svg+xml", "size": 100})
check("SVG is refused", st == 400 and r["error"] == "invalid_type", r)
st, r = ana.api("POST", "/v1/me/avatar/upload", {"content_type": "image/png", "size": 6 << 20})
check("files over 5 MB are refused", st == 400 and r["error"] == "too_large", r)

ben_key = upload(ben, png(100, 100))
st, r = ana.api("PUT", "/v1/me/avatar", {"key": ben_key})
check("someone else's upload is refused", st == 400 and r["error"] == "invalid_key", r)
st, r = ana.api("PUT", "/v1/me/avatar", {"key": "profiles/1/../../secrets"})
check("arbitrary keys are refused", st == 400, r)
fake = b"<svg xmlns='http://www.w3.org/2000/svg'><script>alert(1)</script></svg>".ljust(200, b" ")
st, r = ana.api("PUT", "/v1/me/avatar", {"key": upload(ana, fake)})
check("a file that only claims to be an image is refused", st == 400 and r["error"] == "invalid_image", r)

key = upload(ana, png(600, 300))
st, r = ana.api("PUT", "/v1/me/avatar", {"key": key})
check("the upload becomes the profile photo", st == 200 and r.get("avatar_url") and r.get("avatar_small_url"), (st, r))
big, small = r["avatar_url"], r["avatar_small_url"]
check("the photo is a public 256x256 PNG", size_of(big) == (200, "image/png", (256, 256)), size_of(big))
check("...with a 128x128 copy for small places", size_of(small) == (200, "image/png", (128, 128)), size_of(small))
st, r = ana.api("PUT", "/v1/me/avatar", {"key": key})
check("an upload can be used only once", st == 400 and r["error"] == "upload_missing", r)

# --- the photo goes wherever ana is shown ---------------------------------------------
_, prof = ben.api("GET", "/v1/profiles/" + ana.handle)
check("the public profile carries the large photo", prof.get("avatar_url") == big, prof)
_, w = ana.api("POST", "/v1/workshops", {"name": "Avatar Lab", "visibility": "public"})
slug = w["slug"]
_, inv = ana.api("POST", "/v1/workshops/%s/invitations" % slug, {"email": ben.email, "role": "member"})
ben.api("POST", "/v1/invitations/%d/accept" % inv["id"])
_, members = ben.api("GET", "/v1/workshops/%s/members" % slug)
by = {m["handle"]: m for m in members["members"]}
check("the members list carries the photo (and none for ben)", by[ana.handle].get("avatar_url") == small and "avatar_url" not in by[ben.handle], members)
st, a = ana.api("POST", "/v1/workshops/%s/assets" % slug, {"kind": "device", "name": "Avatar radio"})
assert st in (200, 201), (st, a)
st, c = ben.api("POST", "/v1/assets/%d/comments" % a["id"], {"body": "Nice radio"})
assert st in (200, 201), (st, c)
ana.api("POST", "/v1/assets/%d/comments" % a["id"], {"body": "Thanks", "parent_id": c["id"]})
_, cs = ben.api("GET", "/v1/assets/%d/comments" % a["id"])
authors = {}
def walk(items):
    for x in items:
        if x.get("author"):
            authors[x["author"]["handle"]] = x["author"]
        walk(x.get("replies") or [])
walk(cs.get("comments") or [])
check("comments carry their author's photo", authors.get(ana.handle, {}).get("avatar_url") == small and "avatar_url" not in authors.get(ben.handle, {}), cs)
_, feed = ben.api("GET", "/v1/workshops/%s/feed" % slug)
actors = [i["actor"] for i in feed.get("items", []) if i.get("actor", {}).get("handle") == ana.handle]
check("the feed carries the actor's photo", actors and all(x.get("avatar_url") == small for x in actors), feed)
st, conv = ben.api("POST", "/v1/conversations", {"to": ana.handle, "body": "Hello Ana"})
assert st in (200, 201), (st, conv)
_, inbox = ben.api("GET", "/v1/conversations")
check("the inbox carries the other person's photo", any((x.get("other") or {}).get("avatar_url") == small for x in inbox["conversations"]), inbox)
_, one = ana.api("GET", "/v1/conversations/%d" % conv["id"])
check("a conversation carries the senders' photos (ben has none)", one["other"]["handle"] == ben.handle and "avatar_url" not in one["other"], one)

# --- the web pages --------------------------------------------------------------------
b = Browser()
b.login(ana)
st, _, html = b.get("/settings/profile")
check("Settings shows the photo with Remove", st == 200 and small.split("/")[-1].replace("-sm", "") in html and "Remove photo" in html, st)
st, _, html = b.get("/u/" + ana.handle)
check("the profile page shows the photo (and in og:image)", st == 200 and 'property="og:image" content="' + big in html, st)
st, _, html = b.get("/w/%s/members" % slug)
check("the members page shows the photo", st == 200 and small in html, st)

# --- replacing and removing -----------------------------------------------------------
st, r = ana.api("PUT", "/v1/me/avatar", {"key": upload(ana, png(300, 300, (20, 120, 220)))})
check("replacing the photo gives a new URL", st == 200 and r["avatar_url"] != big, r)
time.sleep(1)
check("the previous photo files are removed", gone(big) and gone(small), big)
new_big = r["avatar_url"]
st, loc, _ = b.post("/settings/profile?/removePhoto")
_, me = ana.api("GET", "/v1/me")
time.sleep(1)
check("removing the photo (web) goes back to the initial and deletes the file", st in (200, 303) and "avatar_url" not in me and gone(new_big), (st, me))

print("\nall avatar checks passed")
