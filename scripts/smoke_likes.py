#!/usr/bin/env python3
"""
End-to-end check of like notifications: a like on a post, a logbook entry
or a comment tells its author, in the app only. Likes on one thing are one
line while unread ("Budi and 1 other liked your post."), and the bell counts
that line once; once read, new likes start a new line. A like taken back
before it is seen takes its notification with it, and liking again later
does not notify twice. Every photo also gets its four sizes.

  python3 scripts/smoke_likes.py

Needs auth, api and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Member, check, count_mails, fetch, png, put  # noqa: E402

author, b, c, d = Member("lka"), Member("lkb"), Member("lkc"), Member("lkd")
u = secrets.token_hex(3)


def notes(m, filter_="unread"):
    st, r = m.api("GET", "/v1/notifications?filter=" + filter_)
    assert st == 200, (st, r)
    return r["notifications"]


def unread(m):
    st, r = m.api("GET", "/v1/notifications/count")
    assert st == 200, (st, r)
    return r["unread_count"]


def likes(m, kind):
    return [n for n in notes(m) if n["kind"] == kind]


def read_all(m):
    ids = [i for n in notes(m) for i in n["ids"]]
    if ids:
        m.api("POST", "/v1/notifications/bulk", {"action": "read", "ids": ids})


# --- a post --------------------------------------------------------------------------------------
img = png(900, 600, (40, 120, 200))
st, up = author.api("POST", "/v1/posts/photos/upload", {"content_type": "image/png", "size": len(img)})
put(up["url"], img, up["headers"])
st, post = author.api("POST", "/v1/posts", {"caption": f"Likes {u}", "photo_keys": [up["key"]]})
assert st == 201, (st, post)
P = f"/v1/posts/{post['id']}"
st, full = author.api("GET", P)
thumb = full["photos"][0]["thumb_url"]
sizes = [fetch(thumb.replace("-thumb.jpg", s))[0] for s in ("-sm.jpg", "-md.jpg")]
check("a new photo is stored in its small and medium sizes too", sizes == [200, 200], sizes)

mails = count_mails(author.email)
author.api("POST", P + "/like")
check("liking your own post tells nobody", unread(author) == 0, unread(author))
b.api("POST", P + "/like")
n = likes(author, "like.on_post")
check("a like tells the post's author", len(n) == 1 and n[0]["text"] == f"{b.name} liked your post." and n[0]["url"] == f"/p/{post['id']}", n)
c.api("POST", P + "/like")
n = likes(author, "like.on_post")
check("likes on one post are one line", len(n) == 1 and n[0]["text"] == f"{c.name} and 1 other liked your post." and n[0]["count"] == 2, n)
check("the bell counts the line once", unread(author) == 1, unread(author))
check("likes send no email", count_mails(author.email) == mails, count_mails(author.email))

c.api("DELETE", P + "/like")
n = likes(author, "like.on_post")
check("a like taken back before it is seen is gone from the line", len(n) == 1 and n[0]["text"] == f"{b.name} liked your post.", n)

read_all(author)
check("read: the bell is back to 0", unread(author) == 0, unread(author))
d.api("POST", P + "/like")
n = likes(author, "like.on_post")
check("after reading, a new like starts a new line", len(n) == 1 and n[0]["text"] == f"{d.name} liked your post." and unread(author) == 1, n)
b.api("DELETE", P + "/like")
b.api("POST", P + "/like")
n = likes(author, "like.on_post")
check("liking again after the like was seen does not notify twice", len(n) == 1 and n[0]["count"] == 1, n)
read_all(author)

# --- a logbook entry and a comment ---------------------------------------------------------------
st, w = author.api("POST", "/v1/workshops", {"name": f"Like Bench {u}", "description": "", "visibility": "public"})
st, dev = author.api("POST", f"/v1/workshops/{w['slug']}/assets", {"kind": "device", "name": f"Braun {u}", "first_entry": "Dial lamp out."})
D = f"/v1/assets/{dev['id']}"
entry = author.api("GET", D)[1]["log"][0]
b.api("POST", f"{D}/log/{entry['id']}/like")
c.api("POST", f"{D}/log/{entry['id']}/like")
n = likes(author, "like.on_entry")
check("likes on an entry are one line with a link to it",
      len(n) == 1 and n[0]["text"] == f"{c.name} and 1 other liked your logbook entry on Braun {u}."
      and n[0]["url"].endswith(f"/{dev['id']}/log/{entry['id']}"), n)

st, cm = author.api("POST", f"{D}/comments", {"entry_id": entry["id"], "body": "The 47uF was dry."})
b.api("POST", f"/v1/comments/{cm['id']}/like")
n = likes(author, "like.on_comment")
check("a like on a comment tells its author, linking to the comment",
      len(n) == 1 and n[0]["text"] == f"{b.name} liked your comment on Braun {u}." and n[0]["url"].endswith(f"#comment-{cm['id']}"), n)
check("the bell counts one line per post, entry or comment", unread(author) == 2, unread(author))

st, r = author.api("GET", "/v1/notification-settings")
kinds = {p["kind"]: p for p in r["settings"]}
check("the like kinds are listed without an email switch",
      all(k in kinds and not kinds[k]["email_available"] for k in ("like.on_post", "like.on_entry", "like.on_comment")), st)

print("smoke_likes: all checks passed")
