#!/usr/bin/env python3
"""
SEO on every page: one title, description, canonical, robots, Open Graph,
Twitter card and a valid JSON-LD graph; noindex where a page should stay out
of search results; robots.txt and sitemap.xml; JSON-LD safe from injection.
  python3 scripts/smoke_seo.py
"""

import html as htmllib
import json
import os
import re
import secrets
import sys
import xml.etree.ElementTree as ET

sys.path.insert(0, os.path.dirname(__file__))
from testkit import WEB, sitemap_locs, Browser, Member, check, png, put  # noqa: E402

tag = secrets.token_hex(3)
owner, other = Member("seoowner"), Member("seoother")
owner.api("PATCH", "/v1/me", {"display_name": "Seo Owner", "handle": f"seo_{tag}", "bio": "Restores valve radios."})
INJECT = '</script><script>alert(1)</script>'


def make(name, visibility, description=""):
    st, w = owner.api("POST", "/v1/workshops", {"name": name, "description": description, "visibility": visibility})
    assert st == 201, (st, w)
    return w["slug"]


public = make(f"Seo Bench {tag}", "public", "Restoring a Grundig radio from 1957, one capacitor at a time.")
private = make(f"Seo Private {tag}", "private")
members = make(f"Seo Club {tag}", "members")
evil = make(f"Evil {INJECT} {tag}"[:80], "public", f"Bio with {INJECT}")


def head(page_html):
    return page_html.split("</head>", 1)[0]


def meta(h, attr, key):
    return [htmllib.unescape(m) for m in re.findall(rf'<meta {attr}="{re.escape(key)}" content="([^"]*)"', h)]


def seo(page_html, label):
    """Check the shared tags; return (robots, canonical, graph)."""
    h = head(page_html)
    titles = re.findall(r"<title>(.*?)</title>", h, re.S)
    canon = re.findall(r'<link rel="canonical" href="([^"]+)"', h)
    robots = meta(h, "name", "robots")
    scripts = re.findall(r'<script type="application/ld\+json">(.*?)</script>', h, re.S)
    ok = (
        len(titles) == 1 and titles[0].strip()
        and len(meta(h, "name", "description")) == 1
        and len(canon) == 1 and canon[0].startswith("http")
        and len(robots) == 1
        and len(meta(h, "property", "og:title")) == 1 and meta(h, "property", "og:image")[0].startswith("http")
        and len(meta(h, "name", "twitter:card")) == 1
        and len(scripts) == 1
    )
    graph = []
    try:
        data = json.loads(scripts[0]) if scripts else {}
        graph = data.get("@graph", [])
        ok = ok and data.get("@context") == "https://schema.org" and any(n.get("@type") == "Organization" and n.get("name") == "a09f" for n in graph)
    except ValueError:
        ok = False
    check(f"{label}: title, description, canonical, robots, Open Graph, Twitter, JSON-LD", ok,
          {"titles": len(titles), "canonical": canon, "robots": robots, "ld": len(scripts)})
    return (robots[0] if robots else ""), (canon[0] if canon else ""), graph


def types(graph):
    return {n.get("@type") for n in graph}


anon, ob, xb = Browser(), Browser(), Browser()
ob.login(owner)
xb.login(other)

# --- public pages: indexed, with page-specific schema ---------------------------------
st, _, h = anon.get("/")
robots, canon, g = seo(h, "home")
site = next((n for n in g if n.get("@type") == "WebSite"), {})
check("home: indexed, WebSite with a search box for Discover", robots.startswith("index") and "discover?q={search_term_string}" in json.dumps(site), robots)

st, _, h = anon.get("/workshops/discover")
robots, canon, g = seo(h, "discover")
check("discover: indexed, CollectionPage listing workshops, breadcrumbs", robots.startswith("index") and {"CollectionPage", "BreadcrumbList"} <= types(g), types(g))
st, _, h = anon.get("/workshops/discover?page=2")
robots, canon, g = seo(h, "discover page 2")
check("discover page 2: its own canonical", canon.endswith("/workshops/discover?page=2"), canon)
st, _, h = anon.get("/workshops/discover?q=radio")
robots, canon, g = seo(h, "discover search")
check("a search result page is noindex, canonical to Discover", robots.startswith("noindex") and canon.endswith("/workshops/discover"), (robots, canon))

