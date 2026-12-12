#!/usr/bin/env python3
"""
End-to-end check of workshops, roles and invitations against the Go API.
Five members: owner, admin, member, viewer, outsider.
  python3 scripts/smoke_workshops.py
"""

import json
import re
import os
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, count_mails, wait_for_mail  # noqa: E402
import secrets  # noqa: E402

owner, admin, member, viewer, outsider = (Member(p) for p in ("owner", "admin", "member", "viewer", "outsider"))
print("members created")

# --- personal workshop + creating one ------------------------------------------
st, r = owner.api("GET", "/v1/workshops")
check("a new member already has a personal workshop",
      st == 200 and len(r["workshops"]) == 1 and r["workshops"][0]["my_role"] == "owner"
      and re.fullmatch(r"[A-Z][a-z]+ [1-9]\d{2} Workshops", r["workshops"][0]["name"]) is not None, (st, r))

st, r = owner.api("POST", "/v1/workshops", {"name": "  ", "description": ""})
check("a workshop needs a name", st == 400, (st, r))
st, w = owner.api("POST", "/v1/workshops", {"name": "Budi's Tube Lab", "description": "Valve amps and radios"})
check("owner creates a workshop", st == 201 and w["my_role"] == "owner" and w["visibility"] == "private", (st, w))
slug = w["slug"]
check("the handle comes from the name (a number after it when taken)", re.match(r"^budis-tube-lab(-[a-z0-9]+)?$", slug) is not None, slug)
check("owner gets every permission", set(w["permissions"]) >= {"edit_settings", "manage_members", "delete"}, w["permissions"])
W = "/v1/workshops/" + slug

# --- private workshops are invisible to outsiders ------------------------------
st, _ = outsider.api("GET", W)
check("outsider cannot see a private workshop (404, not 403)", st == 404, st)
st, _ = call("GET", API + W)
check("anonymous visitor cannot see it either", st == 404, st)

# --- invitations --------------------------------------------------------------
st, r = owner.api("POST", W + "/invitations", {"email": owner.email, "role": "member"})
check("cannot invite yourself", st == 400, (st, r))
st, r = owner.api("POST", W + "/invitations", {"email": admin.email, "role": "owner"})
check("cannot invite someone as owner", st == 403 and r["error"] == "owner_role", (st, r))
n = count_mails(admin.email, "invited")
st, inv_admin = owner.api("POST", W + "/invitations", {"email": admin.email.upper(), "role": "admin"})
check("owner invites an admin (email normalised)", st == 201 and inv_admin["email"] == admin.email, (st, inv_admin))
st, r = owner.api("POST", W + "/invitations", {"email": admin.email, "role": "member"})
check("a second pending invite to the same email is refused", st == 409 and r["error"] == "already_invited", (st, r))
mail = wait_for_mail(admin.email, n, "invited")
check("invitation email is sent", "Budi's Tube Lab" in mail["Subject"] and "/workshops" in mail["Text"], mail["Subject"])
st, inv_member = owner.api("POST", W + "/invitations", {"email": member.email, "role": "member"})
check("owner invites a member", st == 201, (st, inv_member))

st, r = outsider.api("POST", "/v1/invitations/%d/accept" % inv_member["id"])
check("someone else cannot accept another person's invitation", st == 404, (st, r))

st, r = admin.api("GET", "/v1/invitations")
check("invitee sees the invitation in the app",
      st == 200 and any(i["id"] == inv_admin["id"] and i["workshop_name"] == "Budi's Tube Lab" for i in r["invitations"]), (st, r))
st, r = admin.api("POST", "/v1/invitations/%d/accept" % inv_admin["id"])
check("admin accepts and is told where to go", st == 200 and r.get("workshop_slug") == slug, (st, r))
st, r = admin.api("POST", "/v1/invitations/%d/accept" % inv_admin["id"])
check("an invitation can be used only once", st == 404, (st, r))
st, r = member.api("POST", "/v1/invitations/%d/accept" % inv_member["id"])
check("member accepts", st == 200, (st, r))

