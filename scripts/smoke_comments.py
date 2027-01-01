#!/usr/bin/env python3
"""
End-to-end check of comments (logbook entries, repair and project
discussions) against the Go API and the web app:

  python3 scripts/smoke_comments.py

Needs auth, api, web and the infrastructure running (make smoke runs it).
"""
import os
import re
import secrets
import sys
import time

sys.path.insert(0, os.path.dirname(__file__))
from testkit import API, Browser, Member, call, check, count_mails, wait_for_mail  # noqa: E402

owner, member, outsider, spammer = Member("cowner"), Member("cmember"), Member("coutsider"), Member("cspam")
tag = secrets.token_hex(3)
st, w = owner.api("POST", "/v1/workshops", {"name": f"Comment Bench {tag}", "description": "", "visibility": "public"})
slug = w["slug"]
st, inv = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": member.email, "role": "member"})
member.api("POST", f"/v1/invitations/{inv['id']}/accept")
A = f"/v1/workshops/{slug}/assets"
st, dev = owner.api("POST", A, {"kind": "device", "name": "Braun T 1000", "first_entry": "Hum on FM, dial lamp out."})
D = f"/v1/assets/{dev['id']}"
entry = owner.api("GET", D)[1]["log"][0]
C = f"{D}/comments"

# --- who may comment -----------------------------------------------------------------------------
st, r = call("GET", API + f"{C}?entry={entry['id']}")
check("visitors read a public thread and are asked to sign in", st == 200 and r["can_comment"] is False and r.get("comment_hint") == "sign_in", r)
st, r = call("POST", API + C, {"entry_id": entry["id"], "body": "Hello"})
check("visitors cannot comment", st in (401, 403), st)
st, c1 = outsider.api("POST", C, {"entry_id": entry["id"], "body": "Check the filter caps on the B+ rail too, @" + member.handle})
check("anyone signed in comments in a public workshop", st == 201 and c1.get("id"), (st, c1))
st, r = owner.api("POST", C, {"entry_id": entry["id"], "body": "   "})
check("an empty comment is refused", st == 400, st)

# --- replies: two levels ------------------------------------------------------------------------
st, r1 = owner.api("POST", C, {"entry_id": entry["id"], "parent_id": c1["id"], "body": "Good call, the 47uF was dry."})
st2, r2 = member.api("POST", C, {"entry_id": entry["id"], "parent_id": r1["id"], "body": "Same on mine last year."})
st3, c2 = member.api("POST", C, {"entry_id": entry["id"], "body": "Is the hum 50 or 100 Hz?"})
st, th = call("GET", API + f"{C}?entry={entry['id']}")
top = th["comments"]
first = next(x for x in top if x["id"] == c1["id"])
check("a reply to a reply goes under the same comment (two levels)", [x["id"] for x in first.get("replies", [])] == [r1["id"], r2["id"]] and all(not x.get("replies") for x in first["replies"]), first)
check("the entry's author is marked as the author", first["replies"][0]["author"].get("badge") == "author", first["replies"][0])
check("workshop people show their role", next(x for x in top if x["id"] == c2["id"])["author"].get("badge") == "member", top)
check("the thread counts every visible comment", th["total"] == 4, th["total"])
st, r = owner.api("POST", C, {"entry_id": entry["id"], "parent_id": 999999999, "body": "x"})
check("a reply must belong to the thread", st == 400, st)

# --- likes, helped, pin, order --------------------------------------------------------------------
for m in (owner, member):
    m.api("POST", f"/v1/comments/{c2['id']}/like")