st, _, h = anon.get(f"/w/{public}")
robots, canon, g = seo(h, "public workshop")
ws = next((n for n in g if n.get("@type") == "Organization" and n.get("name", "").startswith("Seo Bench")), {})
check("public workshop: indexed, described, Organization with founder, breadcrumbs",
      robots.startswith("index") and "Grundig" in meta(head(h), "name", "description")[0]
      and ws.get("founder", {}).get("url", "").endswith(f"/u/seo_{tag}") and "BreadcrumbList" in types(g), ws)
check("public workshop: canonical ignores the query string", canon.endswith(f"/w/{public}"), canon)
st, _, h = anon.get(f"/w/{public}?utm_source=x")
check("...even when the link has tracking parameters", seo(h, "public workshop + utm")[1].endswith(f"/w/{public}"), st)

st, _, h = anon.get(f"/u/seo_{tag}")
robots, canon, g = seo(h, "profile")
person = next((n.get("mainEntity", {}) for n in g if n.get("@type") == "ProfilePage"), {})
check("profile with a name: indexed, ProfilePage → Person", robots.startswith("index") and person.get("name") == "Seo Owner" and person.get("alternateName") == f"@seo_{tag}", person)
check("profile: no email anywhere in the page head", owner.email not in head(h), st)
st, _, h = anon.get(f"/u/{other.handle}")
robots, canon, g = seo(h, "thin profile")
check("a profile with only a random @handle is noindex", robots.startswith("noindex"), robots)

st, _, h = anon.get("/terms")
robots, _, _ = seo(h, "terms")
check("terms: indexed", robots.startswith("index"), robots)

# --- pages that stay out of search results ------------------------------------------
for path in ["/login", "/signup", "/reset-password", "/login/code"]:
    st, _, h = anon.get(path)
    robots, _, _ = seo(h, path)
    check(f"{path}: noindex", robots.startswith("noindex"), robots)
for path in ["/workshops", "/workshops/new", "/notifications", "/settings/profile", "/settings/notifications",
             f"/w/{public}/members", f"/w/{public}/invitations", f"/w/{public}/settings"]:
    st, _, h = ob.get(path)
    robots, _, _ = seo(h, path)
    check(f"{path} (signed in): noindex", st == 200 and robots.startswith("noindex"), (st, robots))
st, _, h = ob.get(f"/w/{private}")
check("private workshop (as its owner): noindex", seo(h, "private workshop")[0].startswith("noindex"), st)
st, _, h = xb.get(f"/w/{members}")
check("'a09f members' workshop: noindex", seo(h, "members workshop")[0].startswith("noindex"), st)
st, _, h = anon.get(f"/w/no-such-{tag}")
robots, _, _ = seo(h, "404 page")
check("a missing page answers 404 and is noindex", st == 404 and robots.startswith("noindex"), (st, robots))

# --- JSON-LD cannot be used to inject HTML ---------------------------------------------
st, _, h = anon.get(f"/w/{evil}")
scripts = re.findall(r'<script type="application/ld\+json">(.*?)</script>', head(h), re.S)
check("a workshop named with </script> cannot break out of the JSON-LD", len(scripts) == 1 and "<script>alert(1)" not in head(h), len(scripts))
names = [n.get("name", "") for n in json.loads(scripts[0])["@graph"]] if scripts else []
check("...and the JSON-LD still holds the exact name", any(INJECT in n for n in names), names)

