#!/usr/bin/env python3
"""
Search (/v1/search and /search): every kind of result, prefix words, model
codes, comments and replies, and above all who may see what: private
workshops stay private, a device's owner is never searchable, removed
comments are gone.
  python3 scripts/smoke_site_search.py
"""

import os
import secrets
import sys
import urllib.parse

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, png, put  # noqa: E402

u = secrets.token_hex(3)  # a word only this run uses
W = f"zq{u}"              # e.g. zq1a2b3c


def search(who, q, typ="all", page=1):
    path = "/v1/search?" + urllib.parse.urlencode({"q": q, "type": typ, "page": page})
    return who.api("GET", path) if who else call("GET", API + path)


ana, ben, eve = Member("search-ana"), Member("search-ben"), Member("search-eve")
ana.api("PATCH", "/v1/me", {"display_name": f"Ana {W}", "handle": ana.handle, "bio": f"Valve radios {W}bio"})

_, pub = ana.api("POST", "/v1/workshops", {"name": f"Bench {W}", "description": "Tube radios", "visibility": "public"})
_, priv = ana.api("POST", "/v1/workshops", {"name": f"Secret {W}", "description": "", "visibility": "private"})
_, inv = ana.api("POST", "/v1/workshops/%s/invitations" % priv["slug"], {"email": ben.email, "role": "member"})
ben.api("POST", "/v1/invitations/%d/accept" % inv["id"])

st, dev = ana.api("POST", "/v1/workshops/%s/assets" % pub["slug"], {
    "kind": "device", "name": f"Philips {W} radio", "brand": "Tektronix", "model": f"TR-{u[:3]}9", "serial": f"SN{u}",
    "notes": f"Hum from the {W}notes filter caps.", "owner": {"name": f"Ruth {W}owner", "address": f"12 {W}lane", "contact": "+44 7700 900123"}})
assert st in (200, 201), (st, dev)
ana.api("POST", "/v1/assets/%d/log" % dev["id"], {"body": f"<p>Replaced the <strong>{W}cap</strong> electrolytics.</p>"})
st, c1 = ben.api("POST", "/v1/assets/%d/comments" % dev["id"], {"body": f"Did the {W}comment hum go?"})
ana.api("POST", "/v1/assets/%d/comments" % dev["id"], {"body": f"Yes, {W}reply gone.", "parent_id": c1["id"]})
st, gone = ben.api("POST", "/v1/assets/%d/comments" % dev["id"], {"body": f"Oops {W}deleted"})
ben.api("DELETE", "/v1/comments/%d" % gone["id"])

st, sdev = ana.api("POST", "/v1/workshops/%s/assets" % priv["slug"], {"kind": "device", "name": f"Hidden {W}private set"})
ana.api("POST", "/v1/assets/%d/log" % sdev["id"], {"body": f"{W}privlog notes"})
ben.api("POST", "/v1/assets/%d/comments" % sdev["id"], {"body": f"{W}privcomment here"})

img = png(80, 70)
_, up = ana.api("POST", "/v1/posts/photos/upload", {"content_type": "image/png", "size": len(img)})
put(up["url"], img, up["headers"])
st, post = ana.api("POST", "/v1/posts", {"caption": f"Look at this {W}post", "photo_keys": [up["key"]]})
assert st == 201, (st, post)
eve.api("POST", "/v1/posts/%d/comments" % post["id"], {"body": f"Lovely {W}postcomment"})

# --- what is found -----------------------------------------------------------------
st, r = search(None, W)
check("a search answers with counts per kind", st == 200 and set(r["counts"]) == {"models", "items", "entries", "comments", "posts", "workshops", "people"}, (st, r))
st, r = search(None, f"{W}notes")
check("an item is found by its notes, with a marked snippet", [x["id"] for x in r["items"]] == [dev["id"]] and "⟦" in r["items"][0].get("snippet", ""), r["items"])
st, r = search(None, f"Philips {W[:5]}")
check("every word may be the start of one (prefixes)", dev["id"] in [x["id"] for x in r["items"]], r["counts"])
st, r = search(None, f"tr {u[:3]}9")
check("a model code like TR-123 is found", dev["id"] in [x["id"] for x in r["items"]], r["counts"])
# Codes and values with punctuation in them, typed as written or in pieces.
CODES = ("TR-123", "3.3V", "AC/DC", "1N-4007", "1/4W", "+12", "1.5e-3")
st, d2 = ana.api("POST", "/v1/workshops/%s/assets" % pub["slug"], {"kind": "device", "name": f"Codes {W}codes " + " ".join(CODES), "model": "ZX-81"})
ana.api("POST", "/v1/assets/%d/log" % d2["id"], {"body": f"<p>{W}codelog</p><p>{' '.join(CODES)} R&amp;D were all replaced yesterday evening</p>"})
ana.api("POST", "/v1/assets/%d/comments" % d2["id"], {"body": f"{W}codecomment {' '.join(CODES)} were all replaced yesterday evening"})
for code in CODES + ("tr 123", "ac dc", "3 3v", "zx 81"):
    _, r = search(None, f"{W}codes {code}")
    check(f"an item is found by {code!r}", [x["id"] for x in r["items"]] == [d2["id"]], r["counts"])
