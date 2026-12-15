#!/usr/bin/env python3
"""
End-to-end check of posts: photos with a caption, on a profile (seen by
everyone) or in a workshop (seen as the workshop is), with likes, #tags,
comments, reports, the Feed and the profile's grid.

  python3 scripts/smoke_posts.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, fetch, gone, png, put  # noqa: E402

a, b, outsider = Member("psa"), Member("psb"), Member("pso")
u = secrets.token_hex(3)
st, wp = a.api("POST", "/v1/workshops", {"name": f"Post Private {u}", "description": "", "visibility": "private"})


def upload(m, n=1):
    keys = []
    for i in range(n):
        img = png(80 + i, 70, (20 * i, 120, 200))
        st, up = m.api("POST", "/v1/posts/photos/upload", {"content_type": "image/png", "size": len(img)})
        assert st == 200, (st, up)
        put(up["url"], img, up["headers"])
        keys.append(up["key"])
    return keys


st, r = a.api("POST", "/v1/posts", {"caption": "Nothing to see", "photo_keys": []})
check("a post needs a photo", st == 400, (st, r))
st, r = a.api("POST", "/v1/posts", {"caption": "x", "photo_keys": ["k"] * 101})
check("...and has at most 100", st == 400 and "100" in r.get("message", ""), (st, r))
st, r = a.api("POST", "/v1/posts", {"caption": "x", "photo_keys": ["tmp/post-photo/1/nope"]})
check("...that were uploaded by the poster", st == 400, (st, r))

st, p = a.api("POST", "/v1/posts", {"caption": f"Recapped the whole board today #recap{u} #Tubes", "photo_keys": upload(a, 3),
                                    "photo_captions": ["Before", "", "After"]})
check("a post on one's profile", st == 201 and p.get("id"), (st, p))
P = f"/v1/posts/{p['id']}"
st, post = call("GET", API + P)
check("everyone sees it, signed out too", st == 200 and post["caption"].startswith("Recapped") and post["workshop"] is None
      if "workshop" in post else st == 200, (st, post))
check("...with its photos in order, captions kept", [x["caption"] for x in post["photos"]] == ["Before", "", "After"] and post["photos"][0]["thumb_url"], post.get("photos"))
check("...its #tags", sorted(t["name"] for t in post.get("tags", [])) == sorted([f"recap{u}", "tubes"]), post.get("tags"))
check("...and who made it", post["author"]["handle"] == a.handle and not post["can_edit"], post.get("author"))
st, mine = a.api("GET", P)
check("its author may change and delete it", mine["can_edit"] and mine["can_delete"], mine)
st, r = b.api("PATCH", P, {"caption": "hijack"})
check("nobody else may change it", st == 403, st)
st, _ = a.api("PATCH", P, {"caption": f"Recapped the board #recap{u}"})
st, post = call("GET", API + P)
check("its author edits the caption (tags follow)", post["caption"] == f"Recapped the board #recap{u}" and post.get("edited_at")
      and [t["name"] for t in post.get("tags", [])] == [f"recap{u}"], post)

# changing its photos: order, captions, remove one, add one (one save)
ids = [x["id"] for x in post["photos"]]
gone_url = post["photos"][1]["url"]
new_key = upload(a)[0]
st, r = a.api("PATCH", P, {"caption": post["caption"], "photos": [
    {"id": ids[2], "caption": "After, now the cover"}, {"key": new_key, "caption": "Added later"}, {"id": ids[0], "caption": "Before"}]})
check("its author changes its photos in one save", st == 204, (st, r))
st, post = call("GET", API + P)
check("...in the new order, with their captions", [x["caption"] for x in post["photos"]] == ["After, now the cover", "Added later", "Before"]
      and post["photos"][0]["id"] == ids[2] and post["photos"][2]["id"] == ids[0], post["photos"])
check("...the one left out is removed, with its file", ids[1] not in [x["id"] for x in post["photos"]] and gone(gone_url), gone_url)
st, grid = call("GET", API + f"/v1/profiles/{a.handle}/posts")
check("...and the profile shows the new cover", grid["posts"][0]["cover_thumb_url"] == post["photos"][0]["thumb_url"] and grid["posts"][0]["photos"] == 3, grid["posts"][0])
st, r = a.api("PATCH", P, {"caption": "x", "photos": []})
check("a post keeps at least one photo", st == 400, (st, r))
st, r = a.api("PATCH", P, {"caption": "x", "photos": [{"id": ids[2]}, {"id": ids[2]}]})
check("...each photo once", st == 400, (st, r))
st, other = b.api("POST", "/v1/posts", {"caption": "mine", "photo_keys": upload(b)})
oid = call("GET", API + f"/v1/posts/{other['id']}")[1]["photos"][0]["id"]
st, r = a.api("PATCH", P, {"caption": "x", "photos": [{"id": oid}]})
check("...and only its own photos", st == 400, (st, r))
b.api("DELETE", f"/v1/posts/{other['id']}")
st, r = a.api("PATCH", P, {"caption": "x", "photos": [{"key": new_key}]})
check("...an upload is used once", st == 400, (st, r))

st, r = call("GET", API + f"/v1/tags/recap{u}?kind=post")
check("it is listed on its tag", st == 200 and r["counts"]["posts"] == 1 and r["items"][0]["post"]["id"] == p["id"], r)

# likes, comments, notifications
st, _ = b.api("POST", P + "/like")
check("people like it", st == 204 and call("GET", API + P)[1]["likes"] == 1 and b.api("GET", P)[1]["liked"], st)
b.api("DELETE", P + "/like")
check("...and unlike it", call("GET", API + P)[1]["likes"] == 0, "")
b.api("POST", P + "/like")
st, c1 = b.api("POST", P + "/comments", {"body": "Lovely work"})
check("people comment on it", st == 201, (st, c1))
st, th = call("GET", API + P + "/comments")
check("...in its thread", [x["id"] for x in th["comments"]] == [c1["id"]], th)
st, r2 = a.api("POST", P + "/comments", {"parent_id": c1["id"], "body": "Thanks!"})
check("...and reply", st == 201, (st, r2))
kinds = lambda m: [n["kind"] for n in m.api("GET", "/v1/notifications?filter=all")[1]["notifications"]]
check("its author hears about comments", "comment.on_post" in kinds(a), kinds(a))
check("...and the commenter about the reply", "comment.reply" in kinds(b), kinds(b))
st, n = a.api("GET", "/v1/notifications?filter=all")
url = next((x.get("url", "") for x in n["notifications"] if x["kind"] == "comment.on_post"), "")
check("...which opens the post at the comment", url.startswith(f"/p/{p['id']}#comment-"), url)
st, _ = a.api("POST", f"/v1/comments/{c1['id']}/pin")
check("its author pins a comment on it", st in (200, 204), st)
st, _ = a.api("POST", f"/v1/comments/{c1['id']}/hide")
st2, th = b.api("GET", P + "/comments")
check("...and hides one", st in (200, 204), st)
a.api("DELETE", f"/v1/comments/{c1['id']}/hide")
st, _ = outsider.api("POST", P + "/report", {"reason": "spam?"})
check("anyone signed in reports it", st == 204, st)

# the Feed and the profile
st, feed = call("GET", API + "/v1/feed?show=post")
fp = next((i for i in feed["items"] if i.get("post", {}).get("id") == p["id"]), None)
check("it shows in the Feed (filter: posts)", fp and fp["type"] == "post" and len(fp["post"]["photos"]) == 3 and fp["actor"]["handle"] == a.handle, fp)
st, feed = call("GET", API + "/v1/feed")
check("...and among everything", any(i.get("post", {}).get("id") == p["id"] for i in feed["items"]), "")
st, grid = call("GET", API + f"/v1/profiles/{a.handle}/posts")
check("its author's profile lists it, with a cover", st == 200 and grid["posts"][0]["id"] == p["id"] and grid["posts"][0]["cover_thumb_url"] and grid["posts"][0]["photos"] == 3, grid)

# in a private workshop: its people only
st, r = b.api("POST", "/v1/posts", {"caption": "x", "workshop": wp["slug"], "photo_keys": upload(b)})
check("only people who add to a workshop post in it", st == 403, (st, r))
st, targets = a.api("GET", "/v1/me/post-targets")
check("one's workshops are where one may post", any(w["slug"] == wp["slug"] for w in targets["workshops"]), targets)
st, q = a.api("POST", "/v1/posts", {"caption": f"Bench secret #secret{u}", "workshop": wp["slug"], "photo_keys": upload(a)})
check("a post in a workshop", st == 201, (st, q))
Q = f"/v1/posts/{q['id']}"
check("...seen by its people", a.api("GET", Q)[0] == 200 and a.api("GET", Q)[1]["workshop"]["slug"] == wp["slug"], "")
check("...not by others", call("GET", API + Q)[0] == 404 and outsider.api("GET", Q)[0] == 404, "")
check("...nor its tag", call("GET", API + f"/v1/tags/secret{u}")[0] == 404, "")
check("...nor on the profile, for others", [x["id"] for x in call("GET", API + f"/v1/profiles/{a.handle}/posts")[1]["posts"]] == [p["id"]], "")
st, r = outsider.api("POST", Q + "/comments", {"body": "let me in"})
check("...nor can they comment on it", st == 404, st)

# the web
web = Browser()
st, _, html = web.get(f"/p/{p['id']}")
check("web: the post page, for visitors", st == 200 and "Recapped the board" in html and a.handle in html, st)
st, _, html = web.get(f"/u/{a.handle}")
check("web: the profile shows its posts", st == 200 and f'href="/p/{p["id"]}"' in html, st)
mb = Browser()
mb.login(b)
st, loc, _ = mb.post(f"/p/{p['id']}?/comment", post_id=str(p["id"]), asset_id="0", entry_id="0", parent_id="0", body="Posted from the page")
check("web: a comment written on the post's page (no JavaScript)", any(x["body"] == "Posted from the page" for x in call("GET", API + P + "/comments")[1]["comments"]), (st, loc))
ma = Browser()
ma.login(a)
cur = call("GET", API + P)[1]["photos"]
st, loc, _ = ma.post(f"/p/{p['id']}/edit", caption=f"Recapped the board #recap{u}",
                     photo=[f"id:{cur[2]['id']}", f"id:{cur[0]['id']}"], photo_caption=["Before, first again", "After"])
cur2 = call("GET", API + P)[1]["photos"]
check("web: the edit page saves order and captions (no JavaScript)", st == 303 and loc.endswith(f"/p/{p['id']}")
      and [x["id"] for x in cur2] == [cur[2]["id"], cur[0]["id"]] and cur2[0]["caption"] == "Before, first again", (st, loc, cur2))
st, _, html = mb.get(f"/p/{p['id']}/edit")
check("web: only its author opens the edit page", st == 403, st)
st, ph2 = b.api("POST", "/v1/posts/photos", {"key": upload(b)[0]})
st, loc, _ = mb.post("/p/new", caption="From the form", workshop="", photo=f"id:{ph2['id']}", photo_caption="One caption")
newp = call("GET", API + loc.replace("/p/", "/v1/posts/"))[1] if loc.startswith("/p/") else {}
check("web: sharing from the form keeps each photo's caption", st == 303 and newp.get("photos", [{}])[0].get("caption") == "One caption", (st, loc))
if newp:
    b.api("DELETE", f"/v1/posts/{newp['id']}")
st, loc, _ = mb.post(f"/p/{p['id']}?/likePost", post_id=str(p["id"]), on="0")
check("web: unliking from the page", call("GET", API + P)[1]["likes"] == 0, st)
st, _, html = web.get(f"/p/{q['id']}")
check("web: a private workshop's post is not found", st == 404, st)

# deleting: its files go too
photo_url = post["photos"][0]["url"]
check("its photo is stored", fetch(photo_url)[0] == 200, photo_url)
st, _ = b.api("DELETE", P)
check("nobody else deletes it", st == 403, st)
st, _ = a.api("DELETE", P)
check("its author deletes it", st == 204 and call("GET", API + P)[0] == 404, st)
check("...and its photos are gone", gone(photo_url), photo_url)
check("...and its tag", call("GET", API + f"/v1/tags/recap{u}")[0] == 404, "")
st, _ = a.api("DELETE", Q)

# photos are processed a few at a time: the order still holds
st, many = a.api("POST", "/v1/posts", {"caption": "eight", "photo_keys": upload(a, 8), "photo_captions": [str(i) for i in range(8)]})
got = [x["caption"] for x in call("GET", API + f"/v1/posts/{many['id']}")[1]["photos"]]
check("many photos keep their order", st == 201 and got == [str(i) for i in range(8)], got)
a.api("DELETE", f"/v1/posts/{many['id']}")

# photos processed as they are uploaded; the post takes them by id
def processed(m, n=1):
    ids = []
    for k in upload(m, n):
        st, ph = m.api("POST", "/v1/posts/photos", {"key": k})
        assert st == 201 and ph.get("id") and ph.get("thumb_url"), (st, ph)
        ids.append(ph["id"])
    return ids
pids = processed(a, 3)
st, r = a.api("POST", "/v1/posts", {"caption": "by id", "photo_ids": pids, "photo_captions": ["x", "y", "z"]})
got = [x["caption"] for x in call("GET", API + f"/v1/posts/{r['id']}")[1]["photos"]] if st == 201 else []
check("photos processed on upload make a post, in order", st == 201 and got == ["x", "y", "z"], (st, got))
st2, r2 = a.api("POST", "/v1/posts", {"caption": "again", "photo_ids": pids[:1]})
check("...each once", st2 == 400 and r2.get("error") == "photo_gone", (st2, r2))
bids = processed(b)
st2, r2 = a.api("POST", "/v1/posts", {"caption": "theirs", "photo_ids": bids})
check("...and only one's own", st2 == 400, (st2, r2))
more = processed(a)
st2, _ = a.api("PATCH", f"/v1/posts/{r['id']}", {"caption": "by id", "photos": [{"id": more[0], "caption": "new first"}, {"id": pids[0], "caption": "x"}]})
got = [x["caption"] for x in call("GET", API + f"/v1/posts/{r['id']}")[1]["photos"]]
check("an edit takes photos processed on upload too", st2 == 204 and got == ["new first", "x"], (st2, got))
a.api("DELETE", f"/v1/posts/{r['id']}")

# Text pasted from elsewhere: &nbsp; between every word.
st, nb = a.api("POST", "/v1/posts", {"caption": "<p>This&nbsp;55-year-old&nbsp;Heathkit&nbsp;TR-123&#160;R&amp;D</p>", "photo_keys": upload(a)})
st, nbp = call("GET", API + f"/v1/posts/{nb['id']}")
check("non-breaking spaces are stored as plain spaces", st == 200 and nbp["caption"] == "<p>This 55-year-old Heathkit TR-123 R&amp;D</p>", (st, nbp.get("caption")))
st, _, html = Browser().get(f"/p/{nb['id']}")
title = html.split("<title>", 1)[1].split("</title>", 1)[0] if "<title>" in html else ""
check("...and the page title has words, not entities", st == 200 and "&amp;nbsp;" not in title and "nbsp" not in title
      and title.startswith("This 55-year-old Heathkit TR-123 R&amp;D"), title)
a.api("DELETE", f"/v1/posts/{nb['id']}")

print("all post checks passed")
