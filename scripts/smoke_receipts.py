#!/usr/bin/env python3
"""
Receipts: one purchase of several parts, with the shop, the day, shipping and
its photos and PDFs; the stock and the prices that follow it, who sees it, and
its pages.
  python3 scripts/smoke_receipts.py
"""

import datetime
import os
import re
import sys
import time
import urllib.error

sys.path.insert(0, os.path.dirname(__file__))
from testkit import WEB, Browser, Member, check, fetch, gone, png, put  # noqa: E402

owner, member, viewer, outsider = Member("rowner"), Member("rmember"), Member("rviewer"), Member("routsider")
st, w = owner.api("POST", "/v1/workshops", {"name": "Receipt Bench", "description": "", "visibility": "public"})
slug = w["slug"]
W = f"/v1/workshops/{slug}"
R = f"{W}/receipts"
for who, role in ((member, "member"), (viewer, "viewer")):
    st, inv = owner.api("POST", f"{W}/invitations", {"email": who.email, "role": role})
    who.api("POST", f"/v1/invitations/{inv['id']}/accept")
st, w2 = outsider.api("POST", "/v1/workshops", {"name": "Other Bench", "description": "", "visibility": "public"})
add = lambda kind, name, **k: member.api("POST", f"{W}/assets", {"kind": kind, "name": name, **k})[1]
get = lambda a: member.api("GET", f"/v1/assets/{a['id']}")[1]
IDR = lambda n: {"amount": n * 100, "currency": "IDR"}
line = lambda p, n, cost=None: {"part_id": p["id"], "quantity": n, "cost": None if cost is None else cost * 100}
today = datetime.datetime.now(datetime.timezone.utc).date()
day = lambda ago: (today - datetime.timedelta(days=ago)).isoformat()
res, tube, fuse = add("part", "Resistor 10k", quantity=0), add("part", "EL84", quantity=1), add("part", "Fuse 2A", quantity=0)
_, foreign = outsider.api("POST", f"/v1/workshops/{w2['slug']}/assets", {"kind": "part", "name": "Not yours"})
PDF = b"%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n"


def upload(data, ctype, who=member):
    st, up = who.api("POST", f"{W}/receipt-files/upload", {"content_type": ctype, "size": len(data)})
    assert st == 200, (st, up)
    assert put(up["url"], data, up["headers"]) in (200, 204)
    return up["key"]


def gone_soon(url):
    for _ in range(20):
        if gone(url):
            return True
        time.sleep(0.25)
    return False


# --- adding one ----------------------------------------------------------------------------
new = {"shop": "Glodok", "bought_on": day(3), "note": "Paid in cash", "shipping": 1500000, "lines": [line(res, 100, 20000), line(tube, 2, 300000), line(fuse, 5)]}
st, r = member.api("POST", R, new)
check("a first price asks for its currency, and nothing is added", st == 400 and r["error"] == "currency_needed" and get(res)["quantity"] == 0
      and member.api("GET", R)[1]["count"] == 0, (st, r))
jpg_key, pdf_key = upload(png(600, 800), "image/png"), upload(PDF, "application/pdf")
new |= {"currency": "IDR", "files": [{"key": jpg_key, "name": "nota depan.png"}, {"key": pdf_key, "name": "invoice.pdf"}]}
st, r = member.api("POST", R, new)
check("a receipt with three parts is added", st == 201 and r["shop"] == "Glodok" and r["bought_on"] == day(3) and r["note"] == "Paid in cash" and r["can_edit"], (st, r))
rid = r["id"]
check("its total: what was paid for each, and shipping; a part without a price is said", r["total"] == {"totals": [IDR(335000)], "unpriced": 1} and r["shipping"] == IDR(15000), r["total"])
check("all its parts are in stock", [get(p)["quantity"] for p in (res, tube, fuse)] == [100, 3, 5])
p = get(res)
check("a part's price comes from it, shipping left out", p["price"]["last_cost"] == 2000000 and p["price"]["last_shop"] == "Glodok" and p["price"]["last_at"][:10] == day(3), p["price"])
check("...and its history points at the receipt", p["stock"][0]["receipt_id"] == rid and p["stock"][0]["delta"] == 100, p["stock"][0])
check("the first price chose the workshop's currency", member.api("GET", W)[1]["currency"] == "IDR")
photo, pdf = r["files"]
check("the photo is kept as a JPEG with a thumbnail, the PDF as it is", photo["name"] == "nota depan.png" and photo["url"].endswith(".jpg") and "thumb_url" in photo
      and "thumb_url" not in pdf and fetch(pdf["url"])[1:] == ("application/pdf", PDF) and fetch(photo["url"])[0] == 200, r["files"])