st, r = outsider.api("POST", f"/v1/comments/{c2['id']}/like")
outsider.api("DELETE", f"/v1/comments/{c2['id']}/like")
st, th = owner.api("GET", f"{C}?entry={entry['id']}")
check("likes count and say whether you liked it", next(x for x in th["comments"] if x["id"] == c2["id"])["likes"] == 2, th["comments"])
check("Top puts the most liked first", th["comments"][0]["id"] == c2["id"], [x["id"] for x in th["comments"]])
st, r = member.api("POST", f"/v1/comments/{c1['id']}/helped")
check("only the entry's author (or an admin) marks what helped", st == 403, st)
st, r = owner.api("POST", f"/v1/comments/{c1['id']}/helped")
st2, th = call("GET", API + f"{C}?entry={entry['id']}")
check("helped comes before likes in Top", st == 204 and th["comments"][0]["id"] == c1["id"] and th["comments"][0]["helped"], [x["id"] for x in th["comments"]])
st, r = member.api("POST", f"/v1/comments/{c2['id']}/pin")
check("members cannot pin", st == 403, st)
st, r = owner.api("POST", f"/v1/comments/{r1['id']}/pin")
check("a reply cannot be pinned", st == 403, st)
owner.api("POST", f"/v1/comments/{c2['id']}/pin")
st, th = call("GET", API + f"{C}?entry={entry['id']}&sort=new")
check("the pinned comment comes first, also in Newest", th["comments"][0]["id"] == c2["id"] and th["comments"][0]["pinned"], [x["id"] for x in th["comments"]])
owner.api("POST", f"/v1/comments/{c1['id']}/pin")
st, th = call("GET", API + f"{C}?entry={entry['id']}")
check("one pinned comment per thread", sum(1 for x in th["comments"] if x.get("pinned")) == 1 and th["comments"][0]["id"] == c1["id"], [(x["id"], x.get("pinned")) for x in th["comments"]])

# --- entries in lists: counts, likes, the comment to show -----------------------------------------
outsider.api("POST", f"{D}/log/{entry['id']}/like")
st, log = outsider.api("GET", f"{D}/log")
e0 = next(x for x in log["entries"] if x["id"] == entry["id"])
check("an entry in a list has its comments, likes and the top comment", e0["comments"] == 4 and e0["likes"] == 1 and e0.get("liked") and e0["top_comment"]["id"] == c1["id"], e0)
st, one = call("GET", API + f"{D}/log/{entry['id']}")
check("an entry opens on its own, with its thread", st == 200 and one["entry"]["id"] == entry["id"] and one["thread"]["total"] == 4, st)

# --- editing, deleting, hiding, reporting --------------------------------------------------------
st, r = member.api("PATCH", f"/v1/comments/{c1['id']}", {"body": "changed"})
check("nobody else edits a comment", st == 403, st)
st, r = member.api("PATCH", f"/v1/comments/{c2['id']}", {"body": "Is the hum 50 or 100 Hz? (scope it)"})
st2, th = call("GET", API + f"{C}?entry={entry['id']}")
x = next(y for y in th["comments"] if y["id"] == c2["id"])
check("its author edits a comment, marked as edited", st == 204 and x["body"].endswith("(scope it)") and x["edited"], x)
st, r = outsider.api("DELETE", f"/v1/comments/{c1['id']}")
st2, th = call("GET", API + f"{C}?entry={entry['id']}")
x = next((y for y in th["comments"] if y["id"] == c1["id"]), None)
check("deleted with replies, it stays as removed and keeps them", st == 204 and x and x["removed"] and x["body"] == "" and len(x["replies"]) == 2, x)
st, r = member.api("DELETE", f"/v1/comments/{r2['id']}")
st2, th = call("GET", API + f"{C}?entry={entry['id']}")
check("deleted without replies, it is gone", st == 204 and not any(y["id"] == r2["id"] for t in th["comments"] for y in t.get("replies", [])), th["comments"])
st, r = member.api("POST", f"/v1/comments/{c2['id']}/hide")
check("members cannot hide comments", st == 403, st)
st, r = owner.api("POST", f"/v1/comments/{c2['id']}/hide")
st2, pub = call("GET", API + f"{C}?entry={entry['id']}")
st3, mod = owner.api("GET", f"{C}?entry={entry['id']}")
check("a hidden comment is gone for others (no replies under it)", not any(y["id"] == c2["id"] for y in pub["comments"]), pub["comments"])
check("...and shown, marked hidden, to the workshop's admins", any(y["id"] == c2["id"] and y.get("hidden") and y["body"] for y in mod["comments"]), mod["comments"])
owner.api("DELETE", f"/v1/comments/{c2['id']}/hide")
st, r = outsider.api("POST", f"/v1/comments/{r1['id']}/report", {"reason": "test report"})
st2, r = outsider.api("POST", f"/v1/comments/{r1['id']}/report", {"reason": "again"})
check("anyone signed in reports a comment to staff (once)", st == 204 and st2 == 204, (st, st2))

