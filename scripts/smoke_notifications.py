#!/usr/bin/env python3
"""
End-to-end check of notifications (BuddyPress-style) against the Go API:
creation, grouping, de-duplication, auto-read, email preferences, bulk
actions and ownership.
  python3 scripts/smoke_notifications.py
"""

import os
import sys
import time

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Member, check, count_mails, unique_email, wait_for_mail  # noqa: E402


def notes(m, filter_="unread"):
    st, r = m.api("GET", "/v1/notifications?filter=" + filter_)
    assert st == 200, (st, r)
    return r["notifications"]


def unread(m):
    st, r = m.api("GET", "/v1/notifications/count")
    assert st == 200, (st, r)
    return r["unread_count"]


owner, alice, bob = Member("nowner"), Member("nalice"), Member("nbob")
st, w = owner.api("POST", "/v1/workshops", {"name": "Signal Lab"})
W = "/v1/workshops/" + w["slug"]
check("new members start with no notifications", unread(alice) == 0 and notes(alice) == [], unread(alice))

# --- invitations -------------------------------------------------------------
mails = count_mails(alice.email, "invited")
st, inv_a = owner.api("POST", W + "/invitations", {"email": alice.email, "role": "member"})
n = notes(alice)
check("an existing member is notified of the invitation",
      unread(alice) == 1 and n[0]["kind"] == "workshop.invited"
      and n[0]["text"] == "%s invited you to join Signal Lab as a member." % owner.email and n[0]["url"] == "/workshops", n)
wait_for_mail(alice.email, mails, "invited")
print("PASS the invitation email arrives through the queue")
stranger = unique_email("stranger")
owner.api("POST", W + "/invitations", {"email": stranger, "role": "viewer"})
wait_for_mail(stranger, 0, "invited")
print("PASS someone without an account still gets the invitation email")
check("the inviter is not notified about their own action", unread(owner) == 0, unread(owner))

st, inv_b = owner.api("POST", W + "/invitations", {"email": bob.email, "role": "member"})
alice.api("POST", "/v1/invitations/%d/accept" % inv_a["id"])
check("answering clears the invitee's notification", unread(alice) == 0, notes(alice))
n = notes(owner)
check("the inviter is told the invitation was accepted",
      len(n) == 1 and n[0]["text"] == "%s accepted your invitation to Signal Lab." % alice.email, n)
time.sleep(1.5)
check("no email for that by default", count_mails(owner.email, "accepted") == 0, count_mails(owner.email, "accepted"))

bob.api("POST", "/v1/invitations/%d/accept" % inv_b["id"])
n = notes(owner)
check("several acceptances are grouped into one line",
      len(n) == 1 and n[0]["count"] == 2 and len(n[0]["ids"]) == 2
      and n[0]["text"] in ("%s and 1 other joined Signal Lab." % bob.email, "%s and 1 other joined Signal Lab." % alice.email), n)
check("the count still counts each notification", unread(owner) == 2, unread(owner))
owner.api("GET", W)
check("opening the workshop clears its notifications", unread(owner) == 0, notes(owner))

# --- role changes: de-duplication and email preference ------------------------
owner.api("PATCH", W + "/members/%d" % alice.user_id, {"role": "viewer"})
owner.api("PATCH", W + "/members/%d" % alice.user_id, {"role": "member"})
n = notes(alice)
check("a second unread change refreshes the first instead of repeating it",
      len(n) == 1 and n[0]["text"].endswith("to Member.") and unread(alice) == 1, n)

st, r = alice.api("GET", "/v1/notification-settings")
settings = {s["kind"]: s for s in r["settings"]}
check("settings list every kind with defaults",
      settings["workshop.role_changed"]["email_enabled"] is False
      and settings["workshop.ownership_transferred"]["email_enabled"] is True
      and settings["workshop.invited"]["email_locked"] is True, settings)
mails = count_mails(alice.email, "changed your role")
st, r = alice.api("PUT", "/v1/notification-settings", {"email": {"workshop.role_changed": True, "workshop.invited": False}})
check("a member turns on email for role changes", st == 200, (st, r))
settings = {s["kind"]: s for s in r["settings"]}
check("locked settings cannot be turned off", settings["workshop.invited"]["email_enabled"] is True, settings["workshop.invited"])
owner.api("PATCH", W + "/members/%d" % alice.user_id, {"role": "viewer"})
mail = wait_for_mail(alice.email, mails, "changed your role")
check("...and now gets that email", "Signal Lab" in mail["Subject"] and "/settings/notifications" in mail["Text"], mail["Subject"])
st, r = alice.api("PUT", "/v1/notification-settings", {"email": {"workshop.bogus": True}})
check("unknown kinds are refused", st == 400, st)

