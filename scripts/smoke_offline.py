#!/usr/bin/env python3
"""
What a device kept without a connection and sends later (the web's outbox):
every photo and quick log carries an id of its own, so sending it again keeps
it once, whatever became of it since; only whoever it belongs to can send it;
a long entry is refused, never cut; and the page for when there is no
connection holds nothing of anybody.
  python3 scripts/smoke_offline.py
"""

import json
import os
import sys
import urllib.request
import uuid
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Browser, Member, call, check, png, put  # noqa: E402

owner, member, outsider = Member("ofowner"), Member("ofmember"), Member("ofout")
st, w = owner.api("POST", "/v1/workshops", {"name": "Basement Bench", "description": "", "visibility": "public"})
slug = w["slug"]
st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": member.email, "role": "member"})
member.api("POST", f"/v1/invitations/{inv['id']}/accept")
me = owner.api("GET", "/v1/me")[1]["user_id"]
other = member.api("GET", "/v1/me")[1]["user_id"]
new = lambda: str(uuid.uuid4())  # noqa: E731


def device(name):
    return owner.api("POST", f"/v1/workshops/{slug}/assets", {"kind": "device", "name": name})[1]


def upload(where, m=owner):
    img = png(90, 80)
    st, up = m.api("POST", where, {"content_type": "image/png", "size": len(img)})
    if st != 200:
        return ""
    put(up["url"], img, up["headers"])
    return up["key"]


def draft_on(item):
    """The owner's own draft on it, as the item's page shows it."""
    return next((d for d in owner.api("GET", f"/v1/assets/{item}")[1].get("drafts", []) if d.get("mine")), {})


# --- photos for an item's entry -----------------------------------------------------------
radio = device("Loewe Opta 4711")
to, up = f"/v1/assets/{radio['id']}/notes", f"/v1/assets/{radio['id']}/log/photos/upload"
p1 = new()
st, n1 = owner.api("POST", to, {"body": "C12 bulging", "photo_key": upload(up), "send_id": p1, "by": me})
check("a photo kept on a device is sent", st == 201 and n1.get("photo"), (st, n1))
st, again = owner.api("POST", to, {"body": "C12 bulging", "photo_key": upload(up), "send_id": p1, "by": me})
check("sent again, it is the same one", st == 200 and again.get("id") == n1["id"] and again.get("photo"), (st, again))
st, again = owner.api("POST", to, {"photo_key": "gone/already.png", "send_id": p1, "by": me})
check("...also when its upload is gone by then", st == 200 and again.get("id") == n1["id"], (st, again))

p2, keys = new(), [upload(up) for _ in range(4)]
with ThreadPoolExecutor(4) as pool:
    got = list(pool.map(lambda k: owner.api("POST", to, {"photo_key": k, "send_id": p2, "by": me}), keys))
check("four times at once: kept once", sorted(s for s, _ in got) == [200, 200, 200, 201] and len({n.get("id") for _, n in got}) == 1, got)
mine = draft_on(radio["id"]).get("notes") or []
check("the draft has the two photos", len(mine) == 2, mine)

st, r = owner.api("POST", to, {"photo_key": upload(up), "send_id": new(), "by": other})
check("kept by someone else on this device: not sent in this person's name", st == 409 and r["error"] == "other_person", (st, r))
st, r = owner.api("POST", to, {"photo_key": upload(up), "send_id": "not-an-id", "by": me})
check("an id that is none is refused", st == 400, (st, r))
st, r = member.api("POST", to, {"photo_key": upload(up, member), "send_id": p1, "by": other})
check("another person's device may use the same id: it is its own", st == 201 and r["id"] != n1["id"], (st, r))
st, r = outsider.api("POST", to, {"body": "x", "send_id": new()})
check("nobody outside the workshop can send anything there", st in (403, 404), (st, r))

st, r = owner.api("DELETE", f"/v1/notes/{n1['id']}")
check("its author takes the first photo off", st in (200, 204), (st, r))
st, r = owner.api("POST", to, {"photo_key": upload(up), "send_id": p1, "by": me})
check("...and it does not come back when the device sends it again", st == 200 and r.get("gone") and not r["id"], (st, r))
st, e = owner.api("POST", f"/v1/assets/{radio['id']}/log", {"body": "Recapped.", "draft_id": n1["draft_id"]})
check("the entry is posted with the other", st == 201 and len(e.get("photos", [])) == 1, (st, e))
st, r = owner.api("POST", to, {"photo_key": upload(up), "send_id": p2, "by": me})
check("...which does not start a new draft when it is sent again", st == 200 and r.get("gone"), (st, r))

