#!/usr/bin/env python3
"""
Profiles: name, @handle and bio through the API and the web form, the public
profile page, and "by ..." under a workshop's name.
  python3 scripts/smoke_profiles.py
"""

import json
import os
import re
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

marco, other = Member("pmarco"), Member("pother")
tag = secrets.token_hex(3)
handle = "marco_" + tag

# --- every member starts with a random handle and a random workshop name ---------------
check("a new member gets a random handle", re.fullmatch(r"user_[a-z0-9]{8}", marco.handle) is not None and marco.handle != other.handle, marco.handle)
check("...with nothing from their email in it", marco.email.split("@")[0].split("-")[0] not in marco.handle, marco.handle)
st, ws = marco.api("GET", "/v1/workshops")
first = ws["workshops"][0]["name"] if ws.get("workshops") else ""
check("their first workshop has a random name (e.g. Jupiter 293 Workshops)", re.fullmatch(r"[A-Z][a-z]+ [1-9]\d{2} Workshops", first) is not None, first)
st, r = marco.api("PATCH", "/v1/me", {"display_name": "", "handle": "", "bio": ""})
check("the handle cannot be removed", st == 400 and r.get("field") == "handle", (st, r))

# --- the "choose your name" banner ---------------------------------------------------
nb, ob = Browser(), Browser()
nb.login(marco)
ob.login(other)
st, _, html = nb.get("/workshops")
check("a new member is invited to choose a name and handle", "Choose your name and handle" in html and "@" + marco.handle in html, st)
st, _, html = nb.get("/settings/profile")
check("...but not on the profile page itself", "Choose your name and handle" not in html, st)
st, loc, _ = ob.post("/profile-nudge?/later", back="/workshops?x=1")
check("'Not now' goes back to the same page", st == 303 and loc.endswith("/workshops?x=1"), (st, loc))
st, _, html = ob.get("/workshops")
check("...and the banner stays hidden", "Choose your name and handle" not in html, st)
st, loc, _ = ob.post("/profile-nudge?/later", back="//evil.example/")
check("'Not now' never sends people to another site", st == 303 and "evil.example" not in loc, (st, loc))

# --- API: validation ------------------------------------------------------------
for bad, why in [("ab", "too short"), ("Has Space", "spaces"), ("x" * 31, "too long"), ("admin", "reserved"), ("a09f", "reserved")]:
    st, r = marco.api("PATCH", "/v1/me", {"display_name": "Marco", "handle": bad, "bio": ""})
    check(f"handle refused ({why})", st == 400 and r.get("field") == "handle", (st, r))
st, r = marco.api("PATCH", "/v1/me", {"display_name": "M" * 51, "handle": marco.handle, "bio": ""})
check("a name over 50 characters is refused", st == 400 and r.get("field") == "display_name", (st, r))
st, r = marco.api("PATCH", "/v1/me", {"display_name": "", "handle": marco.handle, "bio": "b" * 301})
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

st, _, html = o.post("/settings/profile?/save", display_name="Other Person", handle=handle, bio="Hi")
check("web: a taken handle shows the message next to the field", st == 409 and "is already taken" in html and 'value="Other Person"' in html, st)
st, loc, _ = o.post("/settings/profile?/save", display_name="Other Person", handle="other_" + tag, bio="Hi")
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

st, _, html = anon.get("/w/" + slug)
check("the workshop header links 'by' to the profile", f'href="/u/{handle}"' in html and "Marco Reps" in html, st)
check("...as name and handle, since names can repeat", f"Marco Reps · @{handle}" in html, st)
st, _, html = anon.get("/workshops/discover")
check("Discover cards show name and handle too", f"by Marco Reps · @{handle}" in html, st)

# --- names instead of emails ------------------------------------------------------------
st, r = other.api("GET", "/v1/workshops")
oslug = r["workshops"][0]["slug"]
st, inv = other.api("POST", "/v1/workshops/%s/invitations" % oslug, {"email": marco.email, "role": "member"})
st, r = marco.api("GET", "/v1/invitations")
mine = [x for x in r["invitations"] if x["workshop_slug"] == oslug]
check("an invitation names the inviter by name and handle, not email",
      mine and mine[0]["invited_by_name"] == "Other Person" and mine[0]["invited_by_handle"] == "other_" + tag and "invited_by_email" not in mine[0], mine)
marco.api("POST", "/v1/invitations/%d/accept" % inv["id"])
st, r = other.api("GET", "/v1/workshops/%s/members" % oslug)
check("the member list has names and handles, no emails", st == 200 and all("email" not in m for m in r["members"]) and {m["handle"] for m in r["members"]} == {handle, "other_" + tag}, r)
st, _, html = b.get("/w/%s/members" % oslug)
visible = re.sub(r"<script.*?</script>", "", html, flags=re.S)
check("the People tab shows names, not emails", "Marco Reps" in visible and "@" + handle in visible and marco.email not in visible and other.email not in visible, st)
st, _, html = b.get("/")
check("the home page greets by name", "Hi, Marco Reps" in html, st)
check("once a name is chosen the banner is gone", "Choose your name and handle" not in html, st)

# --- handles: changed at most once in 30 days, old ones lead to the new ------------------------
k = secrets.token_hex(3)
h1, h2, h3 = f"one_{k}", f"two_{k}", f"three_{k}"
pa = Member("phandle")
st, r = pa.api("PATCH", "/v1/me", {"display_name": "", "handle": h1, "bio": ""})
check("the automatic handle can be swapped for a chosen one", st == 200 and r["handle"] == h1 and not r.get("handle_change_available_at"), (st, r))
st, r = pa.api("PATCH", "/v1/me", {"display_name": "", "handle": h2, "bio": ""})
check("a chosen handle can change (the 30 days start)", st == 200 and r["handle"] == h2 and r.get("handle_change_available_at"), (st, r))
st, r = pa.api("PATCH", "/v1/me", {"display_name": "", "handle": h3, "bio": ""})
check("...and not again within 30 days", st == 400 and r.get("field") == "handle" and "30 days" in r.get("message", ""), (st, r))
st, r = pa.api("PATCH", "/v1/me", {"display_name": "Pat", "handle": h2, "bio": "Still here"})
check("the name and bio still save meanwhile", st == 200 and r["display_name"] == "Pat", (st, r))
st, r = call("GET", API + "/v1/profiles/" + h1)
check("an old handle says where the person went", st == 404 and r.get("error") == "moved" and r.get("handle") == h2, (st, r))
st, r = other.api("PATCH", "/v1/me", {"display_name": "Other", "handle": h1, "bio": ""})
check("nobody else can take someone's old handle", st == 409 and r.get("field") == "handle", (st, r))
st, loc, _ = Browser().get("/u/" + h1)
check("web: /u/<old handle> redirects for good to the new one", st == 301 and loc.endswith("/u/" + h2), (st, loc))

print("all profile checks passed")