# --- bulk actions are limited to your own notifications -----------------------
ids = notes(alice, "all")[0]["ids"]
st, r = owner.api("POST", "/v1/notifications/bulk", {"action": "delete", "ids": ids})
check("someone else cannot delete your notifications", st == 200 and r["changed"] == 0 and unread(alice) == 1, r)
alice.api("POST", "/v1/notifications/bulk", {"action": "read", "ids": ids})
check("mark as read", unread(alice) == 0, unread(alice))
alice.api("POST", "/v1/notifications/bulk", {"action": "unread", "ids": ids})
check("mark as unread", unread(alice) == 1, unread(alice))
st, r = alice.api("POST", "/v1/notifications/bulk", {"action": "archive", "ids": ids})
check("unknown bulk action is refused", st == 400, st)
alice.api("POST", "/v1/notifications/read-all")
check("mark all as read", unread(alice) == 0 and len(notes(alice, "all")) >= 2, notes(alice, "all"))
alice.api("POST", "/v1/notifications/bulk", {"action": "delete", "ids": ids})
check("delete", all(n["ids"] != ids for n in notes(alice, "all")), notes(alice, "all"))

# --- removal, ownership, cancelled invitations ---------------------------------
owner.api("DELETE", W + "/members/%d" % alice.user_id)
n = notes(alice)
check("a removed member is told", len(n) == 1 and n[0]["text"] == "%s removed you from Signal Lab." % owner.email, n)
mails = count_mails(bob.email, "owner")
owner.api("POST", W + "/transfer", {"user_id": bob.user_id})
n = notes(bob)
check("the new owner is told", any(x["text"] == "%s made you the owner of Signal Lab." % owner.email for x in n), n)
wait_for_mail(bob.email, mails, "owner")
print("PASS ownership emails are on by default")

st, inv = bob.api("POST", W + "/invitations", {"email": alice.email, "role": "viewer"})
fresh = [x for x in notes(alice) if x["kind"] == "workshop.invited"]
check("re-inviting notifies again", len(fresh) == 1, notes(alice))
bob.api("DELETE", W + "/invitations/%d" % inv["id"])
remaining = {i for x in notes(alice, "all") for i in x["ids"]}
check("cancelling the invitation removes exactly that notification",
      not (set(fresh[0]["ids"]) & remaining) and len(remaining) >= 1, (fresh, remaining))

# --- leaving and deleting --------------------------------------------------------
_, w2 = owner.api("POST", "/v1/workshops", {"name": "Valve Shed"})
W2 = "/v1/workshops/" + w2["slug"]
_, i1 = owner.api("POST", W2 + "/invitations", {"email": alice.email, "role": "member"})
_, i2 = owner.api("POST", W2 + "/invitations", {"email": bob.email, "role": "viewer"})
alice.api("POST", "/v1/invitations/%d/accept" % i1["id"])
bob.api("POST", "/v1/invitations/%d/accept" % i2["id"])
owner.api("POST", "/v1/notifications/read-all")
alice.api("DELETE", W2 + "/members/%d" % alice.user_id)
n = notes(owner)
check("the owner is told when someone leaves", len(n) == 1 and n[0]["text"] == "%s left Valve Shed." % alice.email, n)
mails = count_mails(bob.email, "deleted")
st, _ = owner.api("DELETE", W2, {"confirm_name": "Valve Shed"})
check("owner deletes the workshop", st == 204, st)
n = [x for x in notes(bob) if x["kind"] == "workshop.deleted"]
check("every remaining member is told, and that content stays",
      len(n) == 1 and n[0]["text"] == "%s deleted the workshop Valve Shed. Content made there stays on a09f." % owner.email, n)
check("the person who deleted it is not notified", not any(x["kind"] == "workshop.deleted" for x in notes(owner, "all")), notes(owner, "all"))
check("someone who already left is not notified", not any(x["kind"] == "workshop.deleted" for x in notes(alice, "all")), notes(alice, "all"))
wait_for_mail(bob.email, mails, "deleted")
print("PASS members get the deletion by email by default")

print("\nall notification checks passed")
