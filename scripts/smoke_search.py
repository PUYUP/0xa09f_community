#!/usr/bin/env python3
"""
Full-text search on the Workshops page (?q=): names and descriptions, English
stemming, prefix matching, names ranked above descriptions, and the same
visibility rules as the lists it searches.
  python3 scripts/smoke_search.py
"""

import os
import secrets
import sys
import urllib.parse

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

owner, visitor = Member("sowner"), Member("svisitor")
tag = "z" + secrets.token_hex(4)  # a word no other workshop contains


def make(name, description, visibility):
    st, w = owner.api("POST", "/v1/workshops", {"name": f"{name} {tag}", "description": description, "visibility": visibility})
    assert st == 201, (st, w)
    return w["slug"]


radio = make("Valve Radio Restoration", "Philips and Grundig sets from the fifties.", "public")
scope = make("Scope Repair", "Tektronix 465 oscilloscopes, and the odd tube amplifier.", "public")
tube = make("Tube Bench", "", "public")
secret = make("Secret Tube Lab", "Hidden away.", "private")


def discover(q, who=None):
    path = "/v1/discover/workshops?q=" + urllib.parse.quote(q)
    st, r = who.api("GET", path) if who else call("GET", API + path)
    assert st == 200, (st, r)
    return [w["slug"] for w in r["workshops"]], r["total"]


found, total = discover(tag)
check("search finds public workshops by a word in the name", set(found) == {radio, scope, tube} and total == 3, (found, total))
check("private workshops never show up in search", secret not in found, found)
found, _ = discover(f"radios {tag}")
check("English stemming: 'radios' finds 'Radio'", found == [radio], found)
found, _ = discover(f"tektro {tag}")
check("prefix matching inside the description: 'tektro' finds 'Tektronix'", found == [scope], found)
found, _ = discover(f"grundig philips {tag}")
check("every word must match (in any order)", found == [radio], found)
found, _ = discover(f"tube {tag}")
check("a match in the name ranks above one in the description", found[:2] == [tube, scope], found)
found, total = discover(f"nothinglikethis {tag}")
check("no match gives an empty list", found == [] and total == 0, found)
st, r = call("GET", API + "/v1/discover/workshops?q=" + urllib.parse.quote("& | ! :* <-> '"))
check("tsquery syntax typed by people is harmless", st == 200, st)

st, r = owner.api("GET", "/v1/workshops?q=" + urllib.parse.quote(f"tube {tag}"))
mine = [w["slug"] for w in r["workshops"]]
check("Yours: search covers your own workshops, private ones too", st == 200 and set(mine) == {tube, scope, secret}, mine)
found, _ = discover(tag, owner)
check("Discover search still leaves out your own workshops", found == [], found)

# --- web ---------------------------------------------------------------------------
anon, vb = Browser(), Browser()
vb.login(visitor)
st, _, html = anon.get("/workshops/discover?q=" + urllib.parse.quote(f"radio {tag}"))
check("web: signed-out search works", st == 200 and f"Valve Radio Restoration {tag}" in html and f"Scope Repair {tag}" not in html, st)
check("...says how many match and offers to clear", "1 workshop matches" in html and "Clear search" in html, st)
check("...and keeps what was typed in the box", f'value="radio {tag}"' in html, st)
st, _, html = vb.get("/workshops/discover?q=" + tag)
check("web: the tabs keep the search", f'href="/workshops?q={tag}"' in html, st)
st, _, html = vb.get("/workshops/discover?q=" + urllib.parse.quote(f"nothinglikethis {tag}"))
check("web: no results says so", "No workshops match" in html, st)
ob = Browser()
ob.login(owner)
st, _, html = ob.get("/workshops?q=" + tag)
check("web: Yours search lists your matching workshops", st == 200 and "4 workshops match" in html and f"Secret Tube Lab {tag}" in html, st)
st, _, html = ob.get("/workshops")
check("web: without a search there is no summary", "Clear search" not in html, st)

print("all search checks passed")