# --- robots.txt and sitemap.xml ----------------------------------------------------------
st, _, txt = anon.get("/robots.txt")
check("robots.txt points to the sitemap and keeps private pages out", st == 200 and re.search(r"^Sitemap: https?://\S+/sitemap\.xml$", txt, re.M) and "Disallow: /settings/" in txt, txt[:200])
st, is_index, file_statuses, locs = sitemap_locs(anon)
check("sitemap.xml is an index of sitemap files, each of them served", st == 200 and is_index and file_statuses and all(s == 200 for s in file_statuses), (st, is_index, file_statuses))
check("sitemap: the site's own pages are in",  any(l.endswith("/workshops/discover") for l in locs), len(locs))
check("sitemap: public workshops and profiles with a name are in", any(l.endswith(f"/w/{public}") for l in locs) and any(l.endswith(f"/u/seo_{tag}") for l in locs), len(locs))
check("sitemap: private, members-only workshops and thin profiles are not",
      not any(l.endswith(f"/w/{private}") or l.endswith(f"/w/{members}") or l.endswith(f"/u/{other.handle}") for l in locs), len(locs))

# --- a public workshop's lists and posts are indexed; filtered, empty or not public are not --
st, dev = owner.api("POST", f"/v1/workshops/{public}/assets", {"kind": "device", "name": "Grundig 5040", "brand": "Grundig"})
assert st in (200, 201), (st, dev)
st, _, h = anon.get(f"/w/{public}/repairs")
robots, canon, _ = seo(h, "public workshop repairs list")
check("a public workshop's repairs list (not empty) is indexed", robots.startswith("index") and canon.endswith(f"/w/{public}/repairs"), (robots, canon))
st, _, h = anon.get(f"/w/{public}/logbook")
check("...and its logbook (the new device's first entry)", seo(h, "logbook")[0].startswith("index"), st)
st, _, h = anon.get(f"/w/{evil}/logbook")
check("...a logbook with no entries yet is not", seo(h, "empty logbook")[0].startswith("noindex"), st)
st, _, h = anon.get(f"/w/{public}/projects")
check("...an empty projects list is not", seo(h, "empty projects list")[0].startswith("noindex"), st)
st, _, h = anon.get(f"/w/{public}/repairs?status=received")
robots, canon, _ = seo(h, "filtered repairs list")
check("...a filtered list is not, and points to the whole list", robots.startswith("noindex") and canon.endswith(f"/w/{public}/repairs"), (robots, canon))
owner.api("POST", f"/v1/workshops/{members}/assets", {"kind": "device", "name": "Club radio"})
st, _, h = xb.get(f"/w/{members}/repairs")
check("...a members-only workshop's list is not", seo(h, "members repairs list")[0].startswith("noindex"), st)


def post_in(slug):
    img = png(80, 70)
    st, up = owner.api("POST", "/v1/posts/photos/upload", {"content_type": "image/png", "size": len(img)})
    put(up["url"], img, up["headers"])
    st, p = owner.api("POST", "/v1/posts", {"caption": f"Bench photo {tag}", "workshop": slug, "photo_keys": [up["key"]]})
    assert st == 201, (st, p)
    return p["id"]


pub_post, mem_post = post_in(public), post_in(members)
st, _, h = anon.get(f"/p/{pub_post}")
check("a post in a public workshop is indexed", seo(h, "post in public workshop")[0].startswith("index"), st)
st, _, h = xb.get(f"/p/{mem_post}")
check("...a post in a members-only workshop is not", seo(h, "post in members workshop")[0].startswith("noindex"), st)

# --- ...and the sitemap lists exactly the indexed ones ---------------------------------
st, is_index, file_statuses, locs = sitemap_locs(anon)
check("sitemap: every file served (posts included)", st == 200 and all(s == 200 for s in file_statuses), file_statuses)
check("sitemap: a public workshop's lists with something in them are in",
      any(l.endswith(f"/w/{public}/repairs") for l in locs) and any(l.endswith(f"/w/{public}/logbook") for l in locs), len(locs))