# --- refusals --------------------------------------------------------------------------------
ok = {"bought_on": day(0), "lines": [line(res, 1)]}
for body, why in (({"lines": []}, "no parts"), ({"lines": [line(res, 0)]}, "none of a part"), ({"lines": [line(res, 1), line(res, 2)]}, "a part twice"),
                  ({"lines": [line(foreign, 1)]}, "another workshop's part"), ({"lines": [line(res, 1, -5)]}, "a negative price"), ({"bought_on": day(-3)}, "a day to come"),
                  ({"bought_on": "yesterday"}, "not a day"), ({"shipping": -1}, "negative shipping"), ({"shop": "x" * 121}, "a shop over 120 characters"),
                  ({"files": [{"key": "docs/1/x.pdf", "name": "x"}]}, "a file that was not uploaded here"),
                  ({"files": [{"key": upload(b"just some text, no picture", "application/pdf"), "name": "x.pdf"}]}, "a file that is not a photo or PDF")):
    st, r = member.api("POST", R, ok | body)
    check(f"refused: {why}", st == 400 and r.get("message"), (st, r))
check("...and none of them touched the stock", get(res)["quantity"] == 100 and member.api("GET", R)[1]["count"] == 1)
for size, ctype, why in ((16 << 20, "application/pdf", "over 15 MB"), (10, "text/html", "another type")):
    st, r = member.api("POST", f"{W}/receipt-files/upload", {"content_type": ctype, "size": size})
    check(f"an upload is refused: {why}", st == 400, (st, r))

# --- who sees and changes it -----------------------------------------------------------------
st, r = viewer.api("GET", f"{R}/{rid}")
check("a viewer sees it, without changing it", st == 200 and not r["can_edit"], st)
check("a viewer cannot add, change or delete", [viewer.api("POST", R, ok)[0], viewer.api("PUT", f"{R}/{rid}", ok)[0], viewer.api("DELETE", f"{R}/{rid}")[0],
      viewer.api("DELETE", f"{R}/{rid}/files/{photo['id']}")[0], viewer.api("POST", f"{W}/receipt-files/upload", {"content_type": "image/png", "size": 9})[0]] == [403] * 5)
check("outsiders see none, even in a public workshop", [outsider.api("GET", R)[0], outsider.api("GET", f"{R}/{rid}")[0]] == [403, 403])
O = f"/v1/workshops/{w2['slug']}/receipts/{rid}"
check("...nor through their own workshop", [outsider.api("GET", O)[0], outsider.api("PUT", O, {"bought_on": day(0), "lines": [line(foreign, 1)]})[0], outsider.api("DELETE", O)[0],
      outsider.api("DELETE", f"{O}/files/{photo['id']}")[0]] == [404] * 4)

# --- changing it: the stock follows -----------------------------------------------------------
radio = add("device", "Philips B5X")
member.api("POST", f"/v1/assets/{res['id']}/stock", {"delta": -10, "reason": "", "device_id": radio["id"]})
check("a job's parts cost comes from the receipt (10 of 100 for 20,000)", get(radio)["parts_cost"] == {"totals": [IDR(2000)], "unpriced": 0}, get(radio)["parts_cost"])
mid = get(res)["stock"][-1]["id"]
st, r = member.api("PATCH", f"/v1/assets/{res['id']}/stock/{mid}", {"cost": 1})
check("its price is not changed in the part's history", st == 409 and r["error"] == "on_receipt" and get(res)["price"]["last_cost"] == 2000000, (st, r))
st, r = member.api("PUT", f"{R}/{rid}", {"shop": "Pasar Senen", "bought_on": day(5), "note": "", "shipping": None, "lines": [line(res, 50, 40000), line(fuse, 5, 10000)]})
check("changing it: fewer, one gone, a price added", st == 200 and [l["quantity"] for l in r["lines"]] == [50, 5] and r["total"] == {"totals": [IDR(50000)], "unpriced": 0} and "shipping" not in r, (st, r))
check("the stock follows the difference", [get(p)["quantity"] for p in (res, tube, fuse)] == [40, 1, 5], [get(p)["quantity"] for p in (res, tube, fuse)])
check("...the prices, the shop and the day too", get(res)["price"]["last_shop"] == "Pasar Senen" and get(res)["price"]["last_at"][:10] == day(5) and get(tube).get("price") is None, (get(res)["price"], get(tube).get("price")))
check("...and the job's cost", get(radio)["parts_cost"]["totals"] == [IDR(8000)], get(radio)["parts_cost"])
check("its files stay", len(r["files"]) == 2, r["files"])

