#!/usr/bin/env python3
"""
Following: an item, a workshop, a model and a person; what is new there as one
line per follow under the bell, at most one email a day, and a feed of its
own; never what one may not look at.
  python3 scripts/smoke_follows.py      (API_DEBUG: followers are told at once)
"""

import os
import re
import sys
import time
from urllib.parse import quote

sys.path.insert(0, os.path.dirname(__file__))
from testkit import Browser, Member, call, check, API, count_mails, wait_for_mail  # noqa: E402

maker, fan, other = Member("fmaker"), Member("ffan"), Member("fother")
name = lambda m: "@" + m.api("GET", "/v1/me")[1]["handle"]
handle = lambda m: name(m)[1:]
st, w = maker.api("POST", "/v1/workshops", {"name": "Follow Bench", "description": "", "visibility": "public"})
slug = w["slug"]
W = f"/v1/workshops/{slug}"
tag = str(int(time.time()))[-7:]  # a model of this run alone
add = lambda kind, name, who=maker, at=W, **k: who.api("POST", f"{at}/assets", {"kind": kind, "name": name, **k})[1]
radio = add("device", "Kitchen radio", brand="Fidelio", model=f"B{tag}")
part = add("part", "EL84", quantity=1)
R = f"/v1/assets/{radio['id']}"
log = lambda item, **k: maker.api("POST", f"/v1/assets/{item['id']}/log", {"body": "Done.", **k})[1]
settled = lambda: time.sleep(3.2)
settled()  # what happened so far is nobody's news


def news(who=fan, every=False):
    """Its lines about what is followed."""
    st, r = who.api("GET", "/v1/notifications?filter=" + ("all" if every else "unread"))
    return [n for n in r["notifications"] if n["kind"] == "follow.news"]


def until(f, want=lambda x: x, seconds=12):
    end = time.time() + seconds
    while True:
        got = f()
        if want(got) or time.time() > end:
            return got
        time.sleep(0.4)


# --- an item -------------------------------------------------------------------------------------
st, a = call("GET", API + R)
check("everyone sees how many follow it", st == 200 and a["follow"] == {"followers": 0}, a.get("follow"))
st, f = fan.api("POST", f"{R}/follow")
check("following an item", st == 200 and f["followers"] == 1 and f["id"] and f["notify"] is True, (st, f))
st, again = fan.api("POST", f"{R}/follow")
check("...twice is once", st == 200 and again == f, (st, again))
check("...its page says so, to this person only", fan.api("GET", R)[1]["follow"] == f and other.api("GET", R)[1]["follow"] == {"followers": 1})
check("signed out, or a part: no", call("POST", API + f"{R}/follow")[0] == 401 and maker.api("POST", f"/v1/assets/{part['id']}/follow")[0] == 400)
told = lambda kind, who=maker: [n for n in who.api("GET", "/v1/notifications?filter=unread")[1]["notifications"] if n["kind"] == kind]
check("its maker is told", [n["text"] for n in told("follow.item")] == [f"{name(fan)} follows Kitchen radio."], told("follow.item"))

e = log(radio, title="Power supply")
got = until(news)
check("a new entry: one line, to the entry", len(got) == 1 and got[0]["text"] == f"{name(maker)} added “Power supply” to the logbook of Kitchen radio." and got[0]["url"] == f"/w/{slug}/repairs/{radio['id']}/log/{e['id']}", got)
for n in range(3):
    log(radio)
got = until(news, lambda x: x and x[0]["text"].startswith("4 "))
check("more of them: still one line", len(got) == 1 and got[0]["text"] == f"4 updates on Kitchen radio, the latest by {name(maker)}." and got[0]["url"] == f"/w/{slug}/repairs/{radio['id']}", got)
check("...one on the bell", fan.api("GET", "/v1/notifications/count")[1]["unread_count"] == 1)
check("the maker has no news of their own doing", not news(maker))

before = count_mails(fan.email, "Kitchen radio")
st, r = fan.api("POST", "/v1/me/digest?what=follows")
body = wait_for_mail(fan.email, before, "Kitchen radio").get("Text", "")
check("the day's email: what is new, and how to choose", st == 200 and r["sent"] and "4 updates on Kitchen radio" in body and "/following" in body and "/settings/notifications" in body, body)
st, s = fan.api("GET", "/v1/notification-settings")
check("...it can be turned off", any(x["kind"] == "follow.news" and x["email_enabled"] and not x["email_locked"] for x in s["settings"])
      and fan.api("PUT", "/v1/notification-settings", {"email": {"follow.news": False}})[0] == 200)

