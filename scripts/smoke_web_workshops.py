#!/usr/bin/env python3
"""
Workshops through the web forms (no JavaScript), with two people:
the owner creates and invites, the invitee accepts from /workshops.
  python3 scripts/smoke_web_workshops.py
"""

import os
import re
import sys
import urllib.parse

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Browser, Member, check  # noqa: E402

def tabs(html):
    """Labels of the workshop tabs (the nav links), ignoring icons and spacing."""
    nav = re.search(r'<nav[^>]*aria-label="Workshop sections".*?</nav>', html, re.S)
    if not nav:
        return []
    def label(a):
        a = re.sub(r'<span[^>]*aria-hidden="true"[^>]*>.*?</span>', " ", a, flags=re.S)  # visual-only badge
        a = re.sub(r"<!--.*?-->|<[^>]+>", " ", a).replace("&nbsp;", " ").replace("\xa0", " ")
        return " ".join(a.split())
    return [label(a) for a in re.findall(r"<a\b[^>]*>(.*?)</a>", nav.group(0), re.S)]


owner, invitee = Member("wowner"), Member("winvitee")
o, i, anon = Browser(), Browser(), Browser()
o.login(owner)
i.login(invitee)

st, _, html = o.get("/workshops")
check("workshops page lists the personal workshop (random name)", st == 200 and re.search(r"[A-Z][a-z]+ [1-9]\d{2} Workshops", html) is not None, st)

st, loc, _ = anon.get("/workshops/new")
check("/workshops/new asks signed-out visitors to log in", st == 303 and loc.endswith("/login"), (st, loc))
st, _, html = o.get("/workshops")
check("the list links to the create page", 'href="/workshops/new"' in html, st)
st, _, html = o.get("/workshops/new")
check("the create page has its own URL, with visibility choices", st == 200 and "Who can see this workshop?" in html, st)
st, _, html = o.post("/workshops/new", name="  ", description="", fields=["electronics"])
check("a name is required", st == 400 and "Please give the workshop a name." in html, st)
st, loc, _ = o.post("/workshops/new", name="Members Corner", description="", visibility="members", fields=["electronics"])
_, made = owner.api("GET", "/v1/workshops/" + loc.rstrip("/").rsplit("/", 1)[-1])
check("the chosen visibility is saved", st == 303 and made.get("visibility") == "members", made)

st, loc, _ = o.post("/workshops/new", name="Restoration Bench", description="Weekend radio projects", fields=["electronics"])
check("creating a workshop opens it, at /w/ and its handle", st == 303 and re.search(r"/w/restoration-bench(-[a-z0-9]+)?$", loc) is not None, (st, loc))
path = urllib.parse.urlparse(loc).path
st, _, html = o.get(path)
desc_at, nav_at = html.find("Weekend radio projects"), html.find('aria-label="Workshop sections"')
check("the description sits under the name, above the tabs (not in Overview)", 0 < desc_at < nav_at, (desc_at, nav_at))
check("owner sees the sections (Feed, Services, Logbook, Unfinished, Repairs, Projects, Parts, Tools, Shopping, Receipts, People, Invitations) and a Settings button",
      st == 200 and "Restoration Bench" in html and tabs(html) == ["Feed", "Services", "Logbook", "Unfinished", "Repairs", "Projects", "Parts", "Tools", "Shopping", "Receipts", "People 1", "Invitations"] and f'href="{path}/settings"' in html, tabs(html))
flash_text = html.split("data-flash", 1)[-1][:300] if "data-flash" in html else ""
check("a success message confirms the new workshop", "Restoration Bench" in flash_text and "created." in flash_text, flash_text)
st, _, html = o.get(path)
check("the message is shown only once", "data-flash" not in html, st)

st, _, html = o.post(path + "/invitations?/invite", email=invitee.email, role="member")
check("owner invites by email, with a confirmation", st == 200 and "Invitation sent to " + invitee.email in html, st)
st, _, html = o.get(path + "/members")
plain = re.sub(r"<!--.*?-->", "", html)
check("counts live in the tabs: People 1, Invitations with 1 pending", tabs(html)[-2:] == ["People 1", "Invitations (1 pending)"], tabs(html))
check("no count heading inside the tab any more", "People (1)" not in plain, st)
visible = re.sub(r"<script.*?</script>", "", html, flags=re.S)  # ignore SvelteKit's hydration data
check("the People tab does not list invitations", invitee.email not in visible, st)
check("the People tab has no invite button (that lives in Invitations)", "Send invitation" not in visible and 'action="?/invite"' not in visible, st)
st, _, html = o.get(path + "/invitations")
check("pending invitations have their own URL", st == 200 and invitee.email in html and "Cancel invitation" in html, st)
check("the invite card sits above the list, no dialog", html.find("Invite someone") < html.find("Waiting for an answer") and html.find("Invite someone") > 0 and 'action="?/invite"' in html, st)
st, _, html = o.post(path + "/invitations?/invite", email="later@example.com", role="viewer")
check("inviting also works from the Pending tab", st == 200 and "Invitation sent to later@example.com" in html, st)
_, invs = owner.api("GET", "/v1/workshops/" + path.rsplit("/", 1)[-1] + "/invitations")
later = [x for x in invs["invitations"] if x["email"] == "later@example.com"][0]
st, _, html = o.post(path + "/invitations?/revoke", id=str(later["id"]), email="later@example.com")
check("cancelling works from the Pending tab", st == 200 and "Invitation for later@example.com cancelled." in html, st)