# an older receipt written down later does not become the last price
st, old = member.api("POST", R, {"shop": "Long ago", "bought_on": day(400), "lines": [line(res, 10, 1000)]})
check("an older receipt added later is not the last price", st == 201 and get(res)["price"]["last_shop"] == "Pasar Senen" and get(res)["price"]["total_quantity"] == 60, get(res)["price"])
st, l = member.api("GET", R)
check("the list: last bought first, with what all come to", [x["id"] for x in l["receipts"]] == [rid, old["id"]] and l["count"] == 2 and l["totals"] == [IDR(51000)]
      and l["receipts"][0]["files"] == 2 and l["receipts"][0]["names"] == ["Resistor 10k", "Fuse 2A"], l)

# --- files ------------------------------------------------------------------------------------
st, r = member.api("POST", f"{R}/{old['id']}/files", {"key": upload(png(300, 400), "image/png"), "name": "late.png"})
check("a photo is added later", st == 201 and [f["name"] for f in r["files"]] == ["late.png"], (st, r))
st, r = owner.api("POST", f"{R}/{old['id']}/files", {"key": upload(PDF, "application/pdf"), "name": "x.pdf"})
check("...but not with someone else's upload", st == 400 and r["error"] == "invalid_key", (st, r))
st, _ = member.api("DELETE", f"{R}/{rid}/files/{pdf['id']}")
check("removing a PDF deletes the file", st == 204 and gone_soon(pdf["url"]), st)

# --- a part deleted, a receipt deleted ----------------------------------------------------------
member.api("DELETE", f"/v1/assets/{fuse['id']}")
owner.api("DELETE", f"/v1/assets/{fuse['id']}")
st, r = member.api("GET", f"{R}/{rid}")
check("a part deleted since still counts in what was paid", len(r["lines"]) == 1 and r["gone_parts"] == 1 and r["gone_cost"] == IDR(10000) and r["total"]["totals"] == [IDR(50000)], r)
member.api("POST", f"/v1/assets/{res['id']}/stock", {"delta": -5, "reason": ""})  # 45 left, 50 of them from this receipt
st, _ = member.api("DELETE", f"{R}/{rid}")
check("deleting a receipt takes its parts out of stock again (some were used: below zero)", st == 204 and get(res)["quantity"] == -5 and member.api("GET", f"{R}/{rid}")[0] == 404, (st, get(res)["quantity"]))
check("...and its photo goes, with the thumbnail", gone_soon(photo["url"]) and gone_soon(photo["thumb_url"]))
check("...and the job's cost is worked out without it", get(radio)["parts_cost"]["totals"] == [IDR(1000)], get(radio)["parts_cost"])

