#!/usr/bin/env python3
"""
Security fixes from the audit stay fixed:
  - security headers and the Content-Security-Policy on every page
  - "go back" redirects only ever stay on the site (no 500s on odd input)
  - the API refuses oversized request bodies
  - racing a removal against an ownership transfer never leaves a workshop
    without exactly one owner (roles are decided on locked rows)
  - one person can only send so many invitation emails an hour
  python3 scripts/smoke_security.py
"""

import os
import sys
import threading
import urllib.request

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

anon = Browser()

# --- headers -------------------------------------------------------------------------
req = urllib.request.Request(os.environ.get("WEB_URL", "http://localhost:5173") + "/terms")
with urllib.request.urlopen(req) as r:
    h = {k.lower(): v for k, v in r.headers.items()}
csp = h.get("content-security-policy", "")
check("CSP: scripts only from the site (+ nonces) and Google Sign-In", "script-src 'self' https://accounts.google.com/gsi/client 'nonce-" in csp, csp[:120])
check("CSP: no framing, no plugins, forms post to the site only",
      all(d in csp for d in ("frame-ancestors 'none'", "object-src 'none'", "form-action 'self'", "base-uri 'self'")), csp)
check("clickjacking, sniffing, referrer and permissions headers are set",
      h.get("x-frame-options") == "DENY" and h.get("x-content-type-options") == "nosniff"
      and h.get("referrer-policy") == "strict-origin-when-cross-origin" and "camera=()" in h.get("permissions-policy", ""), h)

# --- redirects -----------------------------------------------------------------------------
for back, want in [("//evil.example/", "/"), ("/\\evil.example", "/"), ("/\t/evil.example", "/"), ("https://evil.example", "/"),
                   ("/workshops?q=lab#top", "/workshops?q=lab#top")]:
    st, loc, _ = anon.post("/theme", theme="system", back=back)
    path = "/" + loc.split("/", 3)[3] if loc.count("/") >= 3 else loc
    check(f"theme switch with back={back!r} stays on the site", st == 303 and path == want, (st, loc))

# --- request size --------------------------------------------------------------------------------
data = b"{" + b'"a":"' + b"x" * (2 * 1024 * 1024) + b'"}'
r = urllib.request.Request(API + "/v1/workshops", data=data, method="POST", headers={"Content-Type": "application/json"})
try:
    urllib.request.urlopen(r)
    status = 200
except urllib.error.HTTPError as e:
    status = e.code
except (urllib.error.URLError, ConnectionError) as e:
    # The API answers 413 and closes the connection while the client is still
    # sending; either way it never reads the body.
    status = "closed early" if "Broken pipe" in str(e) or "reset" in str(e).lower() else str(e)
check("the API refuses a 2 MB request body (413, or closes before reading it)", status in (413, "closed early"), status)

# --- races ------------------------------------------------------------------------------------------
owner, admin = Member("raceowner"), Member("raceadmin")
members = [Member(f"racemember{i}") for i in range(6)]
broken = []
for i, b in enumerate(members):
    st, w = owner.api("POST", "/v1/workshops", {"name": f"Race {i}", "description": "", "visibility": "private"})
    slug = w["slug"]
    for who, role in ((admin, "admin"), (b, "member")):
        st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": who.email, "role": role})
        who.api("POST", f"/v1/invitations/{inv['id']}/accept")
    results = {}
    go = threading.Barrier(2)

    def transfer():
        go.wait()
        results["transfer"] = owner.api("POST", f"/v1/workshops/{slug}/transfer", {"user_id": b.user_id})[0]

    def remove():
        go.wait()
        results["remove"] = admin.api("DELETE", f"/v1/workshops/{slug}/members/{b.user_id}")[0]

    ts = [threading.Thread(target=transfer), threading.Thread(target=remove)]
    [t.start() for t in ts]
    [t.join() for t in ts]
    # Look at the outcome as whoever is still in the workshop.
    roles = {}
    for who in (owner, admin, b):
        st, r = who.api("GET", f"/v1/workshops/{slug}/members")
        if st == 200:
            roles = {m["user_id"]: m["role"] for m in r["members"]}
            break
    owners = [u for u, role in roles.items() if role == "owner"]
    if len(owners) != 1:
        broken.append((slug, results, roles))
check("transfer racing a removal always leaves exactly one owner (6 races)", not broken, broken)

# --- invitation rate limit ------------------------------------------------------------------
spammer = Member("invitelimit")
st, w = spammer.api("POST", "/v1/workshops", {"name": "Invite limit", "description": "", "visibility": "private"})
codes = [spammer.api("POST", f"/v1/workshops/{w['slug']}/invitations", {"email": f"limit{i}-{w['slug']}@example.com", "role": "viewer"})[0]
         for i in range(20)]
st, r = spammer.api("POST", f"/v1/workshops/{w['slug']}/invitations", {"email": f"one-more-{w['slug']}@example.com", "role": "viewer"})
check("one person can send 20 invitations an hour", codes == [201] * 20, sorted(set(codes)))
check("...and the 21st is refused (429), so a09f is not a spam relay", st == 429 and r.get("error") == "too_many_invitations", (st, r))

print("all security checks passed")
