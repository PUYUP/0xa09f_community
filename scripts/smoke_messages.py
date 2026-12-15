#!/usr/bin/env python3
"""
End-to-end check of workshop services and private messages: a workshop lists
what it offers, a visitor asks about one (a message to the owner, by email
too), the two talk, one blocks the other; the web pages show it all.

  python3 scripts/smoke_messages.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, count_mails, wait_for_mail  # noqa: E402

owner, admin, visitor, stranger = Member("svo"), Member("sva"), Member("svv"), Member("svs")
u = secrets.token_hex(3)

# ---- services -------------------------------------------------------------------
st, w = owner.api("POST", "/v1/workshops", {"name": f"Cal Lab {u}", "description": "", "visibility": "public"})
assert st == 201, (st, w)
S = f"/v1/workshops/{w['slug']}"
st, inv = owner.api("POST", f"{S}/invitations", {"email": admin.email, "role": "admin"})
st, mine = admin.api("GET", "/v1/invitations")
admin.api("POST", f"/v1/invitations/{mine['invitations'][0]['id']}/accept")

st, r = call("GET", API + f"{S}/services")
check("a workshop starts with no services, seen signed out", st == 200 and r["services"] == [] and "calibration" in r["categories"], (st, r))
st, r = visitor.api("POST", f"{S}/services", {"category": "calibration", "name": "x"})
check("visitors may not add services", st == 403, st)
st, r = owner.api("POST", f"{S}/services", {"category": "nonsense", "name": "x"})
check("a service needs a known kind", st == 400 and r.get("field") == "category", (st, r))
st, r = owner.api("POST", f"{S}/services", {"category": "calibration", "name": " "})
check("...and a name", st == 400 and r.get("field") == "name", (st, r))
st, cal = owner.api("POST", f"{S}/services", {"category": "calibration", "name": "Multimeter calibration",
                                               "description": "Fluke, Keysight, Brymen.\nWith a certificate.", "price": "From $40"})
check("the owner adds a service", st == 201 and cal["price"] == "From $40", (st, cal))
st, rep = admin.api("POST", f"{S}/services", {"category": "repair", "name": "Scope repair"})
check("an admin adds one too", st == 201, (st, rep))
st, r = call("GET", API + f"{S}/services")
check("they are listed in order", [s["name"] for s in r["services"]] == ["Multimeter calibration", "Scope repair"], r)
st, ws = call("GET", API + S)
check("the workshop shows the kinds it offers", ws.get("service_categories") == ["calibration", "repair"], ws.get("service_categories"))
st, r = admin.api("PATCH", f"/v1/services/{rep['id']}", {"name": "Oscilloscope repair", "price": "Ask for a quote"})
check("an admin edits a service (other fields kept)", st == 200 and r["name"] == "Oscilloscope repair" and r["category"] == "repair", (st, r))
st, one = visitor.api("GET", f"/v1/services/{cal['id']}")
check("one service with who answers", st == 200 and one["workshop"]["owner_handle"] == owner.handle, (st, one))

st, priv = owner.api("POST", "/v1/workshops", {"name": f"Hidden {u}", "description": "", "visibility": "private"})
st, hid = owner.api("POST", f"/v1/workshops/{priv['slug']}/services", {"category": "testing", "name": "Secret"})
st, r = visitor.api("GET", f"/v1/services/{hid['id']}")
check("a private workshop's service is not found by others", st == 404, st)
st, r = visitor.api("POST", "/v1/conversations", {"service_id": hid["id"], "body": "hi"})
check("...and cannot be asked about", st == 404, st)

# ---- asking about a service ----------------------------------------------------------
st, r = owner.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "me?"})
check("the owner cannot ask themselves", st == 400, (st, r))
st, r = visitor.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "   "})
check("a message needs text", st == 400 and r.get("field") == "body", (st, r))
mails = count_mails(owner.email, "sent you a message")
st, conv = visitor.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "Can you calibrate a Fluke 87V? I am in Bandung."})
check("a visitor asks about a service", st == 201 and conv["id"], (st, conv))
C = f"/v1/conversations/{conv['id']}"
msg = wait_for_mail(owner.email, mails, "sent you a message")
check("the owner gets an email with the link", f"/messages/{conv['id']}" in msg.get("Text", ""), msg.get("Text"))

st, n = owner.api("GET", "/v1/notifications/count")
check("the owner's Messages icon counts it", n.get("unread_messages") == 1, n)
st, n = visitor.api("GET", "/v1/notifications/count")
check("...not the sender's", n.get("unread_messages") == 0, n)
st, lst = owner.api("GET", "/v1/conversations")
c0 = lst["conversations"][0]
check("the owner's list shows it, unread", c0["id"] == conv["id"] and c0["unread"] and c0["other"]["handle"] == visitor.handle
      and c0["last_message"].startswith("Can you calibrate"), c0)
st, full = owner.api("GET", C)
m0 = full["messages"][0]
check("the message names the service and workshop", m0["service"] and m0["service"]["name"] == "Multimeter calibration"
      and m0["service"]["workshop_slug"] == w["slug"] and not m0["mine"], m0)
st, n = owner.api("GET", "/v1/notifications/count")
check("reading it clears the count", n.get("unread_messages") == 0, n)
st, r = stranger.api("GET", C)
check("nobody else can read it", st == 404, st)
st, r = stranger.api("POST", f"{C}/messages", {"body": "hi"})
check("...or write in it", st == 404, st)

st, r = owner.api("POST", f"{C}/messages", {"body": "Yes, about a week. Post it to us."})
check("the owner replies", st == 201 and r["mine"], (st, r))
st, again = visitor.api("POST", "/v1/conversations", {"to": owner.handle, "body": "Great, sending it Monday."})
check("writing to the same person continues the conversation", st == 201 and again["id"] == conv["id"], (st, again))
st, full = visitor.api("GET", C)
check("both see the whole conversation, newest first",
      [m["body"][:5] for m in full["messages"]] == ["Great", "Yes, ", "Can y"] and full["messages"][0]["mine"], full["messages"])
st, r = admin.api("POST", "/v1/conversations", {"to": "@" + owner.handle.upper(), "body": "Hi boss"})
check("a message to @Handle (any case) works", st == 201 and r["id"] != conv["id"], (st, r))
st, r = visitor.api("POST", "/v1/conversations", {"to": "nobody_" + u, "body": "hi"})
check("an unknown handle is refused", st == 404, st)

# ---- blocking ---------------------------------------------------------------------
st, _ = owner.api("PUT", f"{C}/block")
check("the owner blocks the visitor", st == 204, st)
st, full = owner.api("GET", C)
check("...and sees that", full["blocked"], full)
st, r = visitor.api("POST", f"{C}/messages", {"body": "hello?"})
check("the blocked person's messages are refused", st == 403 and r["error"] == "cannot_message", (st, r))
st, r = visitor.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "hello?"})
check("...asking about a service too", st == 403, st)
st, r = owner.api("POST", f"{C}/messages", {"body": "x"})
check("the blocker cannot write either until they unblock", st == 403, (st, r))
st, _ = owner.api("DELETE", f"{C}/block")
st, r = visitor.api("POST", f"{C}/messages", {"body": "hello again"})
check("after unblocking, messages go through", st == 201, (st, r))

# ---- removing a service keeps the messages --------------------------------------------
st, _ = visitor.api("DELETE", f"/v1/services/{cal['id']}")
check("visitors may not remove a service", st == 403, st)
st, _ = owner.api("DELETE", f"/v1/services/{cal['id']}")
check("the owner removes a service", st == 204, st)
st, full = owner.api("GET", C)
check("messages about it stay, without the link", full["messages"][-1]["service"] is None and len(full["messages"]) == 4, full["messages"][-1])

# ---- web pages -------------------------------------------------------------------
b = Browser()
st, _, html = b.get(f"/w/{w['slug']}/services")
check("the services page is public", st == 200 and "Oscilloscope repair" in html and "Ask about this" in html, st)
check("...and asking leads to logging in", f"/login?next=%2Fmessages%2Fnew%3Fservice%3D{rep['id']}" in html, "no login link")
b.login(visitor)
st, _, html = b.get(f"/messages/new?service={rep['id']}")
check("the ask page names the service", st == 200 and "Oscilloscope repair" in html and "Ask about a service" in html, st)
st, loc, _ = b.post(f"/messages/new?service={rep['id']}", body="Do you fix a Rigol DS1054Z?")
check("sending from the web goes to the conversation", st == 303 and loc == f"/messages/{conv['id']}", (st, loc))
st, _, html = b.get(f"/messages/{conv['id']}")
check("the conversation page shows it", st == 200 and "Rigol DS1054Z" in html and "About" in html, st)
st, _, html = b.get("/messages")
check("the inbox lists it", st == 200 and f"/messages/{conv['id']}" in html, st)
st, loc, _ = b.post(f"/messages/{conv['id']}?/reply", body="Thanks!")
check("a reply from the web", st in (200, 303), (st, loc))
st, _, html = b.get(f"/u/{owner.handle}")
check("a profile has a Message button", f"/messages/new?to={owner.handle}" in html, "no button")

ob = Browser()
ob.login(owner)
st, _, html = ob.get("/")
check("the header shows unread messages", "Messages, 2 unread" in html, "no count")
st, loc, _ = ob.post(f"/w/{w['slug']}/services?/create", category="testing", name="Tube testing", description="", price="")
st, r = call("GET", API + f"{S}/services")
check("an owner adds a service from the web", any(s["name"] == "Tube testing" for s in r["services"]), r)

print("smoke_messages: all checks passed")