for code in CODES + ("R&D",):
    _, r = search(None, f"{W}codelog {code}")
    check(f"...a logbook entry by {code!r}", len(r["entries"]) == 1, r["counts"])
_, r = search(None, f"{W}codecomment 3.3V TR-123")
check("...a comment too", len(r["comments"]) == 1, r["counts"])
_, r = search(None, f"{W}codelog amp")
check("HTML around the text is not searched (&amp; is no amp)", r["counts"]["entries"] == 0, r["counts"])

# A hyphen left out, or put in; and what is marked in the snippets.
marked = lambda s: s.replace("⟦", "").replace("⟧", "")
st, d3 = ana.api("POST", "/v1/workshops/%s/assets" % pub["slug"], {"kind": "device", "name": f"Joined {W}joined 2SC1815 IN-14", "notes": f"{W}joinnote Regulator at 3.3V, valve IN-14, diode 1N-4007."})
for code in ("1N4007", "TR123", "ZX81"):
    _, r = search(None, f"{W}codes {code}")
    check(f"{code!r} finds it written with a hyphen", [x["id"] for x in r["items"]] == [d2["id"]], r["counts"])
for code in ("2SC-1815", "IN14"):
    _, r = search(None, f"{W}joined {code}")
    check(f"{code!r} finds it too", [x["id"] for x in r["items"]] == [d3["id"]], r["counts"])
_, r = search(None, f"{W}codes 33V")
check("...but 33V is not 3.3V", r["items"] == [], r["items"])
for code, mark in (("TR-123", "⟦TR⟧-⟦123⟧"), ("TR123", "⟦TR⟧-⟦123⟧"), ("3.3V", "⟦3⟧.⟦3V⟧"), ("AC/DC", "⟦AC⟧/⟦DC⟧")):
    _, r = search(None, f"{W}codelog {code}")
    s = r["entries"][0]["snippet"]
    check(f"an entry's snippet marks all of {code!r}, and stays as written", mark in s and "TR-123 3.3V AC/DC 1N-4007" in marked(s) and "\u200b" not in s, s)
_, r = search(None, f"{W}codecomment 1N4007")
check("...a comment's", "⟦1N⟧-⟦4007⟧" in r["comments"][0]["snippet"], r["comments"])
_, r = search(None, f"{W}joinnote 1N4007")
check("...an item's notes'", "⟦1N⟧-⟦4007⟧" in r["items"][0]["snippet"], r["items"])

# Written with a space, and a slash between letters; words and values stay apart.
st, d4 = ana.api("POST", "/v1/workshops/%s/assets" % pub["slug"], {"kind": "device", "name": f"Spaced {W}spaced", "brand": "HP", "model": "3478A", "notes": f"{W}spacenote Came with an AU 717 and a TA3650, ready in 14 days."})
for code in ("AU717", "AU-717", "AU 717", "HP3478A", "HP 3478A", "TA 3650", "TA-3650"):
    _, r = search(None, f"{W}spaced {code}")
    check(f"{code!r} finds it, however it is written", [x["id"] for x in r["items"]] == [d4["id"]], r["counts"])
_, r = search(None, f"{W}spaced IN14")
check("...but IN14, a tube, is not 'in 14 days'", r["items"] == [], r["items"])
_, r = search(None, f"{W}spacenote AU717")
check("...and the snippet marks it", "⟦AU⟧ ⟦717⟧" in r["items"][0]["snippet"], r["items"])
_, r = search(None, f"{W}codelog ACDC")
check("'ACDC' finds AC/DC, and marks it", len(r["entries"]) == 1 and "⟦AC⟧/⟦DC⟧" in r["entries"][0]["snippet"], r["entries"])
_, r = search(None, f"{W}codes 14W")
check("...but 14W is not 1/4W", r["items"] == [], r["items"])
# The parts of a number follow each other.
st, d5 = ana.api("POST", "/v1/workshops/%s/assets" % pub["slug"], {"kind": "device", "name": f"Counter {W}counter", "notes": f"{W}counternote Counter 3 - 12.4GHz with a 35 MHz option, 1/4W parts, 5-12V input."})
for code, found in (("12.4", True), ("12.4GHz", True), ("12,4GHz", True), ("1/4W", True), ("5-12V", True), ("3.4", False), ("3.5", False), ("1.12V", False), ("2.4GHz", False)):
    _, r = search(None, f"{W}counter {code}")
    check(f"{code} {'finds' if found else 'does not find'} 'Counter 3 - 12.4GHz with a 35 MHz option, 1/4W parts, 5-12V input'", [x["id"] for x in r["items"]] == ([d5["id"]] if found else []), r["counts"])