fan.api("GET", R)
check("looking at the item is having seen it", not news() and len(news(every=True)) == 1)

# --- what is taken back, and off ---------------------------------------------------------------------
gone = log(radio, body="By mistake.")
maker.api("DELETE", f"{R}/log/{gone['id']}")
settled()
check("an entry taken back at once: nothing", not news(), news())
st, _ = fan.api("PATCH", f"/v1/follows/{f['id']}", {"notify": False})
log(radio)
settled()
check("notifications off: none, still followed", st == 204 and not news() and fan.api("GET", R)[1]["follow"] == {"followers": 1, "id": f["id"]}, news())
fan.api("PATCH", f"/v1/follows/{f['id']}", {"notify": True})
check("only one's own follows", other.api("PATCH", f"/v1/follows/{f['id']}", {"notify": False})[0] == 404 and other.api("DELETE", f"/v1/follows/{f['id']}")[0] == 404)

# --- a workshop, a model, a person; the closest one tells ------------------------------------------------
st, fw = fan.api("POST", f"{W}/follow")
st, fm = fan.api("POST", f"/v1/models/Fidelio/b{tag}/follow")
st2, fp = fan.api("POST", f"/v1/profiles/{handle(maker)}/follow")
check("a workshop, a model and a person too", fw["followers"] == fm["followers"] == fp["followers"] == 1 and (st, st2) == (200, 200), (fw, fm, fp))
check("not oneself, nor what is not there", maker.api("POST", f"/v1/profiles/{handle(maker)}/follow")[0] == 400 and fan.api("POST", "/v1/profiles/nobody-here-x/follow")[0] == 404
      and fan.api("POST", "/v1/models/no/such/follow")[0] == 404 and fan.api("POST", f"/v1/models/fidelio/b{tag}/follow?field=vehicle")[0] == 404)
check("who is followed hears it", [n["text"] for n in told("follow.you")] == [f"{name(fan)} follows you."] and [n["text"] for n in told("follow.workshop")] == [f"{name(fan)} follows Follow Bench."], told("follow.you"))
log(radio)
got = until(news)
check("one thing that happened is told once, by the closest follow", len(got) == 1 and "the logbook of Kitchen radio." in got[0]["text"], got)
fan.api("GET", R)

clock = add("project", "Nixie clock")
got = until(news)
check("something new in the workshop, by the person followed", [n["text"] for n in got] == [f"{name(maker)} started Nixie clock at Follow Bench."], got)
fan.api("GET", f"/v1/profiles/{handle(maker)}")
check("...read on their page", not news())

st, w2 = other.api("POST", "/v1/workshops", {"name": "Second Bench", "description": "", "visibility": "public"})
twin = add("device", "Twin", who=other, at=f"/v1/workshops/{w2['slug']}", brand="FIDELIO", model=f"B-{tag}")
got = until(news)
check("another one of the model, elsewhere", [(n["text"], n["url"]) for n in got] == [(f"{name(other)} started Twin at Second Bench.", f"/w/{w2['slug']}/repairs/{twin['id']}")], got)
fan.api("GET", f"/v1/models/fidelio/b{tag}")
check("...read on the model's page", not news())
st, h = maker.api("POST", f"{R}/help", {"note": "Hum with the volume down"})
got = until(news)
check("a cry for help", len(got) == 1 and got[0]["text"] == f"{name(maker)} asked for help with Kitchen radio.", got)
fan.api("GET", R)

# --- the list and the feed ------------------------------------------------------------------------------------
st, l = fan.api("GET", "/v1/follows")
sum_ = fan.api("GET", f"/v1/models/fidelio/b{tag}")[1]
check("all one follows, the latest first", [(x["of"], x["name"]) for x in l["follows"]] == [("person", name(maker)), ("model", sum_["brand"] + " " + sum_["model"]), ("workshop", "Follow Bench"), ("item", "Kitchen radio")]
      and sum_["brand"] == "Fidelio", l)
check("...counted, and one kind at a time", l["counts"] == {"item": 1, "workshop": 1, "model": 1, "person": 1} and [x["of"] for x in fan.api("GET", "/v1/follows?of=model")[1]["follows"]] == ["model"])
st, feed = fan.api("GET", "/v1/feed?following=1")
names = {x["workshop"]["slug"] for x in feed["items"]}
check("a feed of that alone", names == {slug, w2["slug"]}, names)
st, feed = other.api("GET", "/v1/feed?following=1")
check("...empty when one follows nothing", feed["items"] == [], feed["items"][:1])

