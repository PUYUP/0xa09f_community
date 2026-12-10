#!/usr/bin/env python3
"""
Workshops through the web forms (no JavaScript), with two people:
the owner creates and invites, the invitee accepts from /workshops.
  python3 scripts/smoke_web_workshops.py
"""

import http.cookiejar
import os
import sys
import urllib.error
import urllib.parse
import urllib.request

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Member, check  # noqa: E402

WEB = os.environ.get("WEB_URL", "http://localhost:5173")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


class Browser:
    """Cookie-keeping client that posts forms like a browser without JS."""

    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect)

    def _open(self, req):
        try:
            with self.opener.open(req) as r:
                return r.status, r.headers.get("Location", ""), r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.headers.get("Location", ""), e.read().decode(errors="replace")

    def get(self, path):
        req = urllib.request.Request(WEB + path)
        req.add_header("Accept", "text/html")
        return self._open(req)

    def post(self, path, **form):
        data = urllib.parse.urlencode(form).encode()
        req = urllib.request.Request(WEB + path, data=data, method="POST")
        req.add_header("Origin", WEB)
        req.add_header("Accept", "text/html")  # a real form post, not use:enhance
        req.add_header("Content-Type", "application/x-www-form-urlencoded")
        return self._open(req)

    def login(self, m):
        st, loc, _ = self.post("/login?/login", email=m.email, password=m.password)
        assert st == 303 and loc.endswith("/"), (st, loc)


owner, invitee = Member("wowner"), Member("winvitee")
o, i, anon = Browser(), Browser(), Browser()
o.login(owner)
i.login(invitee)

st, _, html = o.get("/workshops")
check("workshops page lists the personal workshop", st == 200 and "My workshop" in html, st)

st, loc, _ = o.post("/workshops?/create", name="Restoration Bench", description="Weekend radio projects")
check("creating a workshop opens it", st == 303 and "/workshops/restoration-bench-" in loc, (st, loc))
path = urllib.parse.urlparse(loc).path
st, _, html = o.get(path)
check("owner sees the workshop with People and Settings tabs",
      st == 200 and "Restoration Bench" in html and ">People<" in html and ">Settings<" in html, st)
flash_text = html.split("data-flash", 1)[-1][:300] if "data-flash" in html else ""
check("a success message confirms the new workshop", "Restoration Bench" in flash_text and "created." in flash_text, flash_text)
st, _, html = o.get(path)
check("the message is shown only once", "data-flash" not in html, st)

st, _, html = o.post(path + "/members?/invite", email=invitee.email, role="member")
check("owner invites by email, with a confirmation", st == 200 and "Invitation sent to " + invitee.email in html, st)
st, _, html = o.get(path + "/members")
check("pending invitation is listed", "Waiting for an answer" in html and invitee.email in html, st)

st, _, html = i.get("/workshops")
check("invitee sees the invitation on /workshops", "Invitations for you" in html and "Restoration Bench" in html, st)
_, r = invitee.api("GET", "/v1/invitations")
inv_id = r["invitations"][0]["id"]
st, loc, _ = i.post("/workshops?/accept", id=str(inv_id))
check("accepting opens the workshop", st == 303 and urllib.parse.urlparse(loc).path == path, (st, loc))
st, _, html = i.get(path)
check("...and confirms it", "You joined Restoration Bench." in html, st)

st, _, html = i.get(path)
check("invitee is a member, without a Settings tab", "You are member" in html and ">Settings<" not in html, st)
st, loc, _ = i.get(path + "/settings")
check("member is sent away from settings", st == 303, (st, loc))
st, _, html = i.get(path + "/members")
check("member does not see the invite form", "Send invitation" not in html and "Leave this workshop" in html, st)
st, _, html = i.post(path + "/members?/invite", email="someone@example.com", role="viewer")
check("a forged invite from a member is refused by the API", st == 403 and "permission" in html, st)

st, _, html = o.post(path + "/members?/role", user_id=str(invitee.user_id), name=invitee.email, role="viewer")
check("owner changes the role to viewer, with a confirmation", st == 200 and invitee.email + " role is now Viewer." in html, st)
st, _, html = i.get(path)
check("invitee is now a viewer", "You are viewer" in html, st)

st, _, html = anon.get(path)
check("signed-out visitor cannot see a private workshop", st == 404, st)
st, _, html = o.post(path + "/settings?/update", name="Restoration Bench", description="Weekend radio projects", visibility="public")
check("owner makes it public, with a confirmation", st == 200 and "Changes saved." in html, st)
st, _, html = anon.get(path)
check("signed-out visitor can now see it", st == 200 and "You are visiting" in html and ">People<" not in html, st)

st, _, html = o.post(path + "/settings?/delete", confirm_name="Restoration bench")
check("delete needs the exact name", st == 400 and "exactly" in html, st)
st, loc, _ = o.post(path + "/settings?/delete", confirm_name="Restoration Bench")
check("owner deletes the workshop", st == 303 and loc.endswith("/workshops"), (st, loc))
st, _, html = o.get("/workshops")
check("...and is told it is deleted", "Restoration Bench" in html and "deleted." in html, st)
st, _, _ = i.get(path)
check("the workshop is gone for everyone", st == 404, st)

print("\nall web workshop checks passed")