# --- quick logs ------------------------------------------------------------------------------
ql = f"/v1/workshops/{slug}/quick-logs"
l1 = new()
said = {"body": "<p>No signal in the basement. F2 blown.</p>", "send_id": l1, "by": me, "started_at": "2026-11-20T19:40:00Z", "worked_on": "2026-11-20"}
st, q1 = owner.api("POST", ql, said)
check("a quick log written without a connection is sent", st == 201 and "F2 blown" in q1["body"], (st, q1))
check("...with when it was written", datetime.fromisoformat(q1["started_at"]) == datetime.fromisoformat("2026-11-20T19:40:00+00:00"), q1.get("started_at"))
with ThreadPoolExecutor(3) as pool:
    got = list(pool.map(lambda _: owner.api("POST", ql, said), range(3)))
check("sent again, it is the same one", all(s == 200 and r["id"] == q1["id"] and not r["gone"] for s, r in got), got)
l2 = new()
with ThreadPoolExecutor(4) as pool:
    got = list(pool.map(lambda _: owner.api("POST", ql, {"body": "once", "send_id": l2, "by": me}), range(4)))
check("four times at once: one quick log", sorted(s for s, _ in got) == [200, 200, 200, 201] and len({r["id"] for _, r in got}) == 1, got)
st, r = owner.api("POST", ql, {"body": "x", "send_id": new(), "by": other})
check("...not in someone else's name", st == 409, (st, r))
st, r = owner.api("POST", ql, {"body": "x", "send_id": new(), "by": me, "worked_on": "2031-01-01"})
check("...nor for a day to come", st == 400, (st, r))
st, r = owner.api("POST", ql, {"body": "x", "send_id": new(), "by": me, "started_at": "1850-01-01T00:00:00Z"})
check("...nor written long ago", st == 400, (st, r))
st, r = owner.api("DELETE", f"/v1/drafts/{got[0][1]['id']}")
st, r = owner.api("POST", ql, {"body": "once", "send_id": l2, "by": me})
check("discarded, it does not come back", st == 200 and r["gone"], (st, r))

# Its photos follow it, wherever it was assigned meanwhile.
tape = device("Revox B77")
qn, qu = f"/v1/drafts/{q1['id']}/notes", f"/v1/drafts/{q1['id']}/photos/upload"
st, r = owner.api("POST", qn, {"photo_key": upload(qu), "send_id": new(), "by": me})
check("a photo joins it", st == 201, (st, r))
st, r = member.api("POST", qn, {"body": "x", "send_id": new()})
check("...its author's only", st == 403 and r.get("error"), (st, r))
late = new()
st, r = member.api("POST", f"/v1/drafts/{q1['id']}/assign", {"asset_id": tape["id"]})
check("someone else assigns it to the tape deck", st == 200, (st, r))
st, r = owner.api("POST", qn, {"photo_key": upload(qu), "send_id": late, "by": me})
check("a photo still on its author's device joins it there", st == 201 and r["draft_id"] == q1["id"], (st, r))
dr = draft_on(tape["id"])
check("...and is shown in the draft on the tape deck, with the day of the work", len(dr.get("notes", [])) == 2 and dr.get("worked_on", "").startswith("2026-11-20"), dr)
l3 = new()
st, q3 = owner.api("POST", ql, {"body": "Head 2 dirty.", "send_id": l3, "by": me})
st, r = owner.api("POST", f"/v1/drafts/{q3['id']}/assign", {"asset_id": tape["id"]})
check("another quick log joins that draft", st == 200 and r["draft_id"] == q1["id"], (st, r))
st, r = owner.api("POST", f"/v1/drafts/{q3['id']}/notes", {"body": "x", "send_id": new()})
check("its own address is gone", st == 404, (st, r))
st, r = owner.api("POST", ql, {"send_id": l3, "by": me})
check("...but the device hears where it is now", st == 200 and r["id"] == q1["id"] and not r["gone"], (st, r))

