"""
Shared helpers for the smoke tests: HTTP calls, reading codes from Mailpit,
and creating a fully signed-up member. Stdlib only.
"""

import http.cookiejar
import json
import zlib
import struct
import os
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

AUTH = os.environ.get("AUTH_URL", "http://127.0.0.1:8180")
API = os.environ.get("API_URL", "http://127.0.0.1:8080")
WEB = os.environ.get("WEB_URL", "http://localhost:5173")
MAILPIT = os.environ.get("MAILPIT_URL", "http://127.0.0.1:8025")
SECRET = os.environ.get("INTERNAL_SECRET", "dev-internal-secret")
ALLAUTH = AUTH + "/_allauth/app/v1"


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


def mails_to(email):
    _, r = call("GET", MAILPIT + "/api/v1/search?query=" + urllib.parse.quote("to:" + email))
    return r.get("messages", [])


def count_mails(email, subject_contains=""):
    return len([m for m in mails_to(email) if subject_contains in m["Subject"]])


def wait_for_mail(email, after_count, subject_contains=""):
    """Newest message to `email` (matching the subject filter) once more than
    `after_count` such messages exist. Count with the same filter."""
    for _ in range(40):
        msgs = [m for m in mails_to(email) if subject_contains in m["Subject"]]
        if len(msgs) > after_count:
            _, msg = call("GET", MAILPIT + "/api/v1/message/" + msgs[0]["ID"])
            return msg
        time.sleep(0.25)
    raise SystemExit("no email to %s (subject ~ %r)" % (email, subject_contains))


def code_in(msg):
    found = re.search(r"^\s*([A-Z0-9]{3,6}(?:-[A-Z0-9]{3,6})*)\s*$", msg.get("Text", ""), re.M)
    if not found:
        raise SystemExit("no code in email: " + msg.get("Subject", ""))
    return found.group(1)


def check(label, cond, detail=""):
    print(("PASS " if cond else "FAIL ") + label + (("  " + str(detail)) if not cond else ""))
    if not cond:
        sys.exit(1)


def unique_email(prefix):
    return "%s-%s@example.com" % (prefix, uuid.uuid4().hex[:8])


def patiently(*request):
    """A call to allauth, tried again while it says "too many": it counts per
    address behind a lock, which tests running side by side all wait for."""
    for _ in range(24):
        st, r = call(*request)
        if st != 429:
            break
        time.sleep(5)
    return st, r


class Member:
    """A signed-up member with a password, holding a fresh access token."""

    def __init__(self, prefix, password="workbench123", email=None):
        self.email = email or unique_email(prefix)
        self.password = password
        n = len(mails_to(self.email))
        st, r = patiently("POST", ALLAUTH + "/auth/signup", {"email": self.email}, internal())
        assert st == 401, (st, r)
        flow = r["meta"]["session_token"]
        code = code_in(wait_for_mail(self.email, n))
        st, r = call("POST", ALLAUTH + "/auth/email/verify", {"key": code}, internal({"X-Session-Token": flow}))
        assert st == 200, (st, r)
        access = r["meta"]["access_token"]
        st, r = call("POST", ALLAUTH + "/account/password/change", {"new_password": password},
                     internal({"Authorization": "Bearer " + access}))
        assert st == 200, (st, r)
        self.login()
        st, me = self.api("GET", "/v1/me")
        assert st == 200, (st, me)
        self.user_id = me["user_id"]
        self.handle = me["handle"]  # random until they choose one
        self.name = "@" + self.handle  # how others see them (no display name yet)

    def login(self):
        st, r = patiently("POST", ALLAUTH + "/auth/login", {"email": self.email, "password": self.password}, internal())
        assert st == 200, (st, r)
        self.access = r["meta"]["access_token"]

    def api(self, method, path, body=None):
        return call(method, API + path, body, {"Authorization": "Bearer " + self.access})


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
        data = urllib.parse.urlencode(form, doseq=True).encode()  # a list value = a repeated field
        req = urllib.request.Request(WEB + path, data=data, method="POST")
        req.add_header("Origin", WEB)
        req.add_header("Accept", "text/html")  # a real form post, not use:enhance
        req.add_header("Content-Type", "application/x-www-form-urlencoded")
        return self._open(req)

    def login(self, m):
        st, loc, _ = self.post("/login?/login", email=m.email, password=m.password)
        assert st == 303 and loc.endswith("/"), (st, loc)

# ---- images and uploads (logo, asset photos) -----------------------------------------

def png(w, h, rgb=(200, 30, 40)):
    """A minimal valid RGB PNG, without any imaging library."""
    raw = b"".join(b"\x00" + bytes(rgb) * w for _ in range(h))

    def chunk(t, d):
        return struct.pack(">I", len(d)) + t + d + struct.pack(">I", zlib.crc32(t + d))
    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))


def put(url, data, headers):
    req = urllib.request.Request(url, data=data, method="PUT", headers=headers)
    try:
        with urllib.request.urlopen(req) as r:
            return r.status
    except urllib.error.HTTPError as e:
        return e.code


# Cloudflare's Browser Integrity Check answers "error 1010" to the default
# Python-urllib agent in front of R2 custom domains, so look like a browser.
BROWSER_UA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36"


def fetch(url):
    try:
        with urllib.request.urlopen(urllib.request.Request(url, headers={"User-Agent": BROWSER_UA})) as r:
            return r.status, r.headers.get("Content-Type"), r.read()
    except urllib.error.HTTPError as e:
        return e.code, None, b""


def gone(url):
    """True when the file no longer exists at the origin (asks past a CDN cache).
    Files are deleted by a background job: give it up to ten seconds."""
    for _ in range(20):
        if fetch(url + "?origin-check=" + os.urandom(6).hex())[0] == 404:
            return True
        time.sleep(0.5)
    return False


def sitemap_locs(browser):
    """Every address in the sitemap: /sitemap.xml is an index of sitemap files.
    Returns (index status, is an index, files status codes, addresses)."""
    import xml.etree.ElementTree as ET
    ns = "{http://www.sitemaps.org/schemas/sitemap/0.9}"
    st, _, x = browser.get("/sitemap.xml")
    root = ET.fromstring(x)
    files = [e.text for e in root.iter(ns + "loc")]
    statuses, locs = [], []
    for f in files:
        path = "/" + f.split("://", 1)[1].split("/", 1)[1]
        fst, _, fx = browser.get(path)
        statuses.append(fst)
        locs += [e.text for e in ET.fromstring(fx).iter(ns + "loc")]
    return st, root.tag == ns + "sitemapindex", statuses, locs