st, _, html = i.get("/workshops")
check("invitee sees the invitation on /workshops", "Invitations for you" in html and "Restoration Bench" in html, st)
_, r = invitee.api("GET", "/v1/invitations")
inv_id = r["invitations"][0]["id"]
st, loc, _ = i.post("/workshops?/accept", id=str(inv_id))
check("accepting opens the workshop", st == 303 and urllib.parse.urlparse(loc).path == path, (st, loc))
st, _, html = i.get(path)
check("...and confirms it", "You joined Restoration Bench." in html, st)

st, _, html = i.get(path)
check("invitee is a member, without Invitations or Settings tabs", "You are member" in html and tabs(html) == ["Feed", "Logbook", "Unfinished", "Repairs", "Projects", "Parts", "Tools", "Shopping", "Receipts", "People 2"], tabs(html))
check("the header says who owns it, linked to their profile", "by " + owner.name in " ".join(re.sub(r"<!--.*?-->|<[^>]+>", "", html).split()) and 'href="/u/%s"' % owner.handle in html, st)
st, _, html = i.get("/workshops")
check("the workshop card says who owns it", "by " + owner.name in html, st)
st, _, html = o.get(path)
check("the owner reads 'by you'", "by you" in html, st)
st, loc, _ = i.get(path + "/settings")
check("member is sent away from settings", st == 303, (st, loc))
st, loc, _ = i.get(path + "/invitations")
check("member is sent from Pending invitations back to People", st == 303 and loc.endswith("/members"), (st, loc))
st, _, html = i.get(path + "/members")
check("member does not see the invite form", "Send invitation" not in html and "Leave this workshop" in html, st)
st, _, html = i.post(path + "/invitations?/invite", email="someone@example.com", role="viewer")
_, _, owner_view = o.get(path + "/invitations")
check("a forged invite from a member is refused (no invitation created)", st in (303, 403) and "someone@example.com" not in owner_view, st)

st, _, html = o.post(path + "/members?/role", user_id=str(invitee.user_id), name=invitee.name, role="viewer")
check("owner changes the role to viewer, with a confirmation", st == 200 and invitee.name + " role is now Viewer." in html, st)
st, _, html = i.get(path)
check("invitee is now a viewer", "You are viewer" in html, st)

st, _, html = o.get(path)
check("the Overview tab has no membership card", "Your membership" not in html, st)
st, _, html = o.get(path + "/members")
check("on People the owner is told how to leave (transfer first)", "You own this workshop, so you cannot simply leave it" in html, st)
st, _, html = i.get(path + "/members")
check("on People a member sees their permissions and 'Leave this workshop'",
      "Your membership" in html and "Compare roles" in html and "Leave this workshop" in html, st)
st, _, html = o.get(path + "/settings")
check("the delete warning says content is not deleted", "Content made in this workshop is not deleted." in html, st)

st, _, html = anon.get(path)
check("signed-out visitor cannot see a private workshop", st == 404, st)
st, _, html = o.post(path + "/settings?/update", name="Restoration Bench", description="Weekend radio projects", visibility="public", fields=["electronics"])
check("owner makes it public, with a confirmation", st == 200 and "Changes saved." in html, st)
st, _, html = anon.get(path)
check("signed-out visitor can now see it, with Feed, Logbook, Repairs, Projects and Tools", st == 200 and "You are visiting" in html and tabs(html) == ["Feed", "Logbook", "Repairs", "Projects", "Tools"], tabs(html))

st, loc, _ = i.post(path + "/members?/leave", workshop_name="Restoration Bench")
check("a member leaves from People", st == 303 and loc.endswith("/workshops"), (st, loc))
st, _, html = i.get("/workshops")
check("...with a confirmation that their content stays", "You left Restoration Bench. What you made there stays, credited to you." in html, st)
st, _, html = i.get(path)
check("...and can no longer see the (public) workshop as a member", "You are visiting" in html, st)

st, _, html = anon.get("/terms")
check("the Terms page explains the workshop content rule",
      st == 200 and "Deleting a workshop does not delete its content." in html and 'id="workshops"' in html, st)
st, _, html = anon.get("/signup")
check("sign-up links to the Terms", 'href="/terms"' in html and "you agree to the" in html, st)

st, _, html = o.post(path + "/settings?/delete", confirm_name="Restoration bench")
check("delete needs the exact name", st == 400 and "exactly" in html, st)
st, loc, _ = o.post(path + "/settings?/delete", confirm_name="Restoration Bench")
check("owner deletes the workshop", st == 303 and loc.endswith("/workshops"), (st, loc))
st, _, html = o.get("/workshops")
check("...and is told it is deleted", "Restoration Bench" in html and "deleted." in html, st)
st, _, _ = i.get(path)
check("the workshop is gone for everyone", st == 404, st)

print("\nall web workshop checks passed")