check("sitemap: its empty lists are not", not any(l.endswith(f"/w/{public}/projects") or l.endswith(f"/w/{public}/tools") for l in locs), len(locs))
check("sitemap: a members-only workshop's lists are not", not any(f"/w/{members}/" in l for l in locs), len(locs))
check("sitemap: a post in a public workshop is in, one in a members-only workshop is not",
      any(l.endswith(f"/p/{pub_post}") for l in locs) and not any(l.endswith(f"/p/{mem_post}") for l in locs), (pub_post, mem_post))

# --- an item's page: worth finding once there is something to read on it -------------------
LONG = "The main supply rail measures 310 V where the diagram says 280 V, and the hum does not change with the volume control."


def item(path):
    """Its page as a visitor gets it: robots, canonical, title, JSON-LD article, html."""
    st, _, h = anon.get(path)
    robots, canon, graph = seo(h, path)
    title = htmllib.unescape(re.findall(r"<title>(.*?)</title>", h, re.S)[0])
    return robots, canon, title, next((n for n in graph if n.get("@type") == "Article"), {}), h


REP = f"/w/{public}/repairs/{dev['id']}"
robots, *_ = item(REP)
check("an item with only a name is not for search engines", robots.startswith("noindex"), robots)
check("...nor in the sitemap", not any(l.endswith(REP) for l in sitemap_locs(anon)[3]))
st, e1 = owner.api("POST", f"/v1/assets/{dev['id']}/log", {"title": "First look", "body": LONG, "status": "diagnosing"})
assert st in (200, 201), (st, e1)
robots, canon, title, art, h = item(REP)
check("...once its logbook says something, it is", robots.startswith("index") and canon.endswith(REP), (robots, canon))
check("...and in the sitemap, without the start of a short logbook", [l.split(REP)[1] for l in sitemap_locs(anon)[3] if REP in l] == [""])
owner.api("PATCH", f"/v1/assets/{dev['id']}", {"model": "5040 W/3D"})
st, x = owner.api("PUT", f"/v1/assets/{dev['id']}/outcome", {"symptom": "Hum on all bands. Weak on FM too.", "cause": "Dried out capacitors", "fix": "Recapped the supply"})
assert st == 200, (st, x)
robots, canon, title, art, h = item(REP)
check("its title: what it is, and what was wrong", title.startswith(f"Grundig 5040 W/3D repair: Hum on all bands · Seo Bench {tag}"), title)
check("...its description: the repair in short", "Symptom: Hum on all bands" in meta(head(h), "name", "description")[0], meta(head(h), "name", "description"))
check("an article by the workshop, about the thing, which is not for sale",
      art.get("author", {}).get("url", "").endswith(f"/w/{public}") and art.get("about", {}).get("@type") == "Thing" and art.get("headline", "").startswith("Grundig 5040")
      and art.get("datePublished") and art.get("dateModified") and "Product" not in json.dumps(art), art)
h1 = [re.sub(r"<[^>]+>", "", x).strip() for x in re.findall(r"<h1.*?</h1>", h, re.S)]
check("its one main heading is its name; the workshop's own page keeps the workshop's", h1 == ["Grundig 5040"] and f"Seo Bench {tag}</h1>" in re.sub(r"<!--.*?-->", "", anon.get(f"/w/{public}")[2]), h1)

# what was measured and what went in, on the page a search leads to
st, sh = owner.api("POST", f"/v1/assets/{dev['id']}/readings", {"name": "Supply rails", "rows": [{"place": "TP1", "label": "Anode supply", "unit": "V", "before": "310", "after": "281"}]})
assert st in (200, 201), (st, sh)
st, e2 = owner.api("POST", f"/v1/assets/{dev['id']}/log", {"title": "Recapped", "body": "Short", "parts": [{"name": "Capacitor 50 uF 350 V", "quantity": 2, "place": "C12"}]})
assert st in (200, 201), (st, e2)
h = item(REP)[4]
check("a visitor reads the readings under the logbook, without the tab", "Supply rails" in h and "Anode supply" in h and ">281<" in h)
check("...and the parts, when the workshop shows them", "Parts taken out and fitted" in h and h.count("Capacitor 50 uF 350 V") > 1, h.count("Capacitor 50 uF 350 V"))
own = ob.get(REP)[2]
check("...its people have tabs for that", "Anode supply" not in own and "Parts taken out and fitted" not in own)

