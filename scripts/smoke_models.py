#!/usr/bin/env python3
"""
End-to-end check of device model pages (the same brand and model across
workshops): the repairs, and what they add up to (common faults, parts
replaced, readings, public manuals); brands, and finding a model:

  python3 scripts/smoke_models.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import secrets
import sys

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check  # noqa: E402

a, b, outsider = Member("mda"), Member("mdb"), Member("mdo")
tag = secrets.token_hex(2)
model = f"CD-61{tag}"
key = f"cd61{tag}"
st, wa = a.api("POST", "/v1/workshops", {"name": f"Model Bench A {tag}", "description": "", "visibility": "public"})
st, wb = b.api("POST", "/v1/workshops", {"name": f"Model Bench B {tag}", "description": "", "visibility": "public"})
st, wp = b.api("POST", "/v1/workshops", {"name": f"Model Bench P {tag}", "description": "", "visibility": "private"})
st, d1 = a.api("POST", f"/v1/workshops/{wa['slug']}/assets", {"kind": "device", "name": "Mum's CD player", "brand": "Philips", "model": model, "first_entry": "Skips on every disc."})
st, d2 = b.api("POST", f"/v1/workshops/{wb['slug']}/assets", {"kind": "device", "name": "Flea market find", "brand": "PHILIPS", "model": model.replace("-", " ").lower(), "first_entry": "No disc detected."})
st, d3 = b.api("POST", f"/v1/workshops/{wp['slug']}/assets", {"kind": "device", "name": "Private one", "brand": "philips", "model": model})
M = f"/v1/models/philips/{key}"

st, m = call("GET", API + M)
check("one model across workshops, whatever its spelling", st == 200 and m["repairs"] == 2 and m["workshops"] == 2 and m["brand"] and len(m["items"]) == 2, (st, m.get("repairs")))
check("...never what is in private workshops", not any(i["name"] == "Private one" for i in m["items"]), [i["name"] for i in m["items"]])
check("...their people see theirs too", b.api("GET", M)[1]["repairs"] == 3, b.api("GET", M)[1]["repairs"])
check("...with the latest logbook entries", len(m["entries"]) == 2 and all(e.get("workshop_slug") for e in m["entries"]), len(m["entries"]))

st, item = call("GET", API + f"/v1/assets/{d1['id']}")
mp = item.get("model_page") or {}
check("an item links to its model, with how many others there are", mp.get("brand_key") == "philips" and mp.get("model_key") == key and mp.get("others") == 1, mp)

# a problem and its solution show on the model page
st, h = a.api("POST", f"/v1/assets/{d1['id']}/help", {"note": "Laser current fine, still skips."})
th = call("GET", API + f"/v1/assets/{d1['id']}/comments")[1]
first = th["comments"][0]["id"]
st, ans = outsider.api("POST", f"/v1/assets/{d1['id']}/comments", {"parent_id": first, "body": "Clean and grease the sled rails."})
st, m = call("GET", API + M)
check("open problems show, waiting for an answer", any(p["open"] and p["note"].startswith("Laser current") for p in m["problems"]), m["problems"])
a.api("POST", f"/v1/comments/{ans['id']}/helped")
st, m = call("GET", API + M)
solved = [p for p in m["problems"] if not p["open"]]
check("...and solved ones with the answer that fixed it", solved and solved[0]["helped"]["body"].startswith("Clean and grease") and "#comment-" in solved[0]["helped"]["url"], m["problems"])

st, r = call("GET", API + "/v1/models/philips/nosuchmodel123")
check("an unknown model is not found", st == 404, st)
st, r = call("GET", API + "/v1/sitemap")
check("models have a sitemap", any(s["name"] == "models" and s["files"] >= 1 for s in r["sections"]), r)
st, r = call("GET", API + "/v1/sitemap/models/1")
check("...listing this one", any(p["path"] == f"/models/philips/{key}" for p in r["pages"]), st)

web = Browser()
st, _, html = web.get(f"/models/philips/{key}")
check("web: the model page, for visitors too", st == 200 and "Asked and answered" in html and "Clean and grease the sled rails." in html and "Flea market find" in html, st)
st, _, html = web.get(f"/w/{wb['slug']}/repairs/{d2['id']}")
check("web: an item says how many more there are", st == 200 and f"/models/philips/{key}" in html and "1 more" in html, st)

# --- what the repairs add up to -------------------------------------------------------------------
A, B = f"/v1/workshops/{wa['slug']}/assets", f"/v1/workshops/{wb['slug']}/assets"
brand = f"Kestrel {tag}"
bk, K = f"kestrel{tag}", f"/v1/models/kestrel{tag}/r5"
base = {"kind": "device", "brand": brand, "model": "R-5"}
st, r1 = a.api("POST", A, base | {"name": "Hall radio"})
st, r2 = b.api("POST", B, base | {"name": "Attic radio", "model": "R5"})
st, r3 = b.api("POST", B, base | {"name": "Parts donor", "model": "r 5"})
st, k = call("GET", API + K)
check("nothing to add up yet", st == 200 and (k["faults"], k["parts"], k["parts_from"], k["readings"], k["links"]) == ([], [], 0, [], []), k)


def ended(who, item, outcome, **lines):
    who.api("POST", f"/v1/assets/{item['id']}/log", {"body": "Done.", "status": "done"})
    st, r = who.api("PUT", f"/v1/assets/{item['id']}/outcome", {"outcome": outcome} | lines)
    if st != 200:
        raise SystemExit(f"cannot record the outcome: {st} {r}")


ended(a, r1, "fixed", symptom="Loud hum", cause="Dried out filter capacitors", fix="Fitted new ones")
ended(b, r2, "fixed", symptom="Hums, no stations", cause="The filter capacitor was dried out.", fix="Replaced")
ended(b, r3, "not_repairable", reason="Mains transformer burnt, no spare")
k = call("GET", API + K)[1]
f = k["faults"]
check("the fault several repairs found comes first, counted", len(f) == 2 and f[0]["repairs"] == 2 and "ilter capacitor" in f[0]["what"] and {c["item"]["name"] for c in f[0]["cases"]} == {"Hall radio", "Attic radio"}, f)
check("...each case as its repair says it", {c["symptom"] for c in f[0]["cases"]} == {"Loud hum", "Hums, no stations"} and all(c["outcome"] == "fixed" and c["item"]["workshop"]["slug"] for c in f[0]["cases"]), f[0])
check("...and why one could not be fixed", f[1]["cases"][0]["outcome"] == "not_repairable" and f[1]["cases"][0]["reason"].startswith("Mains transformer"), f[1])

a.api("POST", f"/v1/assets/{r1['id']}/log", {"body": "Recapped.", "parts": [
    {"name": "47 uF 450 V", "place": "C12, C13", "removed": "50 uF Frako", "quantity": 2}, {"name": "Mains cord", "quantity": 1}]})
b.api("POST", f"/v1/assets/{r2['id']}/log", {"body": "Recapped too.", "parts": [{"name": "47uF/450V", "place": "C12", "quantity": 1}]})
k = call("GET", API + K)[1]
check("parts replaced: the same one in two repairs, and where", k["parts_from"] == 2 and k["parts"][0]["repairs"] == 2 and k["parts"][0]["places"] == ["C12", "C13"] and k["parts"][0]["removed"] == ["50 uF Frako"] and len(k["parts"]) == 2, k["parts"])
b.api("PATCH", f"/v1/workshops/{wb['slug']}", {"show_parts": False})
check("...not those of a workshop that hides its parts", call("GET", API + K)[1]["parts_from"] == 1 and b.api("GET", K)[1]["parts_from"] == 2, call("GET", API + K)[1]["parts"])

row = {"place": "V1", "label": "Anode", "unit": "V", "min": 200, "max": 240}
a.api("POST", f"/v1/assets/{r1['id']}/readings", {"name": "Tube voltages", "rows": [row | {"before": "150", "after": "221"}]})
b.api("POST", f"/v1/assets/{r2['id']}/readings", {"name": "Voltages", "rows": [row | {"before": "215"}]})
k = call("GET", API + K)[1]
line = k["readings"][0]["rows"][0] if k["readings"] else {}
check("what healthy ones measure, and what it was before", line.get("healthy") == {"low": 215, "middle": 218, "high": 221, "repairs": 2} and line.get("before") == {"low": 150, "middle": 150, "high": 150, "repairs": 1} and (line["min"], line["max"]) == (200, 240), k["readings"])

# manuals: a link may be shown, a file never
D1 = f"/v1/assets/{r1['id']}/documents"
manual = "https://example.org/kestrel-r5.pdf"
st, doc = a.api("POST", D1, {"title": "Service manual", "url": manual})
check("a link is the workshop's own at first", st == 201 and not doc.get("public") and call("GET", API + K)[1]["links"] == [] and "links" not in call("GET", API + f"/v1/assets/{r1['id']}")[1], doc)
check("only those who can edit show it", outsider.api("PATCH", f"{D1}/{doc['id']}", {"public": True})[0] == 403 and call("PATCH", API + f"{D1}/{doc['id']}", {"public": True})[0] == 401)
st, _ = a.api("PATCH", f"{D1}/{doc['id']}", {"public": True})
seen = call("GET", API + f"/v1/assets/{r1['id']}")[1]
check("shown: visitors see it on the item, and on its model's page", st == 204 and [x["url"] for x in seen.get("links", [])] == [manual] and "documents" not in seen and [x["url"] for x in call("GET", API + K)[1]["links"]] == [manual], seen.get("links"))
b.api("POST", f"/v1/assets/{r2['id']}/documents", {"title": "The same manual", "url": manual, "public": True})
check("...each address once", len(call("GET", API + K)[1]["links"]) == 1, call("GET", API + K)[1]["links"])
st, r = a.api("PATCH", f"{D1}/999999999", {"public": True})
st2, r2_ = a.api("PATCH", f"{D1}/{doc['id']}", {})
st3, r3_ = a.api("POST", D1, {"title": "File", "key": f"tmp/asset-doc/{r1['id']}/x", "file_name": "x.pdf", "public": True})
check("refused: no such document, nothing said, a file for visitors", (st, st2, st3) == (404, 400, 400) and r3_.get("error") == "files_stay_private", (st, st2, st3, r3_))
b.api("PATCH", f"/v1/assets/{r2['id']}", {"people_only": True})
k = call("GET", API + K)[1]
check("an item kept to its people adds nothing for others", (k["repairs"], k["faults"][0]["repairs"], k["readings"][0]["rows"][0]["healthy"]["repairs"]) == (2, 1, 1) and "Attic" not in str(k), (k["repairs"], k["faults"]))
check("...and for its own people it does", b.api("GET", K)[1]["repairs"] == 3 and b.api("GET", K)[1]["faults"][0]["repairs"] == 2)

# --- brands ---------------------------------------------------------------------------------------
st, hidden = b.api("POST", f"/v1/workshops/{wp['slug']}/assets", {"kind": "device", "name": "Secret set", "brand": brand, "model": "X-99"})
st, br = call("GET", API + f"/v1/models/{bk}")
check("a brand: its models, as visitors see them", st == 200 and br["brand"] == brand and [(x["model_key"], x["repairs"], x["fixed"]) for x in br["models"]] == [("r5", 2, 1)], br)
check("...and its people", [x["model_key"] for x in b.api("GET", f"/v1/models/{bk}")[1]["models"]] == ["r5", "x99"])
st, every = call("GET", API + "/v1/models")
mine = [x for x in every["brands"] if x["brand_key"] == bk]
check("all brands, by name, and the models repaired most", st == 200 and len(mine) == 1 and mine[0]["models"] == 1 and every["brands"] == sorted(every["brands"], key=lambda x: x["brand_key"])
      and 0 < len(every["top"]) <= 12 and [x["repairs"] for x in every["top"]] == sorted((x["repairs"] for x in every["top"]), reverse=True), (st, mine))
check("vehicles are apart", call("GET", API + f"/v1/models/{bk}?field=vehicle")[0] == 404 and not any(x["brand_key"] == bk for x in call("GET", API + "/v1/models?field=vehicle")[1]["brands"]) and call("GET", API + "/v1/models?field=boats")[0] == 400)
check("no such brand", call("GET", API + "/v1/models/nosuchbrand99")[0] == 404 and call("GET", API + "/v1/models/---")[0] == 404)
brands = lambda: [p["path"] for n in range(1, 1 + next(s["files"] for s in call("GET", API + "/v1/sitemap")[1]["sections"] if s["name"] == "brands")) for p in call("GET", API + f"/v1/sitemap/brands/{n}")[1]["pages"]]
before = f"/models/{bk}" in brands()
a.api("POST", A, base | {"name": "Another", "model": "R-7"})
check("a brand is in the sitemap from its second model on", not before and f"/models/{bk}" in brands())

# --- finding a model ------------------------------------------------------------------------------
find = lambda q, who=None: (who.api("GET", f"/v1/search?type=models&q={q}") if who else call("GET", API + f"/v1/search?type=models&q={q}"))[1]
r = find(f"kestrel+{tag}+r5")
check("search finds the model, written another way", r["counts"]["models"] == 1 and [(x["model_key"], x["repairs"]) for x in r["models"]] == [("r5", 2)], r)
check("...not by what is said about it", find(f"kestrel+{tag}+capacitors")["counts"]["models"] == 0 and call("GET", API + f"/v1/search?q=kestrel+{tag}+capacitors")[1]["counts"]["items"] == 1)
check("...nor what one may not see", find(f"kestrel+{tag}+x99")["counts"]["models"] == 0 and find(f"kestrel+{tag}+x99", b)["counts"]["models"] == 1)

# --- the website ----------------------------------------------------------------------------------
st, _, html = web.get(f"/models/{bk}/r5")
check("web: faults, parts, readings and manuals on the model's page", st == 200 and all(w in html for w in ("Common faults", "Mains transformer burnt", "Parts people replaced", "50 uF Frako", "What healthy ones measure", "200 to 240 V", manual, "nofollow")), st)
st, _, html = web.get(f"/models/{bk}")
check("web: the brand's page", st == 200 and brand in html and f'href="/models/{bk}/r5"' in html and "X-99" not in html, st)
st, loc, _ = web.get(f"/models/Kestrel-{tag}")
check("web: one address per brand", st in (301, 308) and loc.endswith(f"/models/{bk}"), (st, loc))
st, _, html = web.get("/models")
check("web: the brands", st == 200 and f'href="/models/{bk}"' in html and "Repaired most" in html, st)
st, _, html = web.get(f"/search?q=kestrel+{tag}")
check("web: search shows the model", st == 200 and f'href="/models/{bk}/r5"' in html, st)
st, _, html = web.get(f"/w/{wa['slug']}/repairs/{r1['id']}")
check("web: visitors see the public manual on the repair", st == 200 and manual in html and "Manuals and links" in html, st)
mine = Browser()
mine.login(a)
IT = f"/w/{wa['slug']}/repairs/{r1['id']}"
st, _, html = mine.get(f"{IT}?tab=details")
check("web: its people see that visitors do, and can hide it", st == 200 and "Visitors see it" in html and "Hide from visitors" in html, st)
mine.post(f"{IT}?/showDocument", document_id=str(doc["id"]), public="0")
check("web: hidden again", manual not in web.get(IT)[2] and "Show to visitors" in mine.get(f"{IT}?tab=details")[2])
mine.post(f"{IT}?/addLink", title="Schematic", url="https://example.org/r5-schematic", public="1")
check("web: a link added for visitors", "https://example.org/r5-schematic" in web.get(IT)[2])

print("all model checks passed")