# --- not what one may not look at --------------------------------------------------------------------------------
maker.api("PATCH", W, {"visibility": "private"})
log(radio, title="Secret")
settled()
check("a workshop gone private: no news of it", not news(), news())
seen = {x["of"]: x for x in fan.api("GET", "/v1/follows")[1]["follows"]}
check("...in the list without its name", seen["item"] == {k: seen["item"][k] for k in ("id", "of", "field", "notify", "created_at", "seen")} and seen["workshop"]["seen"] is False and "name" not in seen["workshop"], seen)
check("...and nobody new follows it", other.api("POST", f"{R}/follow")[0] == 404 and other.api("POST", f"{W}/follow")[0] == 404)
maker.api("PATCH", W, {"visibility": "public"})

# --- stopping -------------------------------------------------------------------------------------------------------
maker.api("POST", "/v1/notifications/read-all")
for x in list(seen.values()):
    assert fan.api("DELETE", f"/v1/follows/{x['id']}")[0] == 204
check("nothing followed any more", fan.api("GET", "/v1/follows")[1]["follows"] == [] and fan.api("GET", R)[1]["follow"] == {"followers": 0})
log(radio)
settled()
check("...and no news", not news(), news())
fan.api("POST", f"{R}/follow")
check("following again does not tell the maker again", not told("follow.item"), told("follow.item"))
other.api("POST", f"{R}/follow")
check("...someone else does; taken back unseen, it is gone", len(told("follow.item")) == 1 and other.api("DELETE", f"/v1/follows/{other.api('GET', R)[1]['follow']['id']}")[0] == 204 and not told("follow.item"))

# --- on the site ------------------------------------------------------------------------------------------------------
I, M, U = f"/w/{slug}/repairs/{radio['id']}", f"/models/fidelio/b{tag}", f"/u/{handle(maker)}"
b, mine, anon = Browser(), Browser(), Browser()
b.login(other), mine.login(maker)
check("signed out: to Log in and back", f'href="/login?next={quote(I, safe="")}"' in anon.get(I)[2] and anon.get("/following")[:2] == (303, "/login?next=%2Ffollowing")
      and anon.post("/following?/follow", of="item", key=radio["id"], back=I)[:2] == (303, f"/login?next={quote(I, safe='')}"))
check("its owner, alone there: the count, no button", "Follow this repair" not in mine.get(I)[2] and "follower</span>" in re.sub(r"<!--.*?-->", "", mine.get(I)[2]))
ok = [b.post("/following?/follow", back=I, **t)[:2] == (303, I) for t in (dict(of="item", key=radio["id"]), dict(of="workshop", key=slug), dict(of="person", key=handle(maker)), dict(of="model", brand="fidelio", model=f"b{tag}", field="electronics"))]
page = b.get(I)[2]
check("following from a page, and back to it", all(ok) and "You follow it now." in page and "Follow this repair" not in page, ok)
st, _, page = b.get("/following")
text = re.sub(r"\s+", " ", re.sub(r"<[^>]+>", "", re.sub(r"<!--.*?-->", "", page)))
check("all of it on one page", st == 200 and all(f'href="{x}"' in page for x in (I, f"/w/{slug}", M, U)) and "Repair · Follow Bench" in text and "Device model · 2 items" in text, text[-900:])
only = b.get("/following?of=model")[2]
check("...or one kind", f'href="{M}"' in only and f'href="{I}"' not in only)
fid = other.api("GET", R)[1]["follow"]["id"]
check("notifications off and on", b.post("/following?/notify", id=fid, on="0", back="/following?of=item")[:2] == (303, "/following?of=item") and "Notifications off</button>" in re.sub(r"<!--.*?-->", "", b.get("/following?of=item")[2]))
check("...never off the site", b.post("/following?/notify", id=fid, on="1", back="//elsewhere.example")[:2] == (303, "/"))
check("the home page: everyone, or what one follows", 'href="/?following=1"' in b.get("/")[2] and "Follow Bench" in b.get("/?following=1")[2] and "following=1" not in anon.get("/")[2])
b.post("/following?/unfollow", id=fid, back=I)
page = b.get(I)[2]
check("stopping", "You no longer follow it." in page and "Follow this repair" in page)