# one entry by itself
E1, E2 = f"{REP}/log/{e1['id']}", f"{REP}/log/{e2['id']}"
check("an entry with little to say is not for search engines", item(E1)[0].startswith("noindex") and item(E2)[0].startswith("noindex"))
owner.api("POST", f"/v1/assets/{dev['id']}/comments", {"body": "What does the rectifier tube measure?", "entry_id": e1["id"]})
check("...one that people talk about is", item(E1)[0].startswith("index"), item(E1)[0])

# a long logbook: from the start, in parts, each a page of its own
robots, canon, *_ = item(f"{REP}/story")
check("a short logbook from the start points to the item's page", robots.startswith("noindex") and canon.endswith(REP), (robots, canon))
for n in range(21):
    st, x = owner.api("POST", f"/v1/assets/{dev['id']}/log", {"title": f"Step {n + 1}", "body": f"Measured and noted, step {n + 1}."})
    assert st in (200, 201), (st, x)
robots, canon, title, art, h = item(f"{REP}/story")
check("a long one is to be found", robots.startswith("index") and canon.endswith(f"{REP}/story") and "from the start, part 1 of 2" in title and art.get("position") == 1, (robots, canon, title))
robots, canon, title, art, h = item(f"{REP}/story?part=2")
check("...each part by itself, not as the first one", robots.startswith("index") and canon.endswith(f"{REP}/story?part=2") and "part 2 of 2" in title and art.get("position") == 2, (robots, canon, title))
check("...the last with what was measured", "Anode supply" in h and f'href="{REP}/story"' in h)
check("...all of them in the sitemap", sorted(l.split(REP)[1] for l in sitemap_locs(anon)[3] if REP in l) == ["", "/story", "/story?part=2"], [l for l in sitemap_locs(anon)[3] if REP in l])

# not for everyone: not for search engines
owner.api("PATCH", f"/v1/assets/{dev['id']}", {"people_only": True})
st, _, h = ob.get(REP)
check("an item only for its people: noindex, and gone from the sitemap", seo(h, "people only")[0].startswith("noindex") and not any(REP in l for l in sitemap_locs(anon)[3]), st)
owner.api("PATCH", f"/v1/assets/{dev['id']}", {"people_only": False})

# a demo's story is made up: it says so, and is not for search engines or model pages
garage = anon.get("/w/0xgarage")
if garage[0] == 200:
    locs = sitemap_locs(anon)[3]
    check("the demo garage says that it is made up, and is noindex", "Demo: a made-up story" in garage[2] and seo(garage[2], "demo")[0].startswith("noindex") and not any("/w/0xgarage" in l for l in locs))
    car = re.search(r"/w/0xgarage/repairs/\d+", anon.get("/w/0xgarage/repairs")[2]).group(0)
    st, _, h = anon.get(car)
    check("...its car too, which is on no model page", seo(h, "demo car")[0].startswith("noindex") and "Demo: a made-up story" in h and "/models/vehicles/" not in h and "0xgarage" not in anon.get("/models/vehicles")[2], st)

# --- data for the pages' scripts stays out of search results ----------------------------
import urllib.request  # noqa: E402
with urllib.request.urlopen(WEB + f"/u/seo_{tag}/posts") as r:
    check("JSON for the pages' scripts says X-Robots-Tag: noindex", r.headers.get("X-Robots-Tag") == "noindex" and "json" in r.headers.get("Content-Type", ""), dict(r.headers))
st, _, h = anon.get(f"/u/seo_{tag}")
check("...and a profile never links to that JSON (Show more posts goes to the page)", "/posts?before=" not in h, st)

print("all seo checks passed")
