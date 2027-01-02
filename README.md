# a09f

The logbook for things worth fixing: a platform for people who repair and
restore electronics, and vehicles such as cars and motorcycles. Restoration log
books, a feed, workshops (repairs, projects, tools, parts, provenance), help
from others and private messages. The two fields are kept apart everywhere, see
[below](#electronics-and-vehicles-are-kept-apart).

## Architecture

```
Browser ──► SvelteKit (Cloudflare Workers, full SSR)
               │  hooks.server.ts: httpOnly cookies -> JWT
               │
               │  Cloudflare Tunnel (prod) / localhost (dev)
       ┌───────┴──────────────┐
       ▼                      ▼
 services/auth           services/api
 Django + allauth        Go + Gin
 (headless, "app")       /v1 JSON API
 issues RS256 JWTs       verifies JWTs with the public key
 Django Admin            feed, log books, assets, groups...
       │                      │
       └──► PostgreSQL ◄──────┘        S3 (SeaweedFS dev, R2 prod)
           schema auth  schema app
```

| Path | What | Port (dev) |
|---|---|---|
| `apps/web` | SvelteKit 3 + shadcn-svelte, `adapter-cloudflare` | 5173 |
| `services/auth` | Django 6 + django-allauth (password, email codes, Google), JWT issuer, admin | 8180 |
| `services/api` | Go + Gin + pgx + sqlc + goose | 8080 |
| `deploy/` | Docker Compose (Postgres, SeaweedFS, Mailpit, cloudflared) | 5433, 8333, 8025 |
| `scripts/` | End-to-end smoke tests | |

### Rules that keep the split healthy

- **Schemas are owned, not shared.** Django writes only `auth`, Go writes only
  `app`. `app.profiles.user_id` is the Django user id, with no cross-schema FK.
  Django Admin may read/update `app` tables for moderation.
- **Business rules live in Go.** SvelteKit is one client of `/v1`; the Flutter
  app will be another. Keep `load()` and form actions thin.
- **Go never calls Django on the request path.** It verifies RS256 tokens
  locally (`iss`, `aud`, `exp`, `token_use=access`).
- **Browsers never hold tokens.** Access/refresh tokens live in httpOnly
  cookies set by the SvelteKit server. Only the SvelteKit server may call
  `/_allauth/*` (shared `X-A09f-Internal` secret).
- **Refresh tokens are not rotated**, on purpose: overlapping SSR requests would
  otherwise race and log members out. Logout or revoking the session kills the
  refresh token. See `HEADLESS_JWT_ROTATE_REFRESH_TOKEN` in
  `services/auth/config/settings.py`.

## Member sign-in

| Page | Flow |
|---|---|
| `/signup` | email -> verification code -> `/signup/password` -> home |
| `/login` | email + password (main way in), or Google |
| `/login/code` | one-time code by email, for when the password is forgotten or not set |
| `/reset-password` | email -> code -> new password -> logged in |

Password rules are deliberately friendly: **at least 8 characters with a
letter and a number; symbols optional**. Common passwords and ones close to
the email are refused (`services/auth/accounts/validators.py`,
`AUTH_PASSWORD_VALIDATORS`). The web form shows the same rules as a live
checklist (`apps/web/src/lib/password-rules.ts`) and has a Show/Hide button.

Setting or resetting a password makes Django cycle the session, which ends
every existing session (other devices are signed out). The web app logs the
member straight back in with the new password.

## Workshops and roles

A workshop is a shared space (like a Notion workspace) for equipment, parts
and log books. Every new member gets a personal "My workshop"; anyone can
create more and invite people by email.

|                                   | Owner | Admin | Member | Viewer |
|---|:-:|:-:|:-:|:-:|
| View the workshop and its content | ✓ | ✓ | ✓ | ✓ |
| Add and edit content              | ✓ | ✓ | ✓ |   |
| Edit name, description, visibility| ✓ | ✓ |   |   |
| Invite and manage members/viewers | ✓ | ✓ |   |   |
| Invite and manage admins          | ✓ |   |   |   |
| Transfer ownership, delete        | ✓ |   |   |   |
| Leave                             |   | ✓ | ✓ | ✓ |

You can only manage people ranked below you; there is exactly one owner.
Invitations are addressed to an email and can only be accepted by a member
signed in with that email. Visibility: `private` (members only), `members`
(any signed-in a09f member), `public` (anyone). Non-members get 404 for
workshops they may not see. One item can be kept to the workshop's people
whatever its visibility (see "Who sees an item, and handing it over").

The rules live in one place, `services/api/internal/workshop/policy.go`, with
unit tests. The web UI hides controls using the `permissions` list the API
returns, but the API checks every request.

### Electronics and vehicles are kept apart

a09f is for two fields of work: electronics, and vehicles (classic cars and
motorcycles). Every item is marked with the one it belongs to (`assets.field`),
and the database keeps the two apart (`00060_fields.sql`):

- a repair or project is `electronics` or `vehicle`, exactly one; a tool or
  part may also be `both` (a multimeter, an M6 bolt). There is no default:
  whoever adds an item says what it is for.
- every table that hangs on an item (entries, help, parts needed, stock, ...)
  carries the item's mark: a `field` column filled in by the
  `field_from_item` trigger and tied to the item by a foreign key on
  `(asset_id, field)`. `db/migrations/fields_test.go` fails for a new table
  that forgets it.
- a part or tool of one field is not used on an item of the other
  (`fields_go_together` trigger). The API turns the refusal into words.
- a workshop says which fields it works in (`workshops.fields`). One that does
  electronics only is shown nothing about vehicles, and the other way around.
  It drops a field only when nothing of that field is left in it.
- the Feed, search, tags, help wanted, logbooks and Discover take
  `?field=electronics` or `?field=vehicle`; `contents.field` is kept in step
  by triggers. A device model belongs to a field too: two things that share a
  brand and model name are two pages.
- on the website one choice, All / Electronics / Vehicles
  (`field-filter.svelte`), covers every page that shows everyone's work. It is
  remembered in the `a09f_field` cookie (`lib/server/field.ts`); a loader of
  such a page adds it with `withField(locals, query)`.
- a service is for electronics, vehicles or both (`workshop_services.field`),
  and a repair is done under one of its own field (`service_fits` trigger).
  Bodywork, paint, engine, electrical, upholstery and machining are always for
  vehicles (`vehicle_services.go`).
- code for one field only lives in files named after it (`vehicle_*.go`,
  `lib/vehicle/`). The example texts in empty boxes are kept per field in
  `lib/examples.ts`: someone restoring a car is not shown capacitors.

A car radio is an electronics item, also when it came out of a car. The two
are linked (`vehicle_pieces`, `00075_vehicle_pieces.sql`): the one deliberate
link across the fields. A repair or project is a part of at most one vehicle
of its workshop, one level deep. The vehicle's page lists its parts with a
page of their own and how far they are; each of those names the vehicle, to
who may see it. Both keep their own field, logbook and people, and the link
stays when one of them is handed over.

### What only vehicles have

`00071_vehicles.sql`, `vehicle_details.go`, `lib/vehicle/`. The database
refuses all of it on electronics.

- a repair or project on a vehicle says whether it is a car, a motorcycle or
  another vehicle (`assets.vehicle_type`): it decides the icon, the words and
  later the templates. Its statuses leave out Breadboard.
- **generation** ("E30", "Mk1") keeps vehicles with the same model name
  apart; **engine code** is the type of engine, not the number stamped on it.
- **the odometer** is read in the logbook, entry by entry, in the unit the
  vehicle counts in (km or miles); a reading alone is an entry. A lower
  reading than the last one is kept (instruments are replaced and reset): the
  form only points it out. The item shows the latest, by the day of the work.
- **plate, VIN, engine number and the like are private**
  (`vehicle_identities`, `vehicle_identity.go`): with them someone can look up
  whose it is. Only the workshop's people see them, find the vehicle by them
  and get them in their own export; they are prefilled on an invoice. They
  have a table of their own that nothing a visitor sees may read, a vehicle
  has no public serial number (`vehicle_serial_is_private`), and a hand-over
  says whether they go along. `scripts/smoke_vehicle_identity.py` looks for
  them everywhere they must not be.
- **the body map** (`lib/vehicle/body-map.ts`, `marking.ts`): a new drawing of
  a vehicle may start from its outline (a car from every side with its floor;
  a motorcycle with its frame and tank), drawn here in code. Rust, filler,
  dents, cracks, paint damage, missing and welded places are marked with a
  tap, or a stroke along or around them, also on a photo; a note carries a
  reading ("310 µm"). Two fingers move the picture. The saved picture explains
  its letters, and its caption counts them until someone writes one.

In the drawing editor every symbol says which field it is for
(`PartSymbol.field`): an electronics drawing has no cars, a vehicle's wiring
sketch has batteries, fuses and ignition coils but no op-amps.

### A vehicle in pieces

`00074_vehicle_in_pieces.sql`, `vehicle_bags.go`, `vehicle_sent_out.go`,
`vehicle_originality.go`; on the web `lib/vehicle/bags.ts` and
`lib/components/vehicle/`. Restoring a vehicle takes months between taking a
part off and putting it back; this is the memory for that.

- **Bags** (`removed_parts`, the Bags tab): what came off, numbered per
  vehicle, with photos, where it was, which bolts, where the bag is kept and
  what is to be done with the part. A bag is *off* until it is *refitted* or
  somebody says why it *stays off*. The count at the top is the point of it:
  at the end nothing is left over without an explanation.
- **Labels** (`/bags/labels`) have the number and a QR code for
  `/bags/<number>`. By number, not by id, so that they can be printed and
  stuck on before anything is taken apart: a number with nothing in it yet
  opens the form to fill it in. Scanned signed out, it asks to sign in first.
  Every page that prints labels uses `label-pages.svelte` (A4 sheets or a
  label printer).
- **Sent out** (`sent_out`, `sent_out_parts`): what is at the chrome shop, the
  painter or the machinist, and until when. It stays open until each part is
  back or somebody says why it will not come back; a bag that is out cannot be
  refitted or sent elsewhere. What the work costs is one line among the
  vehicle's costs. The day after the promised one `internal/sentout` tells the
  owner, the admins and who sent it, once, by email too; a new date counts as
  a new promise.
  Repairs and Projects can show only vehicles with something out.
- **Originality** (`vehicle_originality`): which parts are original, restored
  or new, and from when, in the words of FIVA's Charter of Turin (NB, FR, CS).
- Bags and what is sent out are for the workshop's people only; originality is
  for anyone who can see the vehicle, without the bag a part is in. All of it
  goes along in a hand-over, and is in the history file (PDF and ZIP), the
  private parts only for the workshop's people.
  `scripts/smoke_vehicle_bags.py` checks who sees what.

### Done is not the same as fixed

- **A repair that is done says how it ended** (`assets.outcome`: fixed,
  partly fixed, not repairable, returned unrepaired) and why when it was not
  fixed. Nobody said: it shows "Outcome not recorded" and can be listed
  (`?outcome=unrecorded`). Only `fixed` counts as fixed, on profiles, badges,
  model pages and in the digest.
- **Symptom, cause and fix** in a few words sit on top of the repair, are
  searched, and are what search engines show of it.
- **The day of the work is not the day it was written.** An entry has
  `worked_at` beside `created_at`: a restoration of years ago is written down
  in its order, and the item's status follows its latest work, not its latest
  writing. The Feed goes by when it was written.
- An entry may have a title and be marked a milestone.

### Community content rule

**Deleting a workshop never deletes the content made in it.** Assets, log
books, photos and comments are community knowledge: when a workshop is
deleted they stay on a09f, credited to their authors, with `workshop_id`
set to `NULL`. Leaving or being removed from a workshop does not delete a
member's content either. This is promised to members in `/terms`
(section 3, "Workshops and your content").

Every content table must reference workshops with `ON DELETE SET NULL`.
`services/api/db/migrations/rules_test.go` reads every migration and fails if
a table other than `workshop_members` and `workshop_invitations` references
workshops any other way.

## Media uploads (workshop logos first)

Files never pass through the API or the web server:

1. The page asks for a presigned PUT (`POST /v1/workshops/:slug/logo/upload`,
   admin+). Content type and exact size are part of the signature; the key is
   `tmp/workshop-logo/<workshop id>/<random>`.
2. The browser PUTs the file straight to the object store, with progress.
3. `PUT /v1/workshops/:slug/logo {key}`: the API reads it back, checks the real
   format (PNG/JPEG/WebP only, never SVG), refuses oversized or decompression-
   bomb images, centre-crops to a square, writes a 256x256 PNG (no metadata)
   to `workshops/<id>/logo-<random>.png`, deletes the temporary upload and
   the previous logo.

Final files are public and cached forever (keys are never reused). Without a
logo the UI shows the workshop's initials on a colour from the a09f logo.

**Hiding parts of a photo** (`httpapi/redact.go`, `imaging/redact.go`,
`hide-parts.svelte`): a number plate, a VIN, a face. The parts are painted over
in the picture itself, every size is made again under a new key and the old
files are deleted (a drawing's scene too, it would still hold the photo). The
new files are made from the large size we keep, so there is never an original
with the part still on it. Whoever may change the photo may do it, and the
people an item was handed to may do it to the photos that came along, though
they cannot edit those entries. `scripts/smoke_hide_parts.py` checks that every
old file is gone.

Development uses SeaweedFS (anonymous read and CORS for `localhost:5173` are
set in `deploy/`). For production on Cloudflare R2:

- serve the bucket on a custom domain and set `S3_PUBLIC_URL` to it;
- set `S3_PUBLIC_ENDPOINT` to the R2 S3 endpoint and allow `PUT` from the web
  origin in the bucket's CORS policy;
- add a lifecycle rule deleting `tmp/` objects after 1 day (abandoned uploads).

Things learned while checking R2:

- **Cloudflare's Browser Integrity Check** answers `403 error code: 1010` on
  the media domain to clients that do not look like a browser (e.g. the
  default `Python-urllib`, and likely `Dart/... (dart:io)`). Browsers are
  fine. For the Flutter app, either send a normal User-Agent or turn the check
  off for the media hostname (Security > Settings, or a Configuration Rule).
- **Deleted files stay in Cloudflare's cache.** Files are served with
  `immutable` caching, so after a delete the edge keeps serving the old copy
  to whoever still has its address, until it expires. New files tell shared
  caches to ask again after a day (`s-maxage=86400`, `storage.go`), so a
  deleted or hidden photo is out of reach within a day; files from before
  2027-01 were stored with a year. Nobody finds the old address on the site,
  but to end it at once the URL has to be purged by hand (Cloudflare dashboard
  > Caching > Custom purge).
- macOS's system `curl` (LibreSSL) fails the TLS 1.3 handshake with the R2 S3
  endpoint; use `--tls-max 1.2` when debugging with curl. Go, Python 3.13 and
  browsers are fine.

## Without a connection

A repair in a cellar should not lose its photos. What is added without a
connection waits on the device and is sent by itself, **each thing once**:

- **The outbox** (`apps/web/src/lib/outbox`, IndexedDB `a09f-outbox`): photos
  for a logbook entry or a quick log, with their captions, and whole quick
  logs. `store.ts` keeps them, `send.ts` sends them (oldest first, one sender
  at a time on a device), `outbox.svelte.ts` is what the pages use. The root
  layout starts it, a line under the header says what waits (`outbox-bar`).
- **Sent twice, kept once:** every photo and quick log carries a `send_id` the
  device made up. The API remembers them in `device_sends` for a year
  (`sends.go`): the same one again answers what became of it, also when it was
  posted, removed (`gone`) or joined to another draft since. `by` is whose it
  is: with someone else logged in the answer is 409 and it waits for its owner.
- **The service worker** (`apps/web/src/service-worker`) keeps `/offline` and
  its files, asked for without cookies, and nothing else. It shows that page in
  place of one that cannot be reached; a quick log can be written there. Where
  the browser has Background Sync it also sends the outbox with no page open.
  It is registered for who is logged in, on a built site only (`npm run build
  && npm run preview`), never by the dev server.
- **Text** that the server does not have yet is kept beside it
  (`lib/client/kept-text.ts`). If the server has another version by then, the
  page offers the one on the device; neither is thrown away.
- **Every other upload** (item photos, receipts, documents, comments, posts:
  `sendFile` in `lib/client/upload.ts`) waits and goes on while its page stays
  open. Forms are not sent while the browser says it is offline.

Nothing is cut to fit: an entry holds 20,000 characters, formatting included,
and what is longer is refused with a message.

## Parts and what they cost

Each kind of item has its own section: Repairs, Projects, Parts (members only)
and Tools. `/w/<slug>/inventory/...`, the old home of parts and tools, moves
to them for good (it is on printed labels).

**What was taken out and fitted** (`asset_log_parts`, `log_parts.go`, migration
00062) is a line per place in a logbook entry: the part that went in, how many,
where ("C12, C13"), and what came out. A line takes a part from the stock, names
one that never was in it, or only says what was taken out. The name and number
are kept on the line, so a part deleted or renamed later changes no old entry.

- Visitors read these lines, in the entry and on a list per item, when the
  workshop shows its parts (`workshops.show_parts`: on for new workshops, off
  for those older than it until the owner turns it on, since parts were members
  only). They are found by search then too (`asset_log_entries.parts_text`).
- The stock never goes out: not how many there are, nor prices, shops, where a
  part is kept or which part of the stock a line was. Nor does a part's own page.
- The stock follows an entry's lines: one movement per part and entry. Using
  more than there is, is allowed from the logbook (someone forgot to add them).

**Quantities** need not be whole: 3.5 L of oil, 1.5 m of cable. They are
`NUMERIC(12, 3)` in the database and thousandths in Go (`internal/qty`), never
floats; JSON has plain numbers. A part has one unit (`assets.unit`; the list is
in `qty.Units`, the CHECK `part_unit` and the web's `lib/units.ts`), which its
stock, needs, receipts and invoices use. A part with a minimum (`min_stock`) is on the shopping
list as soon as the stock is below it.

Parts added to the stock can say what was paid for them **all together**, as on
the receipt, and where (`stock_movements.cost`, `currency`, `shop`). From that:

- a part shows its last and average price;
- a repair or project shows its parts cost: each part at the average paid by the
  time it was used (`stock_use_cost()`, migration 00054). Later purchases do not
  change it; correcting a price does. A part used before any price was recorded
  takes the first one recorded after;
- the shopping list and a job's missing parts say about what they should come to,
  at the last price. Parts without a price are counted out loud, never as free.

Amounts are whole hundredths of the currency's unit, for every currency. The
first price chooses the workshop's currency (later: its settings); each price
keeps its own, nothing is converted, and totals are per currency. Only the
workshop's people see prices.

A **receipt** (`/w/<slug>/receipts`, `receipts.go`, migration 00055) is one
purchase of several parts, with the shop, the day, shipping and its photos and
PDFs. Its lines are the stock movements that put the parts in stock
(`stock_movements.receipt_id`), so a price is kept once and is changed on the
receipt only:

- changing or deleting a receipt changes the stock by the difference. That may
  take it below zero, when the parts were used meanwhile;
- the movements are dated the day it was bought, so an old receipt written down
  later does not become the last price;
- shipping counts in the receipt's total, not in what each part cost;
- a part deleted since still counts in the total (`gone_parts`, `gone_cost`);
- a receipt exports to PDF (`internal/paper`, set in Geist like the site):
  its lines and total, then its photos, one to a page. Attached PDFs are named
  in it, not merged;
- receipts are the workshop's bookkeeping: they are deleted with it, files too.
  The parts stay and keep what they cost.

An **invoice** (`/w/<slug>/invoices`, `invoices.go`, migration 00056) is what a
customer pays for a repair. It is created on the repair's page, filled in from
it (`/v1/assets/:id/invoice-draft`): the owner, the device, its service as the
first line of work, and the parts used. From then on it is a copy: changing or
deleting the repair does not change it.

- a part's price starts at what it cost, shown beside the field in the form
  only. The cost is not stored on the invoice, nor printed;
- numbers count up per workshop (`workshops.last_invoice`), and the number of a
  deleted invoice is not used again;
- it is paid or not paid (`paid_on`). There is no tax, part payment or online
  payment;
- the workshop's people see invoices, those who can edit write them. Visitors
  get nothing, not even on a public repair;
- it exports to PDF with the workshop's logo and name. How to pay or an address
  goes in its note;
- it can say until when the work is **under warranty** and what that covers
  (`warranty_until`, `warranty_note`, migration 00065). The repair's page shows it
  to the workshop's people;
- the hours of the logbook can be added to it, a line for each job;
- like receipts, invoices are deleted with the workshop.

An **estimate** (`/w/<slug>/estimates`, `estimates.go`, migration 00065) is what a
repair is going to cost, before it starts. It is written with the same form as an
invoice (`billInput`), filled in from the repair: its jobs (or its service) and
the parts it needs (`/v1/assets/:id/estimate-draft`).

- It is a draft, sent, approved or refused, with the day of each; the workshop
  writes down what the customer said. Not answered by its last day: expired;
- what the customer answered cannot be changed. The answer is taken back first,
  which an invoice made from it prevents;
- an approved one becomes an invoice as it is (`/invoices/new?estimate=`), which
  names it (`invoices.estimate_id`);
- it has its own numbers (`EST-0001`, `workshops.last_estimate`), and its PDF has
  a place to sign until it is answered;
- who sees it, and what happens to it with the workshop, is as for invoices.

## Jobs, hours and costs

A repair or project can be split into **jobs** ("Power supply", "Cabinet":
`item_jobs`, `jobs.go`, migration 00063), in order, each with its tasks. An item
without jobs stays one piece of work; nothing asks for them.

- A logbook entry, a part needed and a cost can each be for one job of the same
  item (the database checks that it is the same: `UNIQUE (id, asset_id)`). The
  logbook can show one job's entries (`?job=`).
- The first entry or ticked task starts a job; an entry that "finishes the job"
  sets it done on the day of that entry, and taking that back opens it again.
- "3 of 7 jobs done" leaves out those marked not needed.
- Removing a job keeps its entries, costs and parts needed, in no job
  (trigger `job_gone`; the same part needed twice is added up).
- Ready-made lists to start from are in Go (`job_templates.go`,
  `vehicle_job_templates.go`), each for one field and some kinds of item. Those
  for electronics and for vehicles never mix. A list for vehicles can be for cars
  or motorcycles only (`madeFor`): the two restorations have one job for each of
  nineteen stages, from the papers to the history file; the others are for one
  trade or one problem. "Another vehicle" is offered both.

An entry can say how long the work took (`asset_log_entries.minutes`). Visitors
see hours unless the workshop hides them (`workshops.show_hours`).

**Everything it cost** (`item_costs`, `costs.go`; the Costs tab, for the
workshop's people only) is the parts used from the stock, at what was paid by
then, plus what is entered by hand (parts bought for it, materials, outside
work, shipping, tool hire, the item itself) less money back, plus the shipping
of receipts bought for it (`receipts.asset_id`). A part on such a receipt counts
once it is used, so nothing is counted twice. Totals are per currency and per
job, beside an optional budget for the item and for each job.

## Readings and checklists

**Readings** (`reading_sheets`, `reading_rows`, `readings.go`, migration 00064;
the Readings tab of repairs, projects and tools) keep what was measured in
sheets: a line per thing, at a place (V1, Left, Cylinder 1), with its limits and
two values, before the work and after.

- A value is kept as it was written ("OL", "12,4"). One that is a plain number is
  also a number in the database, and is held against the limits.
- A sheet is saved as a whole with the `version` it was read at; a second person
  gets 409 `changed` instead of losing the other's values. The page saves while
  it is being filled in (`readings/[sheet]/+server.ts`).
- Ready sheets are in Go (`reading_templates.go`); a sheet of the workshop can be
  used again without its values.

**Checklists** (`checklists`, `checklist_items`, `checklists.go`; in the Jobs tab
of repairs and projects) are gone through once. Finishing one writes what it
found into the logbook, what failed first, and closes it; "Run again" starts a
new one. Removing either never touches the other. Ready lists:
`checklist_templates.go`.

Ready sheets and lists each belong to one field and are offered only there; those
for vehicles are in `vehicle_reading_templates.go` and
`vehicle_checklist_templates.go`. The nine "Engine build" sheets together hold
what an engine build sheet asks for. They come without limits: those differ from
engine to engine and are in its manual. Whoever sees the item reads both.

**Calibrations** (`unit_calibrations`, `calibrations.go`, migration 00069) are kept
for each unit of a tool: the day, who did it and against what, the certificate's
number, whether it was found within its limits, whether it was adjusted, and when
the next one is due. What was measured is a sheet of readings of the tool, whose
columns are called "As found" and "As left"; the certificate goes under Documents.

- `asset_units.calibrated_on` and `calibration_due` are those of the latest one,
  kept by the trigger `unit_calibrated`. Past the day is *overdue* (red), within 30
  days *soon* (amber); a retired unit is neither.
- Tools past their day are counted above the list of tools (the workshop's people
  only), have their own filter (`?due=true`), count as needing attention, and say
  so where a tool is picked for an entry.
- Saving one can also write it in the tool's logbook, and a unit marked "needs
  calibration" works again, unless it was found off and left that way.
- Two weeks ahead `internal/calibration` tells the owner, the admins and who wrote
  the last one down, once for each date.

## Reading it from the start, and taking it along

The logbook shows the newest entry first. **Read from the start**
(`/w/<slug>/<section>/<id>/story`, `GET /v1/assets/:id/story?part=`) is the same
logbook as one story: the oldest entry first, its photos large, 20 entries a
part, ending with the readings and how it stands. Anyone who can see the item
can read it. A logbook longer than one part is for search engines too, each part
by itself; of a shorter one, the item's own page is the one to find.

**Export** (`.../export`, `GET /v1/assets/:id/export?as=pdf|zip&private=1`,
`export.go`) is for the workshop's people:

- a PDF (`paper.WriteHistory`, at most 400 photos), or a ZIP with that PDF, every
  photo in full size, the attached files, `data.json` and CSV tables;
- **what visitors see**, made by loading the item *as a visitor* (`asVisitor`), so
  that nothing has to be taken out afterwards; or **everything**, with the owner,
  costs, estimates, invoices and documents, `-private` in its name, and a line on
  every page that says so. Something new that only the workshop's people see must
  depend on `assetCtx` in the same way: `scripts/smoke_export.py` looks for it;
- made while it is sent: nothing is stored. Two at a time (`exportsAtOnce`), and a
  ZIP that goes wrong half-way is cut off, not finished.

What the editor saved (HTML or Markdown) is read for paper by `internal/richtext`.

## What search engines find

- **Worth finding** (`findable_items`, a view; `findable` on an item): in a public
  workshop, for anyone to see, and with something to read: a photo, readings, or text of
  80 characters in its notes, summary or an entry. A page with only a name helps nobody
  and holds back the others. The `robots` tags and the sitemaps ask the same view.
- **Titles** say what it is and what was wrong: "Marantz 2270 repair: Left channel
  distorted" (`lib/item-seo.ts`). The item's name is the main heading of its page, the
  workshop's name that of the workshop's.
- **One page holds it all**: under the logbook, visitors also get the readings and the
  parts (when the workshop shows them), folded up. Tabs are not pages of their own.
- **Structured data**: the page is an `Article` by the workshop, about the thing. Never a
  `Product`: that is something on sale, and search engines ask for its price.
- A single entry (`/log/<id>`) is listed when it says enough by itself (200 characters) or
  people talked about it.
- `scripts/smoke_seo.py` checks all of this.

## Brands and models

Repairs and tools with the same brand and model, however they are spelled
(`brand_key` + `model_key`: lower case, letters and digits), share a page:
`/models/philips/cd610`; `/models` lists the brands, `/models/philips` a brand's models,
and Search finds models by name.

Vehicles are apart, under `/models/vehicles/…`, and there the generation is part of the
model (`generation_key`): `/models/vehicles/bmw/325i/e30` and `…/e36` are two pages that
never mix. `/models/vehicles/bmw/325i` lists them with their years and engine codes, as the
vehicles on a09f say them (no catalog behind it), counts them all, and adds up only the
vehicles that do not say their generation. Projects built on a vehicle count too; any other
project is someone's own, not a model (`has_model()`, `hasModel`). The form offers the
generations others wrote for the same brand and model (`vehicle_models.go`).

Nobody writes these pages. They are added up when read, from what each repair says and
the viewer may see (`model_knowledge.go`, `db/queries/models.sql`):

- **Common faults**: the symptom, cause and fix of each repair. Causes that share most of
  their words, and do not name different places (C12, R45), count as one fault.
- **Parts replaced**, with the places and what came out, from workshops that show their parts.
- **What healthy ones measure**: the middle value after the work, or as found when it was
  within the limits, and what it was before. Without limits, a value counts only where the
  work changed it or the repair was fixed.
- **Manuals**: links members chose to show to visitors (`media.public`). Uploaded files are
  never shown: a manual is often someone else's copyright.

Brands with one model are kept out of search engines; the model's own page says it all. So
is the list of a vehicle's generations when there is only one.

## Who sees an item, and handing it over

**Who can see it** (`assets.people_only`): everyone who can see the workshop, or only
its people. The mark is copied to `contents` for the item, its entries and comments, so
`visible_contents()` and `can_see()` leave it out; queries that read `assets` themselves
ask `shown_to(a.people_only, a.workshop_id, viewer)`. Its page, and everything under it,
is a 404 for anyone else. `db/queries/visibility_test.go` fails for a new list that
visitors read and that does not ask, and `scripts/smoke_people_only.py` looks for a
hidden item in every public place.

**Move or hand over** (`.../hand-over`, `handovers.go`): a repair, project or tool goes to
another workshop with its history. An admin, or the member who added it, can

- **move** it to another workshop of their own, at once (`POST /v1/assets/:id/move`);
- **offer** it to someone else, by @handle or email (`POST /v1/assets/:id/handover`): 30
  days to accept it into a workshop of theirs (`/handovers/<id>`) or decline. Twenty
  offers an hour, one at a time per item; whoever blocked the sender hears nothing.

The workshop it goes to must work in the item's field. `moveItem` does it in one
transaction:

| Goes along | Stays in the old workshop | Deleted |
|---|---|---|
| photos, logbook, readings, checklists, jobs, tags, help, discussion, followers, a tool's units and calibrations | the stock (what was used stays used), receipts, estimates, invoices | the owner's details (kept when moving to one's own, if wanted) |
| parts still missing, as parts of the new workshop, none in stock | drafts of people who do not work in the new workshop, as quick logs | documents and costs, when left out |
| costs, when wanted: the stock's share becomes lines of its own | | |

Parts and tools are in the logbook **by name** afterwards (`asset_log_parts.name`,
`asset_log_tools.name`), as they are when a part or tool is deleted; parts used without an
entry get one. A table that hangs on an item must be looked at here too: does it go
along, stay, or go by name?

Entries from before a handover (`assets.handed_over_at`) cannot be rewritten, only
removed by an admin of the new workshop. Old addresses lead to the new one (302, it may
come back), also when the old workshop is not visible: printed labels keep working.

## Notifications

Modelled on BuddyPress (`bp-notifications`), built in Go
(`services/api/internal/notify`):

- A row only points at what happened: `recipient_id`, `kind` (BuddyPress
  `component_name` + `component_action`, e.g. `workshop.invited`), `actor_id`,
  `item_id`, `secondary_item_id`, plus a small `data` snapshot. The sentence is
  rendered when listed, by the kind's renderer in `notify/registry.go`
  (BuddyPress: the component's `notification_callback`).
- Groupable kinds are collapsed per item when listed ("Budi and 2 others
  joined Tube Lab"); the bell counts every unread row.
- An unread duplicate (same recipient, kind, item, secondary item) is
  refreshed instead of repeated, enforced by a unique partial index.
- Opening the related item marks its notifications read
  (`mark_notifications_by_item_id`); clicking a notification does too.
- `notify.Add` runs inside the transaction of the change it reports. Emails
  go through the River job queue (Postgres) in the same transaction and are
  retried; invitation emails use the same queue.
- Members choose emails per kind at `/settings/notifications`. Defaults:
  invitations and hand-overs, ownership transfers, private messages, comments
  and calls for help one should know of, news of what one follows (at most one
  email a day) and parts that are not back from a specialist by email; the
  rest only under the bell (`EmailDefault` in `notify/registry.go`).

To add a notification type: add a `Kind` in `notify/registry.go` (the unit
test fails if it cannot render), then call `notify.Add` where it happens.

### Following

Signed-in people follow an item (not a part), a workshop, a device model or a
person: the button on its page, all of them at `/following`. How many follow
something is public; who does, only the one it is about is told (`follow.you`,
`follow.item`, `follow.workshop`, under the bell, once).

- `follows` has one row per person and thing, with one of `asset_id`,
  `workshop_id`, `person_id` or `brand_key` + `model_key`, and the item's or
  model's `field`. A vehicle's model is followed by generation
  (`generation_key`), or whatever its generation ('').
- What happens is in `activities`. Every minute `internal/news` takes the
  rows it did not see yet (`told`) that are two minutes old (what is taken back
  at once reaches nobody) and writes each follower one unread line per
  follow (`follow.news`), counted up until it is read: "4 updates on Kitchen
  radio". Each thing that happened is told once per person, by the closest
  thing they follow (item, generation, model, person, workshop); never their own doings, a
  comment, or what they may not look at.
- Looking at the thing followed marks its line read. Notifications off keeps it
  on the Following feed (`/?following=1`) only.
- Lines still unread go out as one email a day, at 16:00 UTC (River job).
- With `API_DEBUG=true` followers are told within a second or two
  (`scripts/smoke_follows.py`).

## Getting started

Requirements: Docker, Go 1.27+, [uv](https://docs.astral.sh/uv/), Node 22+.

```bash
make setup        # .env files, deps, infra, JWT keys, migrations
make auth         # terminal 1
make api          # terminal 2
make web          # terminal 3 -> http://localhost:5173
```

OTP emails land in Mailpit: http://localhost:8025.

```bash
make check        # go vet + tests, django check, svelte-check
make smoke        # signup -> OTP -> JWT -> Go, refresh, logout, login (needs all running)
make superuser    # Django Admin at http://localhost:8180/admin/
```

### Demo workshops

The landing page links to two public workshops, `/w/0xbit` (a bench) and `/w/0xgarage`
(a garage), so both must exist wherever it is served (`DEMO` in `home-landing.svelte`).

- **The garage** is one car taken through every stage of a restoration (body map, bags,
  parts sent out, jobs, readings, originality), one motorcycle on the lift, and the car's
  radio as an electronics repair of its own. What it holds is in
  `scripts/demo_garage/story.py`; `scripts/seed_demo_garage.py <workshop>` makes it for the
  owner of that workshop, and its pictures come after, with `cmd/seed-photos -drawings`
  (`pictures.json`). The story is made up and says so on every item; the photos are CC0
  (`scripts/demo_garage/CREDITS.md`).
- **The bench** and the people around it: `scripts/seed_demo_workshop.py`,
  `scripts/seed_demo_community.py`.

The garage is marked as a demo (`workshops.demo`, in Admin): its pages say that the story
is made up, its values are in no model page, and search engines do not list it. Nobody
should find invented clearances for a real car.

Demo rows carry an invisible mark (`created_at` microseconds 424242), and `--remove`
takes out those rows only. The landing page shows the Beetle's first body map and its
marked photo (`apps/web/static/landing/body-map*.webp`, `marked-vehicle*.webp`): change both
together.

### Google sign-in

Create an OAuth **Web** client in Google Cloud, add `http://localhost:5173` as
an authorized JavaScript origin, then set the **same** client id in **both**
`.env` (read by the auth service, which verifies the token) and
`apps/web/.env` (which shows the button). With only the web one set, the
button appears but every sign-in fails with "Invalid token"; the auth service
warns about this at start-up (`a09f.W001`). Restart the auth service after
changing `.env`. The button uses Google Identity
Services; the SvelteKit server forwards the `id_token` to allauth
(`/auth/provider/token`), the same call the Flutter app will make.

## Production outline

1. Own server: `docker compose --profile app --profile tunnel up -d` (Postgres,
   auth, api, cloudflared). No public ports.
2. Cloudflare Tunnel routes `auth.<domain>` and `api.<domain>` to the
   containers. Protect `auth.<domain>/admin/` with Cloudflare Access.
3. Worker: set `AUTH_URL` / `API_URL` in `apps/web/wrangler.jsonc`, then
   `npx wrangler secret put INTERNAL_SECRET` and `npm run build && npx wrangler deploy`.
   Smart Placement is on so SSR runs near the origin.
4. Media: Cloudflare R2. Uploads will use presigned **PUT** with a signed
   `Content-Length` (R2 has no presigned POST).

## Known notes

- `services/auth/accounts/tokens.py` imports
  `cryptography.hazmat.primitives.serialization` explicitly to work around an
  allauth 65.23 lazy-import bug that breaks JWT issuance.
- `apps/web/vite.config.ts` excludes `@sveltejs/kit` from SSR dep
  pre-bundling; otherwise `redirect()` thrown in dev is not recognised.
- MinIO no longer publishes Docker images; dev storage is SeaweedFS.
