#!/usr/bin/env python3
"""
Workshop logo upload against the Go API and the object store, the way the
browser does it: presign -> PUT straight to storage -> confirm.
  python3 scripts/smoke_logo.py
"""

import io
import os
import struct
import sys
import urllib.error
import urllib.request
import zlib

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Member, check  # noqa: E402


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
    """True when the file no longer exists at the origin. A CDN in front of
    the store (Cloudflare for R2) may keep serving a cached copy of a deleted
    file, so ask past the cache with a unique query string."""
    return fetch(url + "?origin-check=" + os.urandom(6).hex())[0] == 404


def upload(m, slug, data, content_type="image/png"):
    st, up = m.api("POST", "/v1/workshops/%s/logo/upload" % slug, {"content_type": content_type, "size": len(data)})
    assert st == 200, (st, up)
    assert put(up["url"], data, up["headers"]) in (200, 204), "upload failed"
    return up["key"]


owner, member = Member("logo-owner"), Member("logo-member")
_, w = owner.api("POST", "/v1/workshops", {"name": "Logo Lab"})
slug = w["slug"]
check("a new workshop has no logo (initials badge)", w["logo_url"] is None, w)

_, inv = owner.api("POST", "/v1/workshops/%s/invitations" % slug, {"email": member.email, "role": "member"})
member.api("POST", "/v1/invitations/%d/accept" % inv["id"])
st, _ = member.api("POST", "/v1/workshops/%s/logo/upload" % slug, {"content_type": "image/png", "size": 100})
check("a member (not admin) cannot change the logo", st == 403, st)

st, r = owner.api("POST", "/v1/workshops/%s/logo/upload" % slug, {"content_type": "image/svg+xml", "size": 100})
check("SVG is refused", st == 400 and r["error"] == "invalid_type", r)
st, r = owner.api("POST", "/v1/workshops/%s/logo/upload" % slug, {"content_type": "image/png", "size": 6 << 20})
check("files over 5 MB are refused", st == 400 and r["error"] == "too_large", r)

image = png(600, 300)
key = upload(owner, slug, image)
st, r = owner.api("PUT", "/v1/workshops/%s/logo" % slug, {"key": key})
check("the uploaded image becomes the logo", st == 200 and r["logo_url"], (st, r))
first_url = r["logo_url"]
st, ctype, body = fetch(first_url)
w_, h_ = struct.unpack(">II", body[16:24]) if body[:8] == b"\x89PNG\r\n\x1a\n" else (0, 0)
check("the logo is public and a 256x256 PNG", st == 200 and ctype == "image/png" and (w_, h_) == (256, 256), (st, ctype, w_, h_))
import time; time.sleep(1)
tmp_url = first_url.split("/workshops/")[0] + "/" + key  # the temporary object
check("the temporary upload is cleaned up", gone(tmp_url), tmp_url)

st, r = owner.api("PUT", "/v1/workshops/%s/logo" % slug, {"key": key})
check("an upload can be used only once", st == 400 and r["error"] == "upload_missing", r)

_, other = owner.api("POST", "/v1/workshops", {"name": "Other Lab"})
other_key = upload(owner, other["slug"], png(100, 100))
st, r = owner.api("PUT", "/v1/workshops/%s/logo" % slug, {"key": other_key})
check("an upload made for another workshop is refused", st == 400 and r["error"] == "invalid_key", r)
st, r = owner.api("PUT", "/v1/workshops/%s/logo" % slug, {"key": "workshops/1/../../secrets"})
check("arbitrary keys are refused", st == 400, r)

fake = b"<svg xmlns='http://www.w3.org/2000/svg'><script>alert(1)</script></svg>".ljust(200, b" ")
key = upload(owner, slug, fake, "image/png")  # lies about its type
st, r = owner.api("PUT", "/v1/workshops/%s/logo" % slug, {"key": key})
check("a file that only claims to be an image is refused", st == 400 and r["error"] == "invalid_image", r)

st, r = owner.api("POST", "/v1/workshops/%s/logo/upload" % slug, {"content_type": "image/png", "size": 1000})
status = put(r["url"], b"x" * 5000, r["headers"])
check("the presigned URL only accepts the declared size", status >= 400, status)

key = upload(owner, slug, png(300, 300, (20, 120, 220)))
st, r = owner.api("PUT", "/v1/workshops/%s/logo" % slug, {"key": key})
check("replacing the logo gives a new URL", st == 200 and r["logo_url"] != first_url, r)
time.sleep(1)
check("the previous logo file is removed", gone(first_url), first_url)
second_url = r["logo_url"]

st, r = owner.api("GET", "/v1/workshops")
check("the workshop list carries the logo", any(x["logo_url"] == second_url for x in r["workshops"]), r)

st, _ = owner.api("DELETE", "/v1/workshops/%s/logo" % slug)
_, r = owner.api("GET", "/v1/workshops/%s" % slug)
time.sleep(1)
check("removing the logo goes back to initials and deletes the file", st == 204 and r["logo_url"] is None and gone(second_url), r)

print("\nall logo checks passed")