# --- notifications ------------------------------------------------------------------------------
def kinds(m):
    return [n["kind"] for n in m.api("GET", "/v1/notifications?filter=all")[1]["notifications"]]
check("the entry's author hears about comments", "comment.on_entry" in kinds(owner), kinds(owner))
check("people hear about replies to their comments", "comment.reply" in kinds(outsider), kinds(outsider))
check("@mentioned people hear about it", "comment.mention" in kinds(member), kinds(member))
check("the commenter hears that a comment helped", "comment.helped" in kinds(outsider), kinds(outsider))
note = next(n for n in outsider.api("GET", "/v1/notifications?filter=all")[1]["notifications"] if n["kind"] == "comment.reply")
check("a comment notification links to the comment on its entry's page", re.search(rf"^/w/{slug}/repairs/{dev['id']}/log/{entry['id']}#comment-\d+$", note["url"]) is not None, note["url"])

# --- threads you joined, muting, one email per 15 minutes ---------------------------------------
joiner = Member("cjoin")
joiner.api("POST", C, {"entry_id": entry["id"], "parent_id": c1["id"], "body": "Following this one."})
before = count_mails(joiner.email)
owner.api("POST", C, {"entry_id": entry["id"], "parent_id": c1["id"], "body": "Recapped, hum is gone."})
check("people who wrote in a thread hear about new replies in it", "comment.thread" in kinds(joiner), kinds(joiner))
wait_for_mail(joiner.email, before)
owner.api("POST", C, {"entry_id": entry["id"], "parent_id": c1["id"], "body": "And the dial lamp is back."})
time.sleep(2)
check("...by email once, then not again within 15 minutes (a digest comes later)", count_mails(joiner.email) == before + 1, count_mails(joiner.email) - before)
st, r = joiner.api("PUT", f"{D}/mute?entry={entry['id']}")
st2, th = joiner.api("GET", f"{C}?entry={entry['id']}")
check("anyone can mute a conversation for themselves", st == 204 and th.get("muted") is True, (st, th.get("muted")))
joiner.api("POST", "/v1/notifications/read-all")
unread = lambda: [n["kind"] for n in joiner.api("GET", "/v1/notifications")[1]["notifications"]]
member.api("POST", C, {"entry_id": entry["id"], "parent_id": c1["id"], "body": "Nice work."})
check("...then gets no notifications from it", unread() == [], unread())
member.api("POST", C, {"entry_id": entry["id"], "parent_id": c1["id"], "body": "@" + joiner.handle + " what did you use?"})
check("...except when @mentioned", unread() == ["comment.mention"], unread())
st, r = joiner.api("DELETE", f"{D}/mute?entry={entry['id']}")
check("...and can unmute it", st == 204 and not joiner.api("GET", f"{C}?entry={entry['id']}")[1].get("muted"), st)

# --- photos in comments ----------------------------------------------------------------------
st, r = joiner.api("POST", f"{C}/photos/upload", {"content_type": "image/png", "size": 1000})
check("new accounts add photos to comments from their second day", st == 403 and r.get("error") == "too_new", (st, r))
st, r = joiner.api("POST", C, {"entry_id": entry["id"], "body": "x", "photo_keys": ["k"] * 5})
check("a comment has at most 4 photos", st == 400, (st, r))

# --- the discussion of a repair or project ---------------------------------------------------
st, d1 = outsider.api("POST", C, {"body": "Do you have the schematic for this one?"})
st2, th = call("GET", API + C)
check("a repair has a discussion of its own (no entry)", st == 201 and [x["id"] for x in th["comments"]] == [d1["id"]], th)
check("...counted on the item", call("GET", API + D)[1].get("discussion") == 1, call("GET", API + D)[1].get("discussion"))
check("...and its owner hears about it", "comment.on_item" in kinds(owner), kinds(owner))
st, tool = owner.api("POST", A, {"kind": "tool", "name": "Fluke 87V"})
st, r = owner.api("POST", f"/v1/assets/{tool['id']}/comments", {"body": "x"})
check("tools have no discussion", st == 400, st)

# --- private workshops: only their people ----------------------------------------------------
st, pw = owner.api("POST", "/v1/workshops", {"name": f"Private Bench {tag}", "description": "", "visibility": "private"})
st, pdev = owner.api("POST", f"/v1/workshops/{pw['slug']}/assets", {"kind": "device", "name": "Secret radio"})
st, r = outsider.api("POST", f"/v1/assets/{pdev['id']}/comments", {"body": "Let me in"})
check("outsiders cannot comment in a private workshop", st == 404, st)

