#!/usr/bin/env python3
"""
End-to-end check of workshop services and private messages: a workshop lists
what it offers (in the order it chooses, found on Discover by kind), a
visitor asks about one (a conversation with the workshop: its owner and
admins answer, all by email), people write to each other, block, hide and
report; the web pages show it all.

  python3 scripts/smoke_messages.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import re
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
owner.api("POST", f"{S}/invitations", {"email": admin.email, "role": "admin"})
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

st, _ = visitor.api("POST", f"/v1/services/{rep['id']}/move", {"direction": "up"})
check("visitors may not reorder", st == 403, st)
st, _ = admin.api("POST", f"/v1/services/{rep['id']}/move", {"direction": "up"})
st, r = call("GET", API + f"{S}/services")
check("an admin moves a service up", st == 200 and [s["name"] for s in r["services"]] == ["Oscilloscope repair", "Multimeter calibration"], r)
st, _ = admin.api("POST", f"/v1/services/{rep['id']}/move", {"direction": "up"})
st, r = call("GET", API + f"{S}/services")
check("...the first one stays first", [s["name"] for s in r["services"]][0] == "Oscilloscope repair", r)
st, _ = owner.api("POST", f"/v1/services/{rep['id']}/move", {"direction": "down"})
st, r = call("GET", API + f"{S}/services")
check("...and back down", [s["name"] for s in r["services"]] == ["Multimeter calibration", "Oscilloscope repair"], r)
st, r = owner.api("POST", f"/v1/services/{rep['id']}/move", {"direction": "sideways"})
check("...only up or down", st == 400, st)

st, one = visitor.api("GET", f"/v1/services/{cal['id']}")
check("one service with its workshop", st == 200 and one["workshop"]["slug"] == w["slug"], (st, one))
st, priv = owner.api("POST", "/v1/workshops", {"name": f"Hidden {u}", "description": "", "visibility": "private"})
st, hid = owner.api("POST", f"/v1/workshops/{priv['slug']}/services", {"category": "testing", "name": "Secret"})
st, r = visitor.api("GET", f"/v1/services/{hid['id']}")
check("a private workshop's service is not found by others", st == 404, st)
st, r = visitor.api("POST", "/v1/conversations", {"service_id": hid["id"], "body": "hi"})
check("...and cannot be asked about", st == 404, st)

# ---- Discover by kind of service --------------------------------------------------------
st, d = call("GET", API + f"/v1/discover/workshops?service=calibration&q=cal+lab+{u}")
found = [x for x in d.get("workshops", []) if x["slug"] == w["slug"]]
check("Discover finds it by kind of service, with its kinds", st == 200 and found and found[0]["service_categories"] == ["calibration", "repair"], (st, d))
st, d = call("GET", API + f"/v1/discover/workshops?service=testing&q=cal+lab+{u}")
check("...not under a kind it does not offer", st == 200 and not any(x["slug"] == w["slug"] for x in d["workshops"]), d)
st, d = call("GET", API + "/v1/discover/workshops?service=juggling")
check("...and refuses unknown kinds", st == 400, st)

# ---- asking about a service: a conversation with the workshop ------------------------------
st, r = owner.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "me?"})
check("the owner cannot ask their own workshop", st == 400, (st, r))
st, r = admin.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "me?"})
check("...nor can its admins", st == 400, (st, r))
st, r = visitor.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "   "})
check("a message needs text", st == 400 and r.get("field") == "body", (st, r))
om, am = count_mails(owner.email, "a message"), count_mails(admin.email, "a message")
st, conv = visitor.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "Can you calibrate a Fluke 87V? I am in Bandung."})
check("a visitor asks about a service", st == 201 and conv["id"], (st, conv))
C = f"/v1/conversations/{conv['id']}"
msg = wait_for_mail(owner.email, om, "a message")
check("the owner gets an email naming the workshop", f"Cal Lab {u}" in msg.get("Subject", "") and f"/messages/{conv['id']}" in msg.get("Text", ""), msg.get("Subject"))
msg = wait_for_mail(admin.email, am, "a message")
check("...and so does the admin", f"/messages/{conv['id']}" in msg.get("Text", ""), msg.get("Subject"))

for who, m in (("owner", owner), ("admin", admin)):
    st, n = m.api("GET", "/v1/notifications/count")
    check(f"the {who}'s Messages icon counts it", n.get("unread_messages") == 1, n)
st, n = visitor.api("GET", "/v1/notifications/count")
check("...not the asker's", n.get("unread_messages") == 0, n)

st, lst = admin.api("GET", "/v1/conversations")
c0 = lst["conversations"][0]
check("the admin's list shows who asks which workshop", c0["id"] == conv["id"] and c0["kind"] == "workshop" and c0["as_staff"]
      and c0["other"]["handle"] == visitor.handle and c0["workshop"]["slug"] == w["slug"] and c0["unread"], c0)
st, lst = visitor.api("GET", "/v1/conversations")
c0 = lst["conversations"][0]
check("the asker's list shows the workshop", c0["id"] == conv["id"] and not c0["as_staff"] and c0["other"] is None
      and c0["workshop"]["name"] == f"Cal Lab {u}" and not c0["unread"], c0)

st, full = owner.api("GET", C)
m0 = full["messages"][0]
check("the message names the service and its sender", m0["service"]["name"] == "Multimeter calibration"
      and m0["sender"]["handle"] == visitor.handle and not m0["mine"] and full["as_staff"] and full["cannot_reply"] == "", full)
st, n = owner.api("GET", "/v1/notifications/count")
check("reading it clears the owner's count", n.get("unread_messages") == 0, n)
st, n = admin.api("GET", "/v1/notifications/count")
check("...not the admin's (each reads for themselves)", n.get("unread_messages") == 1, n)
st, r = stranger.api("GET", C)
check("nobody else can read it", st == 404, st)
st, r = stranger.api("POST", f"{C}/messages", {"body": "hi"})
check("...or write in it", st == 404, st)

vm = count_mails(visitor.email, "a message")
st, r = admin.api("POST", f"{C}/messages", {"body": "Yes, about a week. Post it to us."})
check("the admin answers for the workshop", st == 201 and r["mine"], (st, r))
msg = wait_for_mail(visitor.email, vm, "a message")
check("the asker's email says who and from which workshop", f"of Cal Lab {u}" in msg.get("Subject", ""), msg.get("Subject"))
st, full = visitor.api("GET", C)
check("the asker sees who answered", full["messages"][0]["sender"]["handle"] == admin.handle and not full["messages"][0]["mine"], full["messages"][0])
st, n = owner.api("GET", "/v1/notifications/count")
check("a colleague's answer is not news for the owner", n.get("unread_messages") == 0, n)
st, again = visitor.api("POST", "/v1/conversations", {"service_id": rep["id"], "body": "And my Rigol scope?"})
check("asking about another of its services continues the conversation", st == 201 and again["id"] == conv["id"], (st, again))
st, person = visitor.api("POST", "/v1/conversations", {"to": owner.handle, "body": "A private word."})
check("writing to the owner as a person is another conversation", st == 201 and person["id"] != conv["id"], (st, person))
P = f"/v1/conversations/{person['id']}"
st, r = admin.api("GET", P)
check("...which the admin cannot read", st == 404, st)
st, r = admin.api("POST", "/v1/conversations", {"to": "@" + owner.handle.upper(), "body": "Hi boss"})
check("a message to @Handle (any case) works", st == 201, (st, r))
st, r = visitor.api("POST", "/v1/conversations", {"to": "nobody_" + u, "body": "hi"})
check("an unknown handle is refused", st == 404, st)

# ---- blocking ---------------------------------------------------------------------
st, _ = owner.api("PUT", f"{C}/block")
check("the owner blocks the asker for the workshop", st == 204, st)
st, full = admin.api("GET", C)
check("...every admin sees that", full["blocked"] and "blocked this person" in full["cannot_reply"], full)
st, r = visitor.api("POST", f"{C}/messages", {"body": "hello?"})
check("the blocked asker's messages are refused", st == 403 and r["error"] == "cannot_message", (st, r))
st, r = visitor.api("POST", "/v1/conversations", {"service_id": cal["id"], "body": "hello?"})
check("...asking about a service too", st == 403, st)
st, r = visitor.api("POST", f"{P}/messages", {"body": "still friends?"})
check("...but not their two-person conversation", st == 201, (st, r))
st, _ = admin.api("DELETE", f"{C}/block")
st, r = visitor.api("POST", f"{C}/messages", {"body": "hello again"})
check("an admin unblocks them; messages go through", st == 201, (st, r))
st, _ = visitor.api("PUT", f"{C}/block")
st, r = admin.api("POST", f"{C}/messages", {"body": "?"})
check("the asker blocks the workshop: its admins cannot write", st == 403 and "no longer takes messages" in r["message"], (st, r))
st, r = visitor.api("POST", f"{C}/messages", {"body": "x"})
check("...nor the asker, until they unblock", st == 403, (st, r))
visitor.api("DELETE", f"{C}/block")
st, _ = owner.api("PUT", f"{P}/block")
st, r = visitor.api("POST", f"{P}/messages", {"body": "hello?"})
check("two people: a blocked person's messages are refused", st == 403, (st, r))
owner.api("DELETE", f"{P}/block")

# ---- hiding and reporting --------------------------------------------------------------
st, _ = visitor.api("PUT", f"{C}/hide")
check("the asker hides the conversation", st == 204, st)
st, lst = visitor.api("GET", "/v1/conversations")
check("...it leaves their list", all(x["id"] != conv["id"] for x in lst["conversations"]), lst)
st, lst = admin.api("GET", "/v1/conversations")
check("...not the others' lists", any(x["id"] == conv["id"] for x in lst["conversations"]), lst)
admin.api("POST", f"{C}/messages", {"body": "Any news?"})
st, lst = visitor.api("GET", "/v1/conversations")
check("...and comes back with a new message", any(x["id"] == conv["id"] and x["unread"] for x in lst["conversations"]), lst)

st, full = owner.api("GET", C)
theirs = next(m for m in full["messages"] if not m["mine"] and m["sender"]["handle"] == visitor.handle)
own = next(m for m in full["messages"] if m["sender"]["handle"] == admin.handle)
st, _ = owner.api("POST", f"/v1/messages/{theirs['id']}/report", {"reason": "spam"})
check("the owner reports the asker's message", st == 204, st)
st, _ = owner.api("POST", f"/v1/messages/{theirs['id']}/report", {"reason": "spam"})
check("...twice changes nothing", st == 204, st)
st, _ = admin.api("POST", f"/v1/messages/{own['id']}/report", {})
check("nobody reports their own message", st == 400, st)
st, _ = stranger.api("POST", f"/v1/messages/{theirs['id']}/report", {})
check("nor one they cannot read", st == 404, st)

# ---- repairs done under a service -------------------------------------------------------
st, dev = admin.api("POST", f"{S}/assets", {"kind": "device", "name": "Fluke 87V", "brand": "Fluke", "model": "87V",
                                             "status": "received", "service_id": cal["id"]})
check("a repair is added under a service", st == 201 and dev.get("service", {}).get("id") == cal["id"], (st, dev))
st, d = call("GET", API + f"/v1/assets/{dev['id']}")
check("...which its page shows, to anyone", st == 200 and d["service"]["name"] == "Multimeter calibration", d.get("service"))
st, other = owner.api("POST", f"{S}/assets", {"kind": "device", "name": "Rigol scope", "status": "done", "service_id": rep["id"]})
st, r = owner.api("POST", f"{S}/assets", {"kind": "device", "name": "x", "status": "received", "service_id": hid["id"]})
check("...only one of its own workshop's services", st == 400 and r.get("field") == "service_id", (st, r))
st, r = owner.api("POST", f"{S}/assets", {"kind": "tool", "name": "Scope", "units": 1, "condition": "working", "service_id": cal["id"]})
check("...and only repairs", st == 400, (st, r))
st, r = admin.api("PATCH", f"/v1/assets/{dev['id']}", {"notes": "Display dim."})
check("editing without it keeps the service", st == 200 and r["service"]["id"] == cal["id"], r.get("service"))
st, r = call("GET", API + f"{S}/services")
counts = {x["name"]: (x["repairs"], x["done"]) for x in r["services"]}
check("each service counts its repairs and those done", counts["Multimeter calibration"] == (1, 0) and counts["Oscilloscope repair"] == (1, 1), counts)
st, r = call("GET", API + f"{S}/assets?kind=device&service={cal['id']}")
check("the repairs list filters by service", st == 200 and [a["id"] for a in r["assets"]] == [dev["id"]] and r["total"] == 1, r)
st, r = admin.api("PATCH", f"/v1/assets/{other['id']}", {"service_id": 0})
check("a repair leaves its service with 0", st == 200 and "service" not in r, r)

# ---- removing a service keeps the messages --------------------------------------------
st, _ = visitor.api("DELETE", f"/v1/services/{cal['id']}")
check("visitors may not remove a service", st == 403, st)
st, _ = owner.api("DELETE", f"/v1/services/{cal['id']}")
check("the owner removes a service", st == 204, st)
st, full = owner.api("GET", C)
check("messages about it stay, without the link", full["messages"][-1]["service"] is None and full["messages"][-1]["body"].startswith("Can you"), full["messages"][-1])
st, d = call("GET", API + f"/v1/assets/{dev['id']}")
check("...and its repairs stay, without the service", st == 200 and "service" not in d, d.get("service"))

# ---- web pages -------------------------------------------------------------------
b = Browser()
st, _, html = b.get(f"/w/{w['slug']}/services")
check("the services page is public", st == 200 and "Oscilloscope repair" in html and "Ask about this" in html, st)
check("...and asking leads to logging in", f"/login?next=%2Fmessages%2Fnew%3Fservice%3D{rep['id']}" in html, "no login link")
st, _, html = b.get(f"/workshops/discover?service=repair&q=cal+lab+{u}")
check("Discover filters by kind on the web", st == 200 and f"/w/{w['slug']}" in html and 'aria-current="true"' in html, st)
b.login(visitor)
st, _, html = b.get(f"/messages/new?service={rep['id']}")
check("the ask page names the service and the workshop", st == 200 and "Oscilloscope repair" in html and "its owner and admins" in html, st)
st, loc, _ = b.post(f"/messages/new?service={rep['id']}", body="Do you fix a Rigol DS1054Z?")
check("sending from the web goes to the conversation", st == 303 and loc == f"/messages/{conv['id']}", (st, loc))
st, _, html = b.get(f"/messages/{conv['id']}")
check("the conversation page shows it, with the workshop", st == 200 and "Rigol DS1054Z" in html and f"Cal Lab {u}" in html and "Block workshop" in html, st)
st, _, html = b.get("/messages")
check("the inbox lists it", st == 200 and f"/messages/{conv['id']}" in html, st)
st, loc, _ = b.post(f"/messages/{conv['id']}?/reply", body="Thanks!")
check("a reply from the web", st in (200, 303), (st, loc))
st, loc, _ = b.post(f"/messages/{conv['id']}?/hide")
check("hiding from the web goes back to the inbox", st == 303 and loc == "/messages", (st, loc))
st, _, html = b.get(f"/u/{owner.handle}")
check("a profile has a Message button", f"/messages/new?to={owner.handle}" in html, "no button")

ab = Browser()
ab.login(admin)
st, _, html = ab.get("/")
check("the header shows unread messages", re.search(r"Messages, \d+ unread", html), "no count")
st, _, html = ab.get(f"/messages/{conv['id']}")
check("the admin's page says who asks", st == 200 and "Asking" in html and "Block person" in html and "Report" in html, st)
st, loc, _ = ab.post(f"/w/{w['slug']}/services?/create", category="testing", name="Tube testing", description="", price="")
st, r = call("GET", API + f"{S}/services")
tube = next((s for s in r["services"] if s["name"] == "Tube testing"), None)
check("an admin adds a service from the web", tube is not None, r)
st, loc, _ = ab.post(f"/w/{w['slug']}/services?/move", id=str(tube["id"]), name="Tube testing", direction="up")
st, r = call("GET", API + f"{S}/services")
check("...and moves it up from the web", [s["name"] for s in r["services"]][-2] == "Tube testing", r)
st, _, html = ab.get(f"/w/{w['slug']}/repairs/new?service={tube['id']}")
check("adding a repair from a service picks it", st == 200 and f'<option value="{tube["id"]}" selected' in html, st)
st, loc, _ = ab.post(f"/w/{w['slug']}/repairs/new?/save", kind="device", name="Mullard EL34 quad", status="received",
                     service_id=str(tube["id"]), owner_name="", owner_address="", owner_contact="")
check("...and saving keeps it", st == 303, (st, loc))
st, _, html = ab.get(f"/w/{w['slug']}/services")
check("the services page links to the service's repairs", f"/w/{w['slug']}/repairs?service={tube['id']}" in html and "1 repair" in html, st)
st, _, html = ab.get(f"/w/{w['slug']}/repairs?service={tube['id']}")
check("...which the repairs page lists, filtered", st == 200 and "Mullard EL34 quad" in html and "Service: Tube testing" in html, st)

print("smoke_messages: all checks passed")
