#!/usr/bin/env python3
"""
Profiles: name, @handle and bio through the API and the web form, the public
profile page, and "by ..." under a workshop's name.
  python3 scripts/smoke_profiles.py
"""

import json
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

marco, other = Member("pmarco"), Member("pother")
tag = secrets.token_hex(3)
handle = "marco_" + tag

# --- API: validation ------------------------------------------------------------
for bad, why in [("ab", "too short"), ("Has Space", "spaces"), ("x" * 31, "too long"), ("admin", "reserved"), ("a09f", "reserved")]:
    st, r = marco.api("PATCH", "/v1/me", {"display_name": "Marco", "handle": bad, "bio": ""})
    check(f"handle refused ({why})", st == 400 and r.get("field") == "handle", (st, r))
st, r = marco.api("PATCH", "/v1/me", {"display_name": "M" * 51, "handle": "", "bio": ""})
check("a name over 50 characters is refused", st == 400 and r.get("field") == "display_name", (st, r))
st, r = marco.api("PATCH", "/v1/me", {"display_name": "", "handle": "", "bio": "b" * 301})
check("a bio over 300 characters is refused", st == 400 and r.get("field") == "bio", (st, r))

# --- API: saving ------------------------------------------------------------------
st, r = marco.api("PATCH", "/v1/me", {"display_name": "  Marco   Reps ", "handle": "@" + handle.upper(), "bio": " Bench PSUs and old scopes. "})
check("profile saved, tidied and lowercased", st == 200 and r["display_name"] == "Marco Reps" and r["handle"] == handle and r["bio"] == "Bench PSUs and old scopes.", (st, r))
st, r = other.api("PATCH", "/v1/me", {"display_name": "Other", "handle": handle, "bio": ""})
check("a taken handle is refused with 409", st == 409 and r.get("error") == "handle_taken" and r.get("field") == "handle", (st, r))

# --- public profile -------------------------------------------------------------------
st, r = call("GET", API + "/v1/profiles/" + handle)
check("anyone can read a profile by handle", st == 200 and r["display_name"] == "Marco Reps" and r["is_me"] is False, (st, r))
check("the public profile never includes the email", marco.email not in json.dumps(r), r)
check("private workshops are not listed", r["workshops"] == [], r["workshops"])
st, r = marco.api("GET", "/v1/profiles/" + handle)
check("is_me is true for yourself", st == 200 and r["is_me"] is True, (st, r))
st, r = call("GET", API + "/v1/profiles/nobody_" + tag)
check("an unknown handle is 404", st == 404, st)

st, ws = marco.api("GET", "/v1/workshops")
slug = ws["workshops"][0]["slug"]
marco.api("PATCH", "/v1/workshops/" + slug, {"name": "Marco's Bench", "description": "", "visibility": "public"})
st, r = call("GET", API + "/v1/profiles/" + handle)
check("public workshops are listed on the profile", [w["name"] for w in r["workshops"]] == ["Marco's Bench"], r["workshops"])
st, r = call("GET", API + "/v1/workshops/" + slug)
check("outsiders now see 'by' the display name and a handle to link", r.get("owner_name") == "Marco Reps" and r.get("owner_handle") == handle, r)

# --- web ------------------------------------------------------------------------------
b, o, anon = Browser(), Browser(), Browser()
b.login(marco)
o.login(other)
st, loc, _ = anon.get("/settings/profile")
check("/settings/profile asks signed-out visitors to log in", st == 303 and loc.endswith("/login"), (st, loc))
st, _, html = b.get("/settings/profile")
check("the form shows the saved profile", st == 200 and 'value="Marco Reps"' in html and f'value="{handle}"' in html and "Bench PSUs" in html, st)
check("...with a link to the public profile", f'href="/u/{handle}"' in html, st)

st, _, html = o.post("/settings/profile", display_name="Other Person", handle=handle, bio="Hi")
check("web: a taken handle shows the message next to the field", st == 409 and "is already taken" in html and 'value="Other Person"' in html, st)
st, loc, _ = o.post("/settings/profile", display_name="Other Person", handle="other_" + tag, bio="Hi")
check("web: saving confirms with a message", st in (200, 303), (st, loc))
st, _, html = o.get("/settings/profile")
check("...and the change is kept", f'value="other_{tag}"' in html, st)

st, _, html = anon.get("/u/" + handle)
check("the public profile page works signed out", st == 200 and "Marco Reps" in html and "@" + handle in html and "Marco&#39;s Bench" in html.replace("'", "&#39;"), st)
check("...without the email", marco.email not in html, st)
check("...and without an Edit button for visitors", "Edit profile" not in html, st)
st, _, html = b.get("/u/" + handle)
check("the owner sees Edit profile", "Edit profile" in html, st)
st, _, html = anon.get("/u/nobody_" + tag)
check("an unknown profile is a 404 page", st == 404, st)

st, _, html = anon.get("/workshops/" + slug)
check("the workshop header links 'by' to the profile", f'href="/u/{handle}"' in html and "Marco Reps" in html, st)

print("all profile checks passed")