# --- too many comments at once ----------------------------------------------------------------
codes = [spammer.api("POST", C, {"body": f"Spam {i}"})[0] for i in range(6)]
check("a new account can post 5 comments in its first hour, then waits", codes[:5] == [201] * 5 and codes[5] == 429, codes)

# --- the Feed: a workshop's timeline, and everyone's ----------------------------------------
st, feed = call("GET", API + f"/v1/workshops/{slug}/feed")
types = [i["type"] for i in feed["items"]]
check("a workshop's feed shows logbook entries, comments and items", st == 200 and {"entry", "comment", "item"} <= set(types), types)
started = [i for i in feed["items"] if i["type"] == "entry" and i.get("first")]
check("...the entry an item was started with is marked as its start", any(i["asset"]["id"] == dev["id"] for i in started), started)
check("...comments in a row on one conversation are shown once, counted", any(i["type"] == "comment" and i["comment"]["count"] > 1 for i in feed["items"]), [(i["type"], (i.get("comment") or {}).get("count")) for i in feed["items"]])
st, only = call("GET", API + f"/v1/workshops/{slug}/feed?show=comment")
check("...filtered to discussions", st == 200 and only["items"] and all(i["type"] == "comment" for i in only["items"]), [i["type"] for i in only["items"]])
owner.api("POST", f"/v1/comments/{c2['id']}/hide")
st, feed2 = call("GET", API + f"/v1/workshops/{slug}/feed?show=comment")
check("...hidden comments leave it", not any(i["comment"]["id"] == c2["id"] for i in feed2["items"]), [i["comment"]["id"] for i in feed2["items"]])
owner.api("DELETE", f"/v1/comments/{c2['id']}/hide")
st, everyone = call("GET", API + "/v1/feed")
check("everyone's feed shows public workshops", st == 200 and any(i["workshop"]["slug"] == slug for i in everyone["items"]), st)
check("...never private ones", not any(i["workshop"]["slug"] == pw["slug"] for i in everyone["items"]), st)
st, r = call("GET", API + f"/v1/workshops/{pw['slug']}/feed")
check("a private workshop's feed is for its people", st == 404, st)

# --- help wanted: threads in the discussion, the Needs help list -------------------------------
asker = Member("chelp")
st, inv2 = owner.api("POST", f"/v1/workshops/{slug}/invitations", {"email": asker.email, "role": "member"})
asker.api("POST", f"/v1/invitations/{inv2['id']}/accept")
H = f"{D}/help"
st, r = outsider.api("POST", H, {"note": "Let me ask"})
check("only the item's people ask for help", st == 403, st)
st, r = asker.api("POST", H, {"note": "  "})
check("asking for help says what is stuck", st == 400, st)
st, r = owner.api("POST", f"/v1/assets/{tool['id']}/help", {"note": "x"})
check("tools do not ask for help", st == 400, st)

before_member = len([n for n in member.api("GET", "/v1/notifications?filter=all")[1]["notifications"] if n["kind"] == "help.asked"])
st, ha = asker.api("POST", H, {"note": "Hum is back after recapping. B+ ripple 2 V p-p."})
check("a repair asks for help with one problem", st == 201 and ha.get("id"), (st, ha))
helps = lambda m: [n for n in m.api("GET", "/v1/notifications?filter=all")[1]["notifications"] if n["kind"] == "help.asked"]
check("the workshop's people hear that it asks for help", len(helps(member)) == before_member + 1 and "Hum is back" in helps(member)[0]["text"], helps(member))
check("...and so do people who commented on it", helps(outsider) and helps(outsider)[0]["url"] == f"/w/{slug}/repairs/{dev['id']}", helps(outsider))
check("...never who asked", helps(asker) == [], helps(asker))
item = call("GET", API + D)[1]
open_ = item.get("help_open", [])
check("...it is a thread in the discussion, first while open", len(open_) == 1 and open_[0]["comment_id"]
      and call("GET", API + C)[1]["comments"][0]["id"] == open_[0]["comment_id"]
      and call("GET", API + C)[1]["comments"][0]["help"]["state"] == "open", open_)