# --- long text: refused, never cut -----------------------------------------------------------
amp = device("Quad 33")
st, r = owner.api("PUT", f"/v1/assets/{amp['id']}/draft", {"body": "a" * 20000})
check("a draft can be 20,000 characters", st == 200, (st, r))
st, r = owner.api("PUT", f"/v1/assets/{amp['id']}/draft", {"body": "a" * 20001})
check("...not one more", st == 400 and "20000" in r["message"], (st, r))
st, r = owner.api("POST", f"/v1/assets/{amp['id']}/draft/lines", {"line": "one line more"})
check("a line that does not fit is refused, nothing is cut", st == 400 and len(draft_on(amp["id"])["body"]) == 20000, (st, r))
st, big = owner.api("POST", ql, {"body": "b" * 9000})
st, r = owner.api("POST", f"/v1/drafts/{big['id']}/assign", {"asset_id": amp["id"]})
check("a quick log that does not fit in the draft there is not joined", st == 400 and "20000" in r["message"], (st, r))
st, r = owner.api("GET", f"/v1/drafts/{big['id']}")
check("...and is still whole", st == 200 and len(r["quick_log"]["body"]) == 9000, (st, list(r)))
st, e = owner.api("POST", f"/v1/assets/{amp['id']}/log", {"body": "c" * 20000})
check("an entry of 20,000 characters is posted", st == 201 and len(e["body"]) == 20000, st)

# --- the web ------------------------------------------------------------------------------------
ob, anon = Browser(), Browser()
ob.login(owner)


def send(b, method, path, body=None):
    from testkit import WEB
    req = urllib.request.Request(WEB + path, method=method, data=json.dumps(body).encode() if body is not None else None,
                                 headers={"content-type": "application/json", "x-a09f-draft": "1", "x-a09f-upload": "1", "origin": WEB})
    st, _, h = b._open(req)
    try:
        return st, json.loads(h)
    except ValueError:
        return st, {}


st, r = send(ob, "GET", "/me/id")
check("the outbox asks who is logged in", st == 200 and r == {"user_id": me}, (st, r))
st, r = send(anon, "GET", "/me/id")
check("...nobody: 401", st == 401, (st, r))
w1 = new()
st, r = send(ob, "POST", f"/w/{slug}/unfinished", {"body": "From the web", "send_id": w1, "by": me, "started_at": "2026-12-01T08:00:00Z", "worked_on": "2026-12-01"})
check("a quick log through the web", st in (200, 201) and r.get("id"), (st, r))
st, r2 = send(ob, "POST", f"/w/{slug}/unfinished", {"body": "From the web", "send_id": w1, "by": me})
check("...kept once", st in (200, 201) and r2["id"] == r["id"] and not r2["gone"], (st, r2))
st, r2 = send(ob, "POST", f"/w/{slug}/unfinished", {"body": "x", "send_id": new(), "by": other})
check("...and not in someone else's name", st == 409, (st, r2))
img = png(90, 80)
for what, ask, keep in (("quick log", f"/w/{slug}/unfinished/{r['id']}/photos", f"/w/{slug}/unfinished/{r['id']}/notes"),
                        ("item", f"/w/{slug}/inventory/{tape['id']}/log-photos", f"/w/{slug}/inventory/{tape['id']}/draft-photo")):
    st, u = send(ob, "POST", ask, {"content_type": "image/png", "size": len(img)})
    put(u["url"], img, u["headers"])
    one = new()
    st, a1 = send(ob, "POST", keep, {"photo_key": u["key"], "body": "D4 cracked", "caption": "D4 cracked", "send_id": one, "by": me})
    check(f"a photo of a {what} through the web, with its caption", st in (200, 201) and a1.get("body") == "D4 cracked" and a1.get("photo"), (st, a1))
    st, a2 = send(ob, "POST", keep, {"photo_key": u["key"], "send_id": one, "by": me})
    check("...kept once", st in (200, 201) and a2.get("id") == a1["id"], (st, a2))

st, _, page = anon.get("/offline")
check("the page for no connection opens for anyone", st == 200 and "connection" in page, st)
check("...nor is it for search engines", "noindex" in page, "")
print("offline: done")
