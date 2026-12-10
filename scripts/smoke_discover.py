#!/usr/bin/env python3
"""
Discover: other people's workshops to look around in. Public ones for
everyone, "members" ones for signed-in people, never private ones, never
your own. There is no join: membership is by invitation only.
  python3 scripts/smoke_discover.py
"""

import os
import re
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

owner, visitor = Member("downer"), Member("dvisitor")
tag = secrets.token_hex(3)


def make(name, visibility):
    st, w = owner.api("POST", "/v1/workshops", {"name": f"{name} {tag}", "description": "", "visibility": visibility})
    assert st == 201, (st, w)
    return w["slug"]


private, members_only, public = make("Hidden Bench", "private"), make("Club Bench", "members"), make("Open Bench", "public")


def slugs(r):
    return {w["slug"] for w in r["workshops"]}


# Newest first, so this run's workshops are on page 1.
st, r = call("GET", API + "/v1/discover/workshops")
check("signed out: public workshops are listed", st == 200 and public in slugs(r), st)
check("signed out: 'members' and private ones are not", members_only not in slugs(r) and private not in slugs(r), slugs(r) & {members_only, private})
check("each card says who owns it, never by email", all(w.get("owner_name") for w in r["workshops"]) and owner.email not in str(r), st)
check("pagination is described", r["page"] == 1 and r["per_page"] == 24 and r["total"] >= 1, {k: r[k] for k in ("page", "per_page", "total")})

st, r = visitor.api("GET", "/v1/discover/workshops")
check("signed in: public and 'members' workshops are listed", st == 200 and {public, members_only} <= slugs(r), st)
check("signed in: private ones never are", private not in slugs(r), st)

st, r = owner.api("GET", "/v1/discover/workshops")
check("your own workshops are not in Discover (they are under Yours)", not ({public, members_only, private} & slugs(r)), st)

st, r = call("GET", API + "/v1/discover/workshops?page=abc")
check("a bad page number is refused", st == 400, st)
st, r = call("GET", API + "/v1/discover/workshops?page=9999")
check("a page past the end is just empty", st == 200 and r["workshops"] == [], st)

# --- web --------------------------------------------------------------------------------
anon, vb = Browser(), Browser()
vb.login(visitor)
st, _, html = anon.get("/workshops/discover")
check("signed out: /workshops/discover works", st == 200 and f"Open Bench {tag}" in html and f"Club Bench {tag}" not in html, st)
check("...without the Yours tab or the create button", 'aria-label="Workshop lists"' not in html and "New workshop" not in html, st)
check("...and explains how to work in one (no join button)", "ask its owner to invite you" in html and "Join" not in html, st)
st, _, html = vb.get("/workshops/discover")
check("signed in: Yours and Discover tabs, Discover active", 'href="/workshops/discover" aria-current="page"' in html and 'href="/workshops"' in html, st)
check("signed in: 'members' workshops show too", f"Club Bench {tag}" in html and f"Hidden Bench {tag}" not in html, st)
st, _, html = vb.get("/workshops")
check("Yours is the other tab", 'href="/workshops" aria-current="page"' in html, st)
st, _, html = vb.get("/workshops/discover?page=nonsense")
check("a nonsense page number falls back to page 1", st == 200 and f"Open Bench {tag}" in html, st)
st, _, html = vb.get("/workshops/discover?page=9999")
check("a page past the end offers the first page", st == 200 and "Go to the first page" in html, st)

st, _, html = anon.get("/")
check("signed out: the home page leads to Discover", 'href="/workshops/discover"' in html and "Discover workshops" in html, st)
check("...and the header has just Log in and Sign up", re.search(r"<header.*?</header>", html, re.S) and "/workshops" not in re.search(r"<header.*?</header>", html, re.S).group(0), st)
st, _, html = vb.get("/")
check("signed in: the home page offers Discover too", 'href="/workshops/discover"' in html, st)
st, _, html = anon.get("/workshops/discover")
check("a name-less owner shows as @handle only", "by @" + owner.handle in html and "· @" + owner.handle not in html, st)

# --- "←" at the top of a workshop goes back where people came from ------------------------
vb.get("/workshops/discover?q=" + tag)
st, _, html = vb.get("/workshops/" + public)
check("a visitor goes back to Discover, with their search", f'href="/workshops/discover?q={tag}"' in html and ">Discover</a>" in html, st)
vb.get("/notifications")
st, _, html = vb.get("/workshops/" + public)
check("...even after visiting other pages in between", f'href="/workshops/discover?q={tag}"' in html, st)
st, _, html = anon.get("/workshops/" + public)
check("signed out with no list visited: back to plain Discover", 'href="/workshops/discover"' in html and ">Discover</a>" in html, st)
ob = Browser()
ob.login(owner)
ob.get("/workshops/discover?q=" + tag)
st, _, html = ob.get("/workshops/" + public)
check("a member goes back to My workshops (not to Discover)", 'href="/workshops"' in html and ">My workshops</a>" in html, st)

print("all discover checks passed")