# --- what an admin may and may not do -------------------------------------------
st, r = admin.api("POST", W + "/invitations", {"email": outsider.email, "role": "admin"})
check("admin cannot invite another admin", st == 403 and r["error"] == "outranked", (st, r))
st, inv_viewer = admin.api("POST", W + "/invitations", {"email": viewer.email, "role": "viewer"})
check("admin invites a viewer", st == 201, (st, inv_viewer))
st, r = viewer.api("POST", "/v1/invitations/%d/accept" % inv_viewer["id"])
check("viewer accepts", st == 200, (st, r))
st, inv_x = admin.api("POST", W + "/invitations", {"email": outsider.email, "role": "member"})
st, r = admin.api("DELETE", W + "/invitations/%d" % inv_x["id"])
check("admin cancels a pending invitation", st == 204, (st, r))
st, r = outsider.api("POST", "/v1/invitations/%d/accept" % inv_x["id"])
check("a cancelled invitation cannot be accepted", st == 404, (st, r))

st, r = admin.api("PATCH", W + "/members/%d" % owner.user_id, {"role": "member"})
check("admin cannot change the owner", st == 403 and r["error"] == "owner_role", (st, r))
st, r = admin.api("PATCH", W + "/members/%d" % member.user_id, {"role": "admin"})
check("admin cannot promote someone to admin", st == 403 and r["error"] == "outranked", (st, r))
st, r = admin.api("PATCH", W + "/members/%d" % member.user_id, {"role": "viewer"})
check("admin demotes a member to viewer", st == 204, (st, r))
st, r = admin.api("PATCH", W + "/members/%d" % member.user_id, {"role": "member"})
check("...and back to member", st == 204, (st, r))
st, r = admin.api("PATCH", W, {"description": "Valve amps, radios and test gear"})
check("admin edits workshop settings", st == 200 and r["description"].endswith("test gear") and r["name"] == "Budi's Tube Lab", (st, r))

# --- members and viewers ---------------------------------------------------------
st, r = member.api("POST", W + "/invitations", {"email": outsider.email, "role": "viewer"})
check("member cannot invite", st == 403, (st, r))
st, r = member.api("PATCH", W, {"name": "Hijacked"})
check("member cannot edit settings", st == 403, (st, r))
st, r = viewer.api("GET", W)
check("viewer sees the workshop with view-only permissions", st == 200 and r["my_role"] == "viewer" and r["permissions"] == ["view", "leave"], (st, r))
st, r = viewer.api("GET", W + "/members")
roles = [m["role"] for m in r.get("members", [])]
check("members list is ordered by rank", st == 200 and roles == ["owner", "admin", "member", "viewer"], (st, roles))
st, r = outsider.api("GET", W + "/members")
check("outsider cannot list members", st == 404, (st, r))

st, r = member.api("DELETE", W + "/members/%d" % viewer.user_id)
check("member cannot remove others", st == 403, (st, r))
st, r = admin.api("DELETE", W + "/members/%d" % viewer.user_id)
check("admin removes the viewer", st == 204, (st, r))
st, r = member.api("DELETE", W + "/members/%d" % member.user_id)
check("member leaves on their own", st == 204, (st, r))
st, r = owner.api("DELETE", W + "/members/%d" % owner.user_id)
check("owner cannot leave without transferring", st == 403 and r["error"] == "owner_leaving", (st, r))

# --- visibility ------------------------------------------------------------------
st, r = owner.api("PATCH", W, {"visibility": "everyone"})
check("unknown visibility is refused", st == 400, (st, r))
owner.api("PATCH", W, {"visibility": "members"})
st, r = outsider.api("GET", W)
check("'members' visibility: any signed-in member can view", st == 200 and r["my_role"] is None and r["permissions"] == [], (st, r))
st, _ = call("GET", API + W)
check("'members' visibility: anonymous still cannot", st == 404, st)
owner.api("PATCH", W, {"visibility": "public"})
st, r = call("GET", API + W)
check("'public' visibility: anyone can view", st == 200 and r["name"] == "Budi's Tube Lab", (st, r))
check("an outsider never gets the owner's email as owner_name", owner.email not in json.dumps(r), r.get("owner_name"))
st, r = admin.api("GET", W)
check("a member sees who owns it", st == 200 and r.get("owner_name") == owner.name, r.get("owner_name"))
st, r = admin.api("GET", "/v1/workshops")
check("the workshop list says who owns each one", any(x.get("owner_name") == owner.name for x in r["workshops"]), st)

