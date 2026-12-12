#!/usr/bin/env python3
"""
Notifications through the web pages (no JavaScript): the bell, the list,
opening, bulk actions and email settings.
  python3 scripts/smoke_web_notifications.py
"""

import os
import re
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Browser, Member, check  # noqa: E402

owner, alice = Member("bowner"), Member("balice")
_, w = owner.api("POST", "/v1/workshops", {"name": "Bell Bench"})
W = "/v1/workshops/" + w["slug"]
owner.api("POST", W + "/invitations", {"email": alice.email, "role": "member"})

b = Browser()
b.login(alice)
st, _, html = b.get("/")
check("the bell shows the unread count", 'aria-label="Notifications, 1 unread"' in html, re.findall(r'aria-label="Notif[^"]*"', html))

st, _, html = b.get("/notifications")
check("the list shows the notification", st == 200 and "invited you to join Bell Bench as a member." in html
      and re.search(r"Unread(&nbsp;|\s|\xa0)\(1\)", re.sub(r"<!--.*?-->", "", html)) is not None, st)
ids = re.search(r'name="ids" value="([0-9,]+)"', html).group(1)

st, loc, _ = b.post("/notifications?/open", ids=ids, url="/workshops")
check("opening a notification goes to its page", st == 303 and loc.endswith("/workshops"), (st, loc))
st, _, html = b.get("/")
check("...and marks it read (bell without a number)", 'aria-label="Notifications"' in html, re.findall(r'aria-label="Notif[^"]*"', html))
st, _, html = b.get("/notifications")
check("the Unread tab is empty", "You are all caught up" in html, st)

st, _, html = b.post("/notifications?/bulk", ids=ids, action="unread")
check("bulk: mark as unread, with a confirmation", st == 200 and "Marked as unread." in html, st)
st, _, html = b.post("/notifications?/bulk", action="read")
check("bulk without ticking anything explains why", st == 400 and "Tick at least one" in html, st)
st, _, html = b.post("/notifications?/readAll")
check("mark all as read, with a confirmation", st == 200 and "All notifications marked as read." in html, st)
st, _, html = b.post("/notifications?/bulk", ids=ids, action="delete")
check("bulk: delete", st == 200 and "Deleted." in html, st)
st, _, html = b.get("/notifications?filter=all")
check("deleted notifications are gone", "Bell Bench" not in html, st)

st, loc, _ = b.post("/notifications?/open", ids=ids, url="//evil.example/phish")
check("a notification can never redirect to another site", st == 303 and loc.endswith("/notifications"), (st, loc))

st, _, html = b.get("/settings/notifications")
check("settings page lists the kinds, invitations always sent",
      "Your role changes" in html and "(always sent)" in html, st)
st, _, html = b.post("/settings/notifications?/save", **{"email:workshop.role_changed": "on"})
check("saving settings confirms", st == 200 and "Email settings saved." in html, st)
_, r = alice.api("GET", "/v1/notification-settings")
on = {s["kind"]: s["email_enabled"] for s in r["settings"]}
check("the ticked kind is on, an unticked default-on kind is now off",
      on["workshop.role_changed"] is True and on["workshop.ownership_transferred"] is False and on["workshop.invited"] is True, on)

print("\nall web notification checks passed")
