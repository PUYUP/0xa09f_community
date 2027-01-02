#!/usr/bin/env python3
"""
End-to-end check of vehicle model pages: a page per generation that never
mixes with another's, the model's page that lists them with their years and
engines, projects counted, following one generation or the whole model:

  python3 scripts/smoke_vehicle_models.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import json
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

a, b, fan = Member("vma"), Member("vmb"), Member("vmf")
tag = secrets.token_hex(3)
brand, bk = f"Meridian {tag}", f"meridian{tag}"
MV = f"/v1/models/{bk}"
both = {"description": "", "visibility": "public", "fields": ["electronics", "vehicle"]}
wa = a.api("POST", "/v1/workshops", both | {"name": f"Generation Garage A {tag}"})[1]
wb = b.api("POST", "/v1/workshops", both | {"name": f"Generation Garage B {tag}"})[1]
A, B = f"/v1/workshops/{wa['slug']}/assets", f"/v1/workshops/{wb['slug']}/assets"
car = {"kind": "device", "field": "vehicle", "vehicle_type": "car", "brand": brand, "model": "325i"}


def add(who, where, **more):
    st, r = who.api("POST", where, car | more)
    if st != 201:
        raise SystemExit(f"cannot add a vehicle: {st} {r}")
    return r


def get(path, who=None):
    return who.api("GET", path) if who else call("GET", API + path)


one = add(a, A, name="Red one", generation="E30", engine_code="M20B25", year=1988)
two = add(b, B, name="Blue one", generation="e-30", engine_code="m20 b25", year=1985)
build = add(b, B, kind="project", name="Track car", generation="E30", engine_code="M50B25", year=1990)
later = add(b, B, name="Silver one", generation="E36", engine_code="M50B25", year=1993)
loose = add(a, A, name="Nobody knows")
hidden = add(b, B, name="Kept apart", generation="E21", year=1979, people_only=True)
radio = a.api("POST", A, {"kind": "device", "field": "electronics", "name": "A radio", "brand": brand, "model": "325i"})[1]
sketch = a.api("POST", A, {"kind": "project", "field": "electronics", "name": "A gadget"})[1]

V = f"{MV}/325i?field=vehicle"
st, e30 = get(f"{V}&generation=e30")
check("one generation across workshops, whatever its spelling", st == 200 and (e30["brand"], e30["model"], e30["generation"], e30["generation_key"]) == (brand, "325i", "E30", "e30"), (st, e30))
check("...a project built on one counts too", (e30["repairs"], e30["projects"], e30["workshops"]) == (2, 1, 2) and {i["name"] for i in e30["items"]} == {"Red one", "Blue one", "Track car"}, e30["items"])
check("...its years and engines, each once", (e30["year_from"], e30["year_to"]) == (1985, 1990) and [(x["code"], x["vehicles"]) for x in e30["engines"]] == [("M20B25", 2), ("M50B25", 1)], e30.get("engines"))
check("...and the other generations to look at, oldest first", [g["generation_key"] for g in e30["generations"]] == ["e30", "e36"], e30["generations"])
st, whole = get(V)
check("the model's page counts them all", st == 200 and (whole["repairs"], whole["projects"], whole["year_from"], whole["year_to"]) == (4, 1, 1985, 1993) and not whole.get("generation"), whole)
check("...lists its generations", [(g["generation"], g["repairs"], g["projects"], g["year_from"], g["year_to"], [x["code"] for x in g["engines"]]) for g in whole["generations"]]
      == [("E30", 2, 1, 1985, 1990, ["M20B25", "M50B25"]), ("E36", 1, 0, 1993, 1993, ["M50B25"])], whole["generations"])
check("...and adds up only those that do not say theirs", [i["name"] for i in whole["items"]] == ["Nobody knows"], whole["items"])
check("never what is kept to its people", "e21" not in json.dumps(whole) and "e21" in json.dumps(get(V, b)[1]))

# what fails on one is not said of the other
for who, item, cause in ((a, one, "Cracked rubber brake hose"), (b, later, "Worn rear shock mounts")):
    who.api("POST", f"/v1/assets/{item['id']}/log", {"body": "Done.", "status": "done"})
    st, r = who.api("PUT", f"/v1/assets/{item['id']}/outcome", {"outcome": "fixed", "symptom": "Knocks", "cause": cause, "fix": "Replaced"})
    check(f"(ended: {cause})", st == 200, r)
faults = lambda g: [f["what"] for f in get(f"{V}{g}")[1]["faults"]]
check("faults stay with their generation", faults("&generation=E30") == ["Cracked rubber brake hose"] and faults("&generation=E36") == ["Worn rear shock mounts"] and faults("") == [], (faults("&generation=e30"), faults("&generation=e36"), faults("")))

# electronics of the same name is another model, without generations
st, r = get(f"{MV}/325i")
check("electronics of the same name stays apart", st == 200 and r["repairs"] == 1 and "generations" not in r and "engines" not in r and r["items"][0]["name"] == "A radio", r)
check("...and has no generations", get(f"{MV}/325i?generation=e30")[0] == 404 and get(f"{V}&generation=e99")[0] == 404 and get(f"{V}&generation=---")[0] == 404)
check("a project of one's own has no model", "model_page" not in get(f"/v1/assets/{sketch['id']}")[1])

page = lambda item, who=None: get(f"/v1/assets/{item['id']}", who)[1].get("model_page") or {}
check("a vehicle links to its generation, and counts that one", (page(one).get("generation"), page(one).get("generation_key"), page(one).get("others")) == ("E30", "e30", 2), page(one))
check("...a project too", (page(build).get("generation_key"), page(build).get("others")) == ("e30", 2), page(build))
check("...one that does not say, to the list of all", (page(loose).get("generation_key"), page(loose).get("others")) == (None, 4), page(loose))

# the lists
st, r = get(f"{MV}?field=vehicle")
check("the brand's page: one model, with its generations", st == 200 and [(m["model_key"], m["repairs"], m["projects"], m["generations"]) for m in r["models"]] == [("325i", 4, 1, 2)], r)
r = get(f"/v1/search?type=models&q=meridian+{tag}+e30")[1]
check("search finds the generation", r["counts"]["models"] == 1 and [(m["generation"], m["generation_key"], m["repairs"], m["projects"]) for m in r["models"]] == [("E30", "e30", 2, 1)], r["models"])
r = get(f"/v1/search?type=models&q=meridian+{tag}&field=vehicle")[1]
check("...and all of them by the model", r["counts"]["models"] == 3 and {m.get("generation_key", "") for m in r["models"]} == {"", "e30", "e36"}, r["models"])
files = next(s["files"] for s in get("/v1/sitemap")[1]["sections"] if s["name"] == "models")
paths = {p["path"] for n in range(1, files + 1) for p in get(f"/v1/sitemap/models/{n}")[1]["pages"]}
W = f"/models/vehicles/{bk}/325i"
check("the sitemap has each generation and the list", {W, f"{W}/e30", f"{W}/e36", f"/models/{bk}/325i"} <= paths and f"{W}/e21" not in paths, [p for p in paths if bk in p])
a.api("PATCH", f"/v1/assets/{loose['id']}", {"generation": "E36"})
paths = {p["path"] for n in range(1, files + 1) for p in get(f"/v1/sitemap/models/{n}")[1]["pages"]}
check("...the list also when every vehicle says its own", W in paths and get(V)[1]["items"] == [], [p for p in paths if bk in p])

# following one generation, or the model
st, f1 = fan.api("POST", f"{MV}/325i/follow?field=vehicle&generation=E30")
check("following one generation", st == 200 and f1["id"] and get(f"{V}&generation=e30", fan)[1]["follow"].get("id") == f1["id"] and not get(f"{V}&generation=e36", fan)[1]["follow"].get("id") and not get(V, fan)[1]["follow"].get("id"), f1)
st, f2 = fan.api("POST", f"{MV}/325i/follow?field=vehicle")
check("...and the model whatever its generation", st == 200 and f2["id"] not in (None, f1["id"]) and get(V, fan)[1]["follow"].get("id") == f2["id"], f2)
follows = fan.api("GET", "/v1/follows?of=model")[1]["follows"]
check("the list of what one follows names both", [(x["name"], x["items"], x["url"]) for x in follows] == [(f"{brand} 325i", 5, W), (f"{brand} 325i E30", 3, f"{W}/e30")], follows)
fan.api("DELETE", f"/v1/follows/{f2['id']}")
b.api("POST", f"/v1/assets/{two['id']}/log", {"title": "Sills welded", "body": "Both sides."})
b.api("POST", f"/v1/assets/{later['id']}/log", {"title": "Shocks out", "body": "Rear."})
seen = json.dumps(fan.api("GET", "/v1/feed?following=1")[1])
check("the Following feed: that generation only", "Sills welded" in seen and "Shocks out" not in seen, seen[:300])

# the website
web = Browser()
st, _, html = web.get(W)
check("web: the model's page lists its generations", st == 200 and f'href="{W}/e30"' in html and f'href="{W}/e36"' in html and "1985 to 1990" in html and "repairs and restorations by generation" in html, st)
st, _, html = web.get(f"{W}/e30")
check("web: a generation's page", st == 200 and f"{brand} 325i E30" in html and "Cracked rubber brake hose" in html and "Worn rear shock mounts" not in html and "M20B25" in html and "Other generations of the" in html and f'href="{W}/e36"' in html, st)
st, loc, _ = web.get(f"/models/vehicles/Meridian-{tag}/325I/E-30")
check("web: one address each", st in (301, 308) and loc.endswith(f"{W}/e30"), (st, loc))
check("web: no such generation", web.get(f"{W}/e99")[0] == 404 and web.get(f"/models/vehicles/nosuch{tag}")[0] == 404)
st, _, html = web.get(f"/models/vehicles/{bk}")
check("web: the brand", st == 200 and f'href="{W}"' in html and "2 generations" in html, st)
st, _, html = web.get("/models/vehicles")
st2, _, other = web.get("/models")
check("web: vehicles and electronics are two lists", st == st2 == 200 and f'href="/models/vehicles/{bk}"' in html and f'href="/models/{bk}"' not in html and f'href="/models/{bk}"' in other and 'href="/models/vehicles"' in other, (st, st2))
st, _, html = web.get(f"/w/{wa['slug']}/repairs/{one['id']}")
check("web: a vehicle links to its generation", st == 200 and f'href="{W}/e30"' in html and f"2 more {brand} 325i E30 to compare" in html, st)
st, _, body = web.get(f"/models/vehicles/generations?brand=meridian+{tag}&model=325i")
check("web: the generations to choose from while adding one", st == 200 and [g["generation"] for g in json.loads(body)["generations"]] == ["E30", "E36"], body)
st, _, body = web.get("/sitemaps/pages.xml")
check("web: the sitemap has the vehicles page", st == 200 and "/models/vehicles<" in body, st)
mine = Browser()
mine.login(fan)
mine.post("/following?/follow", of="model", brand=bk, model="325i", generation="e36", field="vehicle", back=f"{W}/e36")
check("web: Follow on a generation's page", get(f"{V}&generation=e36", fan)[1]["follow"].get("id"))

print("all vehicle model checks passed")