_, r = search(None, f"{W}counternote 12.4GHz")
check("...and the snippet marks it whole", "⟦12⟧.⟦4GHz⟧" in r["items"][0]["snippet"], r["items"])
st, hw = ana.api("POST", "/v1/workshops", {"name": "Plain name", "slug": f"{W}-hd", "description": "", "visibility": "public"})
for q in (hw["slug"], f"{W}hd"):
    _, r = search(None, q)
    check(f"a workshop is found by its handle ({'as written' if '-' in q else 'without the hyphen'})", st == 201 and [x["slug"] for x in r["workshops"]] == [f"{W}-hd"], (st, hw.get("slug"), r["workshops"]))
ana.api("DELETE", f"/v1/workshops/{hw['slug']}", {"confirm_name": "Plain name"})
st, r = search(None, f"SN{u}")
check("...and a serial number", [x["id"] for x in r["items"]] == [dev["id"]], r["counts"])
st, r = search(None, f"{W}cap")
check("a logbook entry is found by its text (not its HTML)", len(r["entries"]) == 1 and r["entries"][0]["asset"]["id"] == dev["id"]
      and "<" not in r["entries"][0]["snippet"], r["entries"])
st, r = search(None, f"{W}comment")
check("a comment is found, with its author", len(r["comments"]) == 1 and r["comments"][0]["author"]["handle"] == ben.handle
      and not r["comments"][0]["is_reply"] and r["comments"][0]["asset"]["id"] == dev["id"], r["comments"])
st, r = search(None, f"{W}reply")
check("...and a reply", len(r["comments"]) == 1 and r["comments"][0]["is_reply"], r["comments"])
st, r = search(None, f"{W}postcomment")
check("...and a comment on a post", len(r["comments"]) == 1 and r["comments"][0]["post_id"] == post["id"], r["comments"])
st, r = search(None, f"{W}post")
check("a post is found by its caption", [x["id"] for x in r["posts"]] == [post["id"]] and r["posts"][0]["cover_thumb_url"], r["posts"])
st, r = search(None, f"Bench {W}")
check("a workshop is found", [x["slug"] for x in r["workshops"]] == [pub["slug"]], r["workshops"])
st, r = search(None, f"Ana {W}")
check("a person is found by name", [x["handle"] for x in r["people"]] == [ana.handle], r["people"])
st, r = search(None, f"{W}bio")
check("...and by bio", [x["handle"] for x in r["people"]] == [ana.handle], r["people"])

# --- who may see what --------------------------------------------------------------
st, r = search(None, f"{W}deleted")
check("a deleted comment is not found", r["counts"]["comments"] == 0, r["counts"])
for word in (f"{W}owner", f"{W}lane", "900123"):
    st, r = search(ana, word)
    check(f"a device's owner is never searchable ({word[-6:]})", r["counts"]["items"] == 0, r["counts"])
for who, label in ((None, "signed out"), (eve, "an outsider")):
    st, r = search(who, f"{W}private")
    check(f"a private workshop's item is hidden from {label}", r["counts"]["items"] == 0, r["counts"])
    st, r = search(who, f"{W}privlog")
    check(f"...its logbook too", r["counts"]["entries"] == 0, r["counts"])
    st, r = search(who, f"{W}privcomment")
    check(f"...its comments too", r["counts"]["comments"] == 0, r["counts"])
    st, r = search(who, f"Secret {W}")
    check(f"...and the workshop itself", r["counts"]["workshops"] == 0, r["counts"])
st, r = search(ben, f"{W}private")
check("a member of the private workshop finds its item", r["counts"]["items"] == 1, r["counts"])
st, r = search(ben, f"{W}privcomment")
check("...and its comments", r["counts"]["comments"] == 1, r["counts"])

# --- input and paging -----------------------------------------------------------------
st, r = search(None, "")
check("an empty search finds nothing (no error)", st == 200 and sum(r["counts"].values()) == 0, r)
st, r = search(None, "a & | ! ( ) :* '")
check("tsquery syntax cannot be typed in", st == 200, (st, r))
st, r = search(None, W, typ="nope")
check("an unknown kind is refused", st == 400, st)
st, r = search(None, W, typ="items")
check("a kind gives only that kind", st == 200 and r["items"] and not r["comments"] and not r["workshops"], r["counts"])

# --- the web page ---------------------------------------------------------------------
b = Browser()
st, _, html = b.get("/search")
check("/search opens without a query", st == 200 and 'role="search"' in html, st)
st, _, html = b.get("/search?" + urllib.parse.urlencode({"q": f"{W}comment"}))
check("/search shows the results, the match marked", st == 200 and f"<mark" in html and f"{W}comment" in html, st)
check("...is kept out of search engines", 'name="robots" content="noindex' in html, st)
st, _, html = b.get("/search?" + urllib.parse.urlencode({"q": f"{W}nothinghere"}))
check("/search says when nothing is found", st == 200 and "Nothing found" in html, st)

print("\nall search checks passed")
