#!/usr/bin/env python3
"""
An item only for the workshop's people, in a workshop everyone may look at: it
is nowhere a visitor looks, its page answers "not found", and its people see
it as always. Opened up, it is back everywhere.
  python3 scripts/smoke_people_only.py
"""
import json
import os
import re
import secrets
import sys
import time
import urllib.parse

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, count_mails  # noqa: E402

owner, mate, visitor = Member("ponly"), Member("pmate"), Member("pvis")
tag = secrets.token_hex(4)
WORD = f"zq{tag}"
st, w = owner.api("POST", "/v1/workshops", {"name": f"Quiet Bench {tag}", "description": "", "visibility": "public"})
slug, W = w["slug"], f"/v1/workshops/{w['slug']}"
owner.api("POST", f"{W}/invitations", {"email": mate.email, "role": "viewer"})
inv = mate.api("GET", "/v1/invitations")[1]["invitations"][0]
mate.api("POST", f"/v1/invitations/{inv['id']}/accept")
name = lambda m: m.api("GET", "/v1/me")[1]["handle"]
add = lambda **k: owner.api("POST", f"{W}/assets", k)[1]
# One that stays public beside it, so that lists and totals have something to show.
open_ = add(kind="device", name=f"Open radio {WORD}", brand="Quietone", model=f"Q{tag}", first_entry=f"On the bench. {WORD} #t{tag}")
st, item = owner.api("POST", f"{W}/assets", {"kind": "device", "name": f"Customer amp {WORD}", "brand": "Quietone", "model": f"Q{tag}", "notes": f"Hums. #t{tag}",
                                             "first_entry": f"Came in humming. {WORD} #t{tag}"})
meter = add(kind="tool", name=f"Meter {tag}")
D = f"/v1/assets/{item['id']}"
check("an item is for everyone who sees the workshop unless it says otherwise", st == 201 and "people_only" not in item, item)
st, e = owner.api("POST", f"{D}/log", {"body": f"Recapped. {WORD} #t{tag}", "tool_ids": [meter["id"]], "title": f"Recap {WORD}"})
owner.api("POST", f"/v1/assets/{open_['id']}/log", {"body": "Cleaned.", "tool_ids": [meter["id"]]})
owner.api("POST", f"{D}/help", {"note": f"Where does the hum come from? {WORD}"})
st, cm = visitor.api("POST", f"{D}/comments", {"body": f"Check the ground. {WORD}"})
check("a visitor may comment while it is open", st == 201, (st, cm))
visitor.api("POST", f"{D}/follow")
visitor.api("POST", f"{D}/log/{e['id']}/like")
sheet = owner.api("POST", f"{D}/readings", {"name": "Rails", "rows": [{"label": "+5 V", "before": "4.2"}]})

M = f"/v1/models/quietone/q{tag}"
LISTS = {  # where it may turn up, and how to tell
    "workshop's list": f"{W}/assets?kind=device",
    "workshop's feed": f"{W}/feed",
    "workshop's logbook": f"{W}/logbook",
    "feed": "/v1/feed",
    "search": f"/v1/search?q={WORD}",
    "workshop's search": f"{W}/assets?q={WORD}",
    "tag": f"/v1/tags/t{tag}",
    "help": "/v1/help",
    "model page": M,
    "tool's uses": f"/v1/assets/{meter['id']}/used-in",
    "profile": f"/v1/profiles/{name(owner)}",
    "commenter's profile": f"/v1/profiles/{name(visitor)}",
}
ONLY = f'"{item["name"]}"'  # its name as JSON has it


def at(path, who=None):
    st, r = who.api("GET", path) if who else call("GET", API + path)
    check(f"GET {path.split('?')[0]}", st == 200, (st, r))
    return r


def shown(who=None):
    found = {k for k, p in LISTS.items() if ONLY in json.dumps(at(p, who), ensure_ascii=False)}
    page = at(LISTS["feed"], who)
    for _ in range(5):  # other tests write to the feed at the same time: look further down
        if "feed" in found or not page["has_more"]:
            break
        page = at(f"/v1/feed?before={urllib.parse.quote(str(page['before']))}", who)
        if ONLY in json.dumps(page, ensure_ascii=False):
            found.add("feed")
    return found


PLACES = {k for k in LISTS if k not in ("profile", "commenter's profile")}
check("open: visitors find it everywhere", shown() >= PLACES, PLACES - shown())
before = {k: at(p) for k, p in LISTS.items()}
url = f"/w/{slug}/repairs/{item['id']}"


def sitemap():
    return any(x["path"] == url for s in at("/v1/sitemap")["sections"] if s["name"] == "items" for n in range(1, s["files"] + 1) for x in at(f"/v1/sitemap/items/{n}")["pages"])


check("...and in the sitemap", sitemap())

# ---- kept to its people
st, r = owner.api("PATCH", D, {"people_only": True})
check("only for the workshop's people", st == 200 and r["people_only"] is True, (st, r))
check("...and it stays so when something else changes", owner.api("PATCH", D, {"notes": f"Hums at 50 Hz. #t{tag}"})[1].get("people_only") is True)
for who, label in ((None, "signed out"), (visitor, "signed in, also who commented and follows it")):
    check(f"nowhere for a visitor ({label})", shown(who) == set(), shown(who))
    for p in ("", "/log", f"/log/{e['id']}", "/comments", "/story", "/log/photos", "/readings", "/checklists", "/jobs", "/used-in", "/parts-used"):
        st, r = who.api("GET", D + p) if who else call("GET", API + D + p)
        check(f"...not found: {p or 'its page'}", st == 404 and WORD not in json.dumps(r), (st, r))