a_comment = open_[0]["comment_id"]
st, r = asker.api("PATCH", f"/v1/help/{ha['id']}", {"note": "Hum is back after recapping. B+ ripple 2 V p-p. Scope shots below."})
first = call("GET", API + C)[1]["comments"][0]
check("changing what is asked changes its thread too, and tells nobody again", st == 204 and first["body"].endswith("Scope shots below.") and len(helps(member)) == before_member + 1, (st, first["body"]))
st, ans = outsider.api("POST", C, {"parent_id": a_comment, "body": "Check the 47 µF after the rectifier, and its ground return."})
st, lst = call("GET", API + "/v1/help")
mine = [i for i in lst["items"] if i["id"] == dev["id"]]
check("...on the Needs help list for everyone, answers are its replies", mine and mine[0]["workshop"]["slug"] == slug and mine[0]["answers"] == 1 and mine[0]["help"]["comment_id"] == a_comment, mine)
st, r = call("GET", API + "/v1/help?kind=project")
check("...filtered by kind", not any(i["id"] == dev["id"] for i in r["items"]), st)
feed3 = call("GET", API + f"/v1/workshops/{slug}/feed")[1]["items"]
check("...in the Feed as asking for help (not again as a comment)", any(i["type"] == "help" and i["help"].get("comment_id") == a_comment for i in feed3)
      and not any(i["type"] == "comment" and i["comment"]["id"] == a_comment for i in feed3), [i["type"] for i in feed3])

st, hb = asker.api("POST", H, {"note": "Dial lamp flickers."})
st, hc = asker.api("POST", H, {"note": "Tuning eye stays dark."})
st, r = asker.api("POST", H, {"note": "A fourth one"})
check("up to 3 open at once (separate problems, separate threads)", hb.get("id") and hc.get("id") and st == 409, st)
st, ws = owner.api("GET", f"/v1/workshops/{slug}/assets?kind=device")
check("...the workshop's list says how many", any(a["id"] == dev["id"] and a.get("help_count") == 3 for a in ws["assets"]), st)

st, pdev2 = owner.api("POST", f"/v1/workshops/{pw['slug']}/assets", {"kind": "device", "name": "Private stuck radio"})
owner.api("POST", f"/v1/assets/{pdev2['id']}/help", {"note": "secret"})
check("private workshops stay off the list for others", not any(i["id"] == pdev2["id"] for i in call("GET", API + "/v1/help")[1]["items"]), st)
check("...but their people see them", any(i["id"] == pdev2["id"] for i in owner.api("GET", "/v1/help")[1]["items"]), st)

st, r = asker.api("DELETE", f"/v1/help/{hb['id']}?outcome=withdrawn")
states = {x["id"]: x.get("help", {}).get("state") for x in call("GET", API + C)[1]["comments"]}
check("no longer needed: off the list, its thread stays marked", st == 204 and len(call("GET", API + D)[1].get("help_open", [])) == 2 and "withdrawn" in states.values(), states)

st, r = owner.api("POST", f"/v1/comments/{ans['id']}/helped")
item = call("GET", API + D)[1]
thread_a = next(x for x in call("GET", API + C)[1]["comments"] if x["id"] == a_comment)
check("marking the reply that helped solves that request (only that one)", st == 200 and r.get("help_solved") is True
      and [h["id"] for h in item.get("help_open", [])] == [hc["id"]] and thread_a["help"]["state"] == "solved", (st, r, item.get("help_open")))
st, sl = call("GET", API + "/v1/help?show=solved")
mine = [i for i in sl["items"] if i["request_id"] == ha["id"]]
check("...on the Solved list, with the answer and who wrote it", mine and mine[0].get("solved_at") and mine[0]["helped"]["comment_id"] == ans["id"] and mine[0]["helped"]["by"], mine)
fs = [i for i in call("GET", API + f"/v1/workshops/{slug}/feed")[1]["items"] if i["type"] == "solved" and i["asset"]["id"] == dev["id"]]
check("...and in the Feed: solved, with help from whom", fs and fs[0]["helped"]["comment_id"] == ans["id"], fs)
st, r = owner.api("POST", f"/v1/comments/{d1['id']}/helped")
check("a comment outside help threads is just marked", st == 204, st)
c_comment = next(h["comment_id"] for h in call("GET", API + D)[1]["help_open"] if h["id"] == hc["id"])
st, r = asker.api("DELETE", f"/v1/comments/{c_comment}")
check("deleting a help thread's first comment takes the request back", st == 204 and not call("GET", API + D)[1].get("help_open"), st)