# --- web ----------------------------------------------------------------------------------------
text = lambda html: re.sub(r"\s+", " ", re.sub(r"<[^>]+>", " ", re.sub(r"(?s)<script.*?</script>", "", html))).replace("\u00a0", " ")
mb, vb, anon = Browser(), Browser(), Browser()
mb.login(member)
vb.login(viewer)
B = f"/w/{slug}/receipts"
st, _, html = mb.get(B)
check("web: the list shows the shop, the day and the total", st == 200 and "Long ago" in html and "IDR 1,000" in text(html) and f'href="{B}/new"' in html, st)
check("web: Receipts is in the workshop's menu", f'href="{B}"' in mb.get(f"/w/{slug}")[2] and f'href="{B}"' not in anon.get(f"/w/{slug}")[2])
check("web: visitors get none of its pages", [anon.get(B)[0], anon.get(f"{B}/{old['id']}")[0], anon.get(f"{B}/new")[0], anon.get(f"{B}/{old['id']}/edit")[0]] == [404] * 4)
check("web: a viewer reads it, without the ways to change it", "Edit" not in text(vb.get(f"{B}/{old['id']}")[2]).split("Long ago", 1)[1] and vb.get(f"{B}/new")[0] == 303)
form = lambda **k: {"part_id": str(tube["id"]), "part_name": "EL84", "part_stock": "1", "part_was": "0", "part_qty": "4", "part_price": "600.000", "shop": "Online", "bought_on": day(0), "shipping": "12.500", "note": "", **k}
st, _, html = mb.post(f"{B}/new?/save", **form(part_price="cheap"))
check("web: something that is not an amount is refused, naming the part and keeping what was typed", st == 400 and "EL84: enter what you paid" in text(html) and 'value="cheap"' in html and 'value="Online"' in html, st)
st, _, html = mb.post(f"{B}/new?/save", **form(part_qty="0"))
check("web: ...and none of a part", st == 400 and "EL84: enter how many" in text(html) and get(tube)["quantity"] == 1, st)
st, loc, _ = mb.post(f"{B}/new?/save", **form())
check("web: a receipt is added and opens (600.000 is six hundred thousand)", st == 303 and re.search(r"/receipts/\d+$", loc) is not None and get(tube)["quantity"] == 5, (st, loc))
page = f"{B}/{loc.rsplit('/', 1)[1]}"
st, _, html = mb.get(page)
check("web: its page says what each cost, shipping and the total", all(s in text(html) for s in ("IDR 600,000", "4 · IDR 150,000 each", "IDR 12,500", "IDR 612,500")), text(html)[-900:])
st, _, html = mb.get(f"/w/{slug}/parts/{tube['id']}")
check("web: the part's history links to it instead of Edit price", f'href="{page}"' in html and "Edit price" not in text(html), st)
st, _, html = mb.get(f"{page}/edit")
check("web: Edit is filled in", st == 200 and 'value="600000"' in html and 'value="12500"' in html, st)
st, _, _ = mb.post(f"{page}/edit?/save", **form(part_was="4", part_stock="5", part_qty="3"))
check("web: saving it changes the stock by the difference", st == 303 and get(tube)["quantity"] == 4, (st, get(tube)["quantity"]))
st, loc, _ = mb.post(f"{page}?/delete")
check("web: deleting it goes back to the list and the stock", st == 303 and loc.endswith("/receipts") and get(tube)["quantity"] == 1, (st, loc))
amp = add("project", "Headphone amp")
member.api("POST", f"/v1/assets/{amp['id']}/bom", {"lines": [{"part_id": tube["id"], "quantity": 9}]})
check("web: the shopping list starts a receipt", f'href="{B}/new"' in mb.get(f"/w/{slug}/shopping")[2])


# --- export to PDF ------------------------------------------------------------------------------
def pdf_of(browser, rec):
    try:
        res = browser.opener.open(WEB + f"{B}/{rec}/pdf")
        return res.status, res.headers, res.read()
    except urllib.error.HTTPError as e:
        return e.code, e.headers, b""


member.api("PUT", f"{R}/{old['id']}", {"shop": "Toko Ω / St. Jaya", "bought_on": day(400), "lines": [line(res, 10, 1000)]})
st, h, body = pdf_of(mb, old["id"])
check("pdf: a member exports it, named after the day and the shop", st == 200 and body.startswith(b"%PDF-") and h["Content-Type"] == "application/pdf"
      and h["Content-Disposition"] == f'attachment; filename="receipt-{day(400)}-toko-st.-jaya.pdf"' and "no-store" in h["Cache-Control"], (st, dict(h)))
check("pdf: its photo has a page of its own", len(re.findall(rb"/Type /Page\b(?!s)", body)) == 2 and b"/DCTDecode" in body, len(body))
check("pdf: a viewer can too; the page has the button", pdf_of(vb, old["id"])[0] == 200 and f'href="{B}/{old["id"]}/pdf"' in vb.get(f"{B}/{old['id']}")[2])
check("pdf: nobody else gets it", [pdf_of(anon, old["id"])[0], outsider.api("GET", f"{R}/{old['id']}/pdf")[0], outsider.api("GET", f"/v1/workshops/{w2['slug']}/receipts/{old['id']}/pdf")[0], pdf_of(mb, 999999999)[0]] == [404, 403, 404, 404])

late = member.api("GET", f"{R}/{old['id']}")[1]["files"][0]
owner.api("DELETE", W, {"confirm_name": "Receipt Bench"})
outsider.api("DELETE", f"/v1/workshops/{w2['slug']}", {"confirm_name": "Other Bench"})
check("deleting the workshop deletes its receipts' files", gone_soon(late["url"]) and gone_soon(late["thumb_url"]))
print("all receipt checks passed")