for method, p, body in (("POST", "/comments", {"body": "Me again"}), ("POST", "/follow", None), ("POST", f"/log/{e['id']}/like", None), ("POST", "/help", {"note": "x"}), ("GET", "/export?as=pdf", None)):
    st, _ = visitor.api(method, D + p, body)
    check(f"...nor {method} {p}", st == 404, st)
other = [(m, p, visitor.api(m, f"/v1/comments/{cm['id']}{p}", b)) for m, p, b in (("POST", "/like", None), ("PATCH", "", {"body": "x"}), ("POST", "/report", {"reason": "x"}))]
check("its comments are not reached by their own address", all(r[2][0] == 404 and r[2][1]["error"] == "not_found" for r in other), other)

s, b = at(LISTS["search"]), before["search"]
check("totals do not tell of it either", s["counts"]["items"] == b["counts"]["items"] - 1 and s["counts"]["entries"] < b["counts"]["entries"], (s["counts"], b["counts"]))
check("...nor the workshop's", at(f"{W}/assets")["counts"]["device"] == 1 and owner.api("GET", f"{W}/assets")[1]["counts"]["device"] == 2)
t, b = at(LISTS["tag"]), before["tag"]
check("...nor the tag's", t["counts"]["entries"] < b["counts"]["entries"], (t["counts"], b["counts"]))
m, b = at(M), before["model page"]
check("...nor the model's", len(m["items"]) == 1 and len(b["items"]) == 2, m)
check("...nor the tool's", len(at(LISTS["tool's uses"])["used_in"]) == 1 and len(before["tool's uses"]["used_in"]) == 2 and at(f"/v1/assets/{meter['id']}")["used_in_total"] == 1)
check("...nor the sitemap", not sitemap())
check("...nor the list of what one follows", ONLY not in json.dumps(at("/v1/follows", visitor), ensure_ascii=False), at("/v1/follows", visitor))

# ---- and its people
for who, label in ((owner, "owner"), (mate, "a viewer among its people")):
    got = shown(who)
    check(f"{label} finds it as always", got >= PLACES, PLACES - got)
    check("...and its page says for whom it is", who.api("GET", D)[1].get("people_only") is True)

# ---- nobody hears of it
unread = lambda who: [n["text"] for n in who.api("GET", "/v1/notifications?filter=all")[1]["notifications"]]
had, mails = len(unread(visitor)), count_mails(visitor.email)
st, r = owner.api("POST", f"{D}/comments", {"body": f"Thanks @{name(visitor)}, it was the ground.", "parent_id": cm["id"]})
owner.api("POST", f"{D}/log", {"body": "Fixed the ground.", "title": "Ground"})
owner.api("POST", f"{D}/help", {"note": "And the crackle?"})
time.sleep(3.5)
check("a reply, a mention, news and a call for help reach only who may look", st == 201 and len(unread(visitor)) == had and count_mails(visitor.email) == mails, (unread(visitor)[:3], had))

# ---- added so from the start; parts are so anyway
st, secret = owner.api("POST", f"{W}/assets", {"kind": "project", "name": f"Surprise {WORD}", "people_only": True, "first_entry": f"Started. {WORD}"})
check("added for the people only", st == 201 and secret["people_only"] and call("GET", API + f"/v1/assets/{secret['id']}")[0] == 404 and f"Surprise {WORD}" not in json.dumps(at("/v1/feed")))
part = add(kind="part", name="EL84", quantity=1, people_only=True)
check("a part has no such choice", "people_only" not in part, part)

# ---- on the site
site, anon = Browser(), Browser()
site.login(owner)
page = f"/w/{slug}/repairs/{item['id']}"
st, _, html = site.get(page)
check("web: its page says for whom it is, and is not for search engines", st == 200 and "Workshop only" in html and "noindex" in html, st)
check("web: so does the list", "Workshop only" in site.get(f"/w/{slug}/repairs")[2])
check("web: visitors get not found, and a list without it", anon.get(page)[0] == 404 and anon.get(f"{page}/story")[0] == 404 and item["name"] not in anon.get(f"/w/{slug}/repairs")[2])
st, _, html = site.get(f"{page}/edit")
check("web: the form asks who can see it", st == 200 and "Who can see it" in html and re.search(r'name="people_only" value="1"[^>]*checked', html) is not None, st)
st, loc, _ = site.post(f"{page}/edit?/save", name=item["name"], kind="device", people_only="0", status="received")
check("web: ...and changes it", st == 303 and "people_only" not in owner.api("GET", D)[1], (st, loc))
site.post(f"{page}/edit?/save", name=item["name"], kind="device", people_only="1", status="received")
check("web: ...both ways", owner.api("GET", D)[1].get("people_only") is True)

# ---- open again
st, r = owner.api("PATCH", D, {"people_only": False, "notes": f"Hums. #t{tag}", "brand": "Quietone", "model": f"Q{tag}"})
check("opened up again: back everywhere", st == 200 and "people_only" not in r and shown() >= PLACES, PLACES - shown())
check("...with the comments under it", call("GET", API + D + "/comments")[0] == 200 and visitor.api("POST", f"/v1/comments/{cm['id']}/like")[0] in (200, 204))

print("\nAll checks of items for the workshop's people passed.")