# --- ownership transfer and deletion ----------------------------------------------
st, r = owner.api("POST", W + "/transfer", {"user_id": outsider.user_id})
check("ownership can only go to a member", st == 404, (st, r))
st, r = owner.api("POST", W + "/transfer", {"user_id": admin.user_id})
check("owner transfers ownership to the admin", st == 204, (st, r))
st, r = owner.api("GET", W)
check("previous owner is now an admin", r.get("my_role") == "admin", r)
st, r = owner.api("DELETE", W, {"confirm_name": "Budi's Tube Lab"})
check("an admin cannot delete the workshop", st == 403, (st, r))
st, r = admin.api("DELETE", W, {"confirm_name": "budi's tube lab"})
check("deleting needs the exact name", st == 400 and r["error"] == "confirm_name", (st, r))
st, r = admin.api("DELETE", W, {"confirm_name": "Budi's Tube Lab"})
check("the new owner deletes the workshop", st == 204, (st, r))
st, _ = owner.api("GET", W)
check("deleted workshop is gone", st == 404, st)

# --- handles: a09f.com/w/<handle>, changed at most once in 30 days ----------------------------------
t = secrets.token_hex(3)
st, hw = owner.api("POST", "/v1/workshops", {"name": "Handle Bench", "description": "", "visibility": "public", "slug": f"bench-{t}"})
check("a workshop can be created with a handle of its own", st == 201 and hw["slug"] == f"bench-{t}", (st, hw))
st, r = owner.api("POST", "/v1/workshops", {"name": "Other", "description": "", "slug": f"bench-{t}"})
check("a handle in use is refused (409)", st == 409 and r.get("field") == "slug", (st, r))
for bad in ("ab", "Bad Handle", "-bench", "bench-", "a--b", "admin", "new"):
    st, r = owner.api("POST", "/v1/workshops", {"name": "Other", "description": "", "slug": bad})
    check(f"handle {bad!r} is refused", st in (400, 409) and r.get("field") == "slug", (st, r))
st, r = owner.api("GET", f"/v1/workshop-handles/bench-{t}")
check("the live check says a handle in use is taken", st == 200 and r["available"] is False, r)
st, r = owner.api("GET", f"/v1/workshop-handles/bench-{t}?workshop=bench-{t}")
check("...but not to the workshop that has it", st == 200 and r["available"] is True, r)
st, r = owner.api("GET", "/v1/workshop-handles?name=Handle%20Bench")
check("a free handle is suggested from a name", st == 200 and r["handle"].startswith("handle-bench"), r)
st, r = owner.api("PATCH", f"/v1/workshops/bench-{t}", {"name": "Handle Bench", "description": "", "visibility": "public", "slug": f"lab-{t}"})
check("the owner changes the handle", st == 200 and r["slug"] == f"lab-{t}" and r.get("handle_change_available_at"), (st, r))
st, r = owner.api("PATCH", f"/v1/workshops/lab-{t}", {"name": "Handle Bench", "description": "", "visibility": "public", "slug": f"shop-{t}"})
check("...and not again within 30 days", st == 400 and r.get("field") == "slug" and "30 days" in r.get("message", ""), (st, r))
st, r = call("GET", API + f"/v1/workshops/bench-{t}")
check("the old handle says where the workshop went", st == 404 and r.get("error") == "moved" and r.get("slug") == f"lab-{t}", (st, r))
st, r = member.api("POST", "/v1/workshops", {"name": "Squatter", "description": "", "slug": f"bench-{t}"})
check("nobody else can take a workshop's old handle", st == 409, (st, r))
anon = Browser()
for old, new in ((f"/w/bench-{t}/logbook?open=1", f"/w/lab-{t}/logbook?open=1"), (f"/workshops/lab-{t}/repairs", f"/w/lab-{t}/repairs"), (f"/workshops/bench-{t}", f"/w/bench-{t}")):
    st, loc, _ = anon.get(old)
    check(f"web: {old} redirects for good to {new}", st == 301 and loc.endswith(new), (st, loc))
st, _, html = anon.get(f"/w/lab-{t}")
check("web: the workshop opens at its new address", st == 200 and "Handle Bench" in html, st)

print("\nall workshop checks passed")
