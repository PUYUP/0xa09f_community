#!/usr/bin/env python3
"""
End-to-end check of the auth flow, doing what the SvelteKit server does:

  signup (email) -> OTP from Mailpit -> verify -> JWT -> Go /v1/me
  -> refresh (rotation) -> logout (refresh must die) -> login by code

Needs: dev infra up, auth on :8180, api on :8080. Stdlib only.
  python3 scripts/smoke_auth.py
"""

import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
import uuid

AUTH = os.environ.get("AUTH_URL", "http://127.0.0.1:8180")
API = os.environ.get("API_URL", "http://127.0.0.1:8080")
MAILPIT = os.environ.get("MAILPIT_URL", "http://127.0.0.1:8025")
SECRET = os.environ.get("INTERNAL_SECRET", "dev-internal-secret")
BASE = AUTH + "/_allauth/app/v1"


def call(method, url, body=None, headers=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    for k, v in (headers or {}).items():
        req.add_header(k, v)
    try:
        with urllib.request.urlopen(req) as r:
            raw = r.read()
            return r.status, json.loads(raw) if raw else {}
    except urllib.error.HTTPError as e:
        raw = e.read()
        try:
            return e.code, json.loads(raw)
        except ValueError:
            return e.code, {"raw": raw[:200].decode(errors="replace")}


def internal(extra=None):
    h = {"X-A09f-Internal": SECRET}
    h.update(extra or {})
    return h


def latest_code(email, after):
    """Poll Mailpit for the newest message to `email` and pull the code out."""
    for _ in range(20):
        _, listing = call("GET", MAILPIT + "/api/v1/search?query=" + urllib.request.quote("to:" + email))
        for m in listing.get("messages", []):
            if m["Created"] > after:
                _, msg = call("GET", MAILPIT + "/api/v1/message/" + m["ID"])
                # allauth codes look like "BWHT-BLPC" (signup) or "ABC123" (login)
                found = re.search(r"^\s*([A-Z0-9]{3,6}(?:-[A-Z0-9]{3,6})*)\s*$", msg.get("Text", ""), re.M)
                if found:
                    return found.group(1)
        time.sleep(0.5)
    raise SystemExit("no code email arrived for " + email)


def now_iso():
    return time.strftime("%Y-%m-%dT%H:%M:%S", time.gmtime())


def check(label, cond, detail=""):
    print(("PASS " if cond else "FAIL ") + label + (("  " + str(detail)) if not cond else ""))
    if not cond:
        sys.exit(1)


email = "smoke-%s@example.com" % uuid.uuid4().hex[:8]
print("using", email)

st, _ = call("POST", BASE + "/auth/signup", {"email": email})
check("allauth refuses calls without the internal secret", st == 403, st)

t0 = now_iso()
st, r = call("POST", BASE + "/auth/signup", {"email": email}, internal())
flows = [f["id"] for f in r.get("data", {}).get("flows", []) if f.get("is_pending")]
check("signup -> email verification pending", st == 401 and "verify_email" in flows, (st, r))
session = r["meta"]["session_token"]

code = latest_code(email, t0)
st, r = call("POST", BASE + "/auth/email/verify", {"key": code}, internal({"X-Session-Token": session}))
check("OTP verifies and logs in", st == 200 and r["meta"].get("is_authenticated"), (st, r))
access, refresh = r["meta"]["access_token"], r["meta"]["refresh_token"]

st, me = call("GET", API + "/v1/me", headers={"Authorization": "Bearer " + access})
check("Go API accepts the JWT and creates the profile", st == 200 and me.get("email") == email, (st, me))
user_id = me["user_id"]

# --- right after verification the member sets a password -------------------
bearer = internal({"Authorization": "Bearer " + access})
st, r = call("GET", BASE + "/auth/session", headers=bearer)
check("new member has no password yet", st == 200 and r["data"]["user"]["has_usable_password"] is False, (st, r))
st, r = call("POST", BASE + "/account/password/change", {"new_password": "radio12"}, bearer)
check("password under 8 characters is refused", st == 400, (st, r))
st, r = call("POST", BASE + "/account/password/change", {"new_password": "onlyletters"}, bearer)
check("password without a number is refused", st == 400, (st, r))
st, r = call("POST", BASE + "/account/password/change", {"new_password": "12345678"}, bearer)
check("password without a letter is refused", st == 400, (st, r))
PASSWORD = "restore1958"  # letters + numbers, no symbols: must be accepted
st, r = call("POST", BASE + "/account/password/change", {"new_password": PASSWORD}, bearer)
check("letters + numbers, no symbols, is accepted", st == 200, (st, r))
# Django cycles the session key on a password change, so every token tied to
# the old session dies (good: other devices are signed out). The web app then
# logs straight back in with the new password to get fresh tokens.
st, _ = call("POST", BASE + "/tokens/refresh", {"refresh_token": refresh}, internal())
check("old tokens die when the password is set", st != 200, st)
st, r = call("POST", BASE + "/auth/login", {"email": email, "password": PASSWORD}, internal())
check("logging in with the new password gives fresh tokens", st == 200 and r["meta"].get("access_token"), (st, r))
access, refresh = r["meta"]["access_token"], r["meta"]["refresh_token"]
st, r = call("GET", BASE + "/auth/session", headers=internal({"Authorization": "Bearer " + access}))
check("member now has a password", st == 200 and r["data"]["user"]["has_usable_password"] is True, (st, r))

st, me = call("GET", API + "/v1/me")
check("Go API rejects anonymous /v1/me", st == 401, st)
st, me = call("GET", API + "/v1/me", headers={"Authorization": "Bearer " + refresh})
check("Go API rejects a refresh token used as access token", st == 401, st)

st, r = call("POST", BASE + "/tokens/refresh", {"refresh_token": refresh}, internal())
check("refresh issues a new pair", st == 200 and r["data"].get("access_token"), (st, r))
new_access = r["data"]["access_token"]
# Without rotation allauth omits refresh_token: the one we sent stays valid.
new_refresh = r["data"].get("refresh_token", refresh)
# Rotation is off on purpose (see HEADLESS_JWT_ROTATE_REFRESH_TOKEN), so
# overlapping SSR requests can all refresh with the same token.
st, _ = call("POST", BASE + "/tokens/refresh", {"refresh_token": refresh}, internal())
check("concurrent refresh with the same token still works", st == 200, st)

# Login rotates the Django session key, so the pre-login session token is
# stale. The access token carries the session (encrypted `sid`), so logout
# needs nothing but the current access token: the frontend stores only
# access + refresh.
st, _ = call("DELETE", BASE + "/auth/session", headers=internal({"Authorization": "Bearer " + new_access}))
check("logout with the access token", st == 401, st)  # 401 = "now unauthenticated"
st, _ = call("POST", BASE + "/tokens/refresh", {"refresh_token": new_refresh}, internal())
check("refresh is dead after logout", st != 200, st)

t1 = now_iso()
st, r = call("POST", BASE + "/auth/code/request", {"email": email}, internal())
check("login-by-code requested", st == 401, (st, r))
session = r["meta"]["session_token"]
code = latest_code(email, t1)
st, r = call("POST", BASE + "/auth/code/confirm", {"code": code}, internal({"X-Session-Token": session}))
check("login-by-code confirms", st == 200 and r["meta"].get("access_token"), (st, r))
st, me = call("GET", API + "/v1/me", headers={"Authorization": "Bearer " + r["meta"]["access_token"]})
check("same user id after logging in again", st == 200 and me["user_id"] == user_id, (st, me))

# --- email + password login --------------------------------------------------
st, r = call("POST", BASE + "/auth/login", {"email": email, "password": "wrong1234"}, internal())
check("wrong password is refused", st == 400, (st, r))
st, r = call("POST", BASE + "/auth/login", {"email": email.upper(), "password": PASSWORD}, internal())
check("email + password logs in (email case-insensitive)", st == 200 and r["meta"].get("access_token"), (st, r))

# --- forgot password: code by email -> new password -> logged in -------------
t2 = now_iso()
st, r = call("POST", BASE + "/auth/password/request", {"email": email}, internal())
pending = [f["id"] for f in r.get("data", {}).get("flows", []) if f.get("is_pending")]
check("password reset code requested", st == 401 and "password_reset_by_code" in pending, (st, r))
session = r["meta"]["session_token"]
code = latest_code(email, t2)
flow_headers = internal({"X-Session-Token": session})
st, r = call("GET", BASE + "/auth/password/reset", headers=internal({"X-Session-Token": session, "X-Password-Reset-Key": code}))
check("reset code is confirmed", st == 200, (st, r))
NEW_PASSWORD = "amplifier2024"
st, r = call("POST", BASE + "/auth/password/reset", {"key": code, "password": NEW_PASSWORD}, flow_headers)
check("new password is set and the member is logged in", st == 200 and r["meta"].get("access_token"), (st, r))
st, r = call("POST", BASE + "/auth/login", {"email": email, "password": PASSWORD}, internal())
check("old password no longer works", st == 400, (st, r))
st, r = call("POST", BASE + "/auth/login", {"email": email, "password": NEW_PASSWORD}, internal())
check("new password works", st == 200, (st, r))

print("\nall auth checks passed")