# --- reputation: what people did, on their profile --------------------------------------------
prof = lambda m, viewer=None: (viewer.api("GET", f"/v1/profiles/{m.handle}") if viewer else call("GET", API + f"/v1/profiles/{m.handle}"))[1]
po = prof(outsider)
check("a profile counts answers that helped, and the problems they solved", po["stats"]["helped"] >= 2 and po["stats"]["help_solved"] == 1, po["stats"])
check("...and earns badges from it", any(b["track"] == "helper" and b["name"] == "Helpful" for b in po["badges"]), po["badges"])
check("...the next badge only on one's own profile", "next" not in po and prof(outsider, outsider).get("next"), po.get("next"))
owner.api("POST", f"{D}/log", {"body": "Works again, all bands.", "status": "done"})
check("a repair done counts once it is recorded as fixed", prof(owner)["stats"]["repairs_done"] == 0, prof(owner)["stats"])
owner.api("PUT", f"{D}/outcome", {"outcome": "fixed", "symptom": "Dead on two bands", "fix": "Band switch cleaned"})
pw_owner = prof(owner)
check("repairs fixed count, with the First fix badge", pw_owner["stats"]["repairs_done"] >= 1 and any(b["name"] == "First fix" for b in pw_owner["badges"]), pw_owner["stats"])
owner.api("POST", f"/v1/assets/{pdev2['id']}/log", {"body": "Fixed it.", "status": "done", "outcome": "fixed"})
check("private workshops' work counts only for their people", prof(owner)["stats"]["repairs_done"] == pw_owner["stats"]["repairs_done"]
      and prof(owner, owner)["stats"]["repairs_done"] == pw_owner["stats"]["repairs_done"] + 1, (prof(owner)["stats"], prof(owner, owner)["stats"]))
th = call("GET", API + C)[1]
helped_marks = [x["author"].get("helped") for x in th["comments"] + [r for t in th["comments"] for r in t.get("replies", [])] if x.get("author") and x["author"]["handle"] == outsider.handle]
check("comments say how often their author helped", helped_marks and all(n and n >= 2 for n in helped_marks), helped_marks)

# --- web: the entry's page, the discussion tab, no JavaScript ---------------------------------
anon, ob = Browser(), Browser()
ob.login(outsider)
EP = f"/w/{slug}/repairs/{dev['id']}/log/{entry['id']}"
st, _, html = anon.get(EP)
check("web: an entry has a page of its own, with its comments, for visitors too", st == 200 and "Hum on FM, dial lamp out." in html and "Good call, the 47uF was dry." in html and "Log in to comment" in html, st)
st, loc, _ = ob.post(f"{EP}?/comment", asset_id=str(dev["id"]), entry_id=str(entry["id"]), body="Posted from the page without JavaScript.")
st2, _, html = ob.get(EP)
check("web: commenting from the page works without JavaScript", st in (200, 303) and "Posted from the page without JavaScript." in html, (st, loc))
st, _, html = anon.get(f"/w/{slug}/repairs/{dev['id']}?tab=discussion")
check("web: a repair's Discussion tab shows its comments", st == 200 and "Do you have the schematic for this one?" in html, st)

st, _, _ = ob.post(f"/w/{slug}/logbook?/likeEntry", asset_id=str(dev["id"]), entry_id=str(entry["id"]), on="0")
st2, _, _ = ob.post(f"/w/{slug}/logbook?/comment", asset_id=str(dev["id"]), entry_id=str(entry["id"]), body="From the logbook list.")
check("web: the Logbook page takes likes and comments itself (no going to the entry's page)", st == 200 and st2 == 200, (st, st2))
check("...the comment is on the entry", any(x["body"] == "From the logbook list." for x in call("GET", API + f"{C}?entry={entry['id']}")[1]["comments"]), st2)
st, _, js = anon.get(f"/w/{slug}/repairs/{dev['id']}/log/{entry['id']}/thread")
check("web: an entry's comments come as JSON for the list", st == 200 and '"comments"' in js, st)

print("all comment checks passed")
