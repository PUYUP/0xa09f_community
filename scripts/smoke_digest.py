#!/usr/bin/env python3
"""
End-to-end check of the weekly summary email (opt-in, Email settings):

  python3 scripts/smoke_digest.py

Needs auth, api and the infrastructure running (make smoke runs it).
"""
import os
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Member, check, count_mails, wait_for_mail  # noqa: E402

a = Member("dga")
st, w = a.api("POST", "/v1/workshops", {"name": "Digest Bench", "description": "", "visibility": "public"})
st, dev = a.api("POST", f"/v1/workshops/{w['slug']}/assets", {"kind": "device", "name": "Grundig Satellit 2000", "first_entry": "FM dead, AM fine."})
a.api("POST", f"/v1/assets/{dev['id']}/help", {"note": "FM IF stage silent, 10.7 MHz filter?"})

st, s = a.api("GET", "/v1/notification-settings")
row = [x for x in s["settings"] if x["kind"] == "digest.weekly"]
check("the weekly summary is a choice in Email settings, off by default", row and row[0]["email_available"] and not row[0]["email_enabled"], row)
st, r = a.api("PUT", "/v1/notification-settings", {"email": {"digest.weekly": True}})
st, s = a.api("GET", "/v1/notification-settings")
check("...and can be turned on", any(x["kind"] == "digest.weekly" and x["email_enabled"] for x in s["settings"]), st)

before = count_mails(a.email, "Your week")
st, r = a.api("POST", "/v1/me/digest")
check("send me this week's summary now", st == 200 and r.get("sent") is True, (st, r))
msg = wait_for_mail(a.email, before, "Your week")
body = msg.get("Text", "")
check("...with the workshop's week, who needs help, and how to turn it off",
      "Grundig Satellit 2000" in body and "NEEDS HELP" in body and "1 repair or project started" in body and "/settings/notifications" in body, body[:800])
st, r = a.api("POST", "/v1/me/digest")
check("...at most once in 15 minutes", st == 429, st)

b = Member("dgb")
st, r = b.api("POST", "/v1/me/digest")
check("someone in no workshop gets the open workshops' week (or nothing)", st == 200 and "sent" in r, (st, r))

print("all digest checks passed")
