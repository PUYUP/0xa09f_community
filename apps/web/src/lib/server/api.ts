/**
 * Server-side client for the Go API. SvelteKit is just one client of /v1;
 * business rules belong in Go, not here.
 */
import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';

/** The API's error body: {"error": "machine_code", "message": "Sentence."} */
/** `field` names the form field at fault, when there is one. */
export type ApiErrorBody = { error?: string; message?: string; field?: string; slug?: string; handle?: string };

/**
 * An old handle (a workshop's or a person's): the API answers 404 "moved" with
 * the current one. Returns it, or null for any other error.
 */
export function movedTo(err: unknown, key: 'slug' | 'handle'): string | null {
	return err instanceof ApiError && err.status === 404 && err.body?.error === 'moved' ? (err.body[key] ?? null) : null;
}

export class ApiError extends Error {
	constructor(
		public status: number,
		public body: ApiErrorBody | null
	) {
		super(body?.message ?? `API ${status}`);
	}
}

/**
 * `/v1/workshops/{slug}` with the slug encoded: a slug taken from the URL can
 * never point the call at a different API path (e.g. one containing "../").
 */
export const workshopApi = (slug: string | undefined) => `/v1/workshops/${encodeURIComponent(slug ?? '')}`;

export async function api<T>(
	locals: App.Locals,
	path: string,
	init: { method?: string; body?: unknown } = {}
): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	if (locals.accessToken) headers['Authorization'] = `Bearer ${locals.accessToken}`;
	if (init.body !== undefined) headers['Content-Type'] = 'application/json';

	const res = await fetch(`${API_URL}${path}`, {
		method: init.method ?? 'GET',
		headers,
		body: init.body === undefined ? undefined : JSON.stringify(init.body)
	});
	const body = res.headers.get('content-type')?.includes('application/json') ? await res.json() : null;
	if (!res.ok) throw new ApiError(res.status, body as ApiErrorBody | null);
	return body as T;
}

/**
 * For form actions: run an API call and report an API refusal (4xx) as a
 * value instead of an exception, so the action can `fail()` with the API's
 * own message. Server errors (5xx) still throw.
 */
export async function tryApi<T>(
	call: () => Promise<T>
): Promise<{ ok: true; value: T } | { ok: false; status: number; message: string; field?: string }> {
	try {
		return { ok: true, value: await call() };
	} catch (err) {
		if (err instanceof ApiError && err.status < 500) {
			return { ok: false, status: err.status, message: err.body?.message ?? 'That did not work. Please try again.', field: err.body?.field };
		}
		throw err;
	}
}

/** For load functions: API 400/403/404 become the matching error page. */
export function rethrowAsPageError(err: unknown): never {
	if (err instanceof ApiError && (err.status === 404 || err.status === 403 || err.status === 400)) {
		error(err.status, err.body?.message ?? 'Not found');
	}
	throw err;
}

export type Me = {
	user_id: number;
	email: string;
	handle: string;
	display_name: string;
	bio: string;
	staff: boolean;
	created_at: string;
	/** profile photo, 256 and 128 px (absent: none) */
	avatar_url?: string;
	avatar_small_url?: string;
	/** when the handle may change again (absent: now) */
	handle_change_available_at?: string;
};

export type Role = 'owner' | 'admin' | 'member' | 'viewer';
export type Visibility = 'private' | 'members' | 'public';
export type Permission =
	| 'view'
	| 'edit_content'
	| 'edit_settings'
	| 'manage_members'
	| 'transfer_ownership'
	| 'delete'
	| 'leave';

export type Workshop = {
	slug: string;
	/** when its handle may change again (absent: now) */
	handle_change_available_at?: string;
	name: string;
	description: string;
	visibility: Visibility;
	/** what it works on: electronics, vehicle or both */
	fields: import('#lib/fields.js').WorkField[];
	created_at: string;
	my_role: Role | null;
	permissions: Permission[];
	/** its own page only */
	follow?: FollowState;
	/** members: the currency of its parts' prices; absent until one is chosen */
	currency?: string;
	/** visitors see what was taken out and fitted (never the stock, prices or shops) */
	show_parts: boolean;
	/** visitors see how long the work took */
	show_hours: boolean;
	/** its story is made up, to show what a09f keeps: in no model page, not for search engines */
	demo?: boolean;
	member_count?: number;
	/** parts on the shopping list (members) */
	to_buy_count?: number;
	/** members: its invoices, and those not paid yet */
	invoice_count?: number;
	unpaid_count?: number;
	/** ...its estimates, and those not answered yet */
	estimate_count?: number;
	open_estimate_count?: number;
	/** members: quick logs not assigned yet (anyone's) and one's own drafts on its items */
	unfinished_count?: number;
	/** members: items that went to another workshop, or are on offer */
	handed_over_count?: number;
	/** null: show the initials badge */
	logo_url: string | null;
	/** only for people who manage members */
	pending_invitations?: number;
	/** Display name, @handle, or (for members) email; omitted if nothing may be shown. */
	owner_name?: string;
	/** set when the owner has a handle: link to /u/{handle} */
	owner_handle?: string;
	/** kinds of service it offers, each once (single workshop only) */
	service_categories?: ServiceCategory[];
};

export type ServiceCategory = 'calibration' | 'repair' | 'restoration' | 'testing' | 'modification' | 'other' | 'bodywork' | 'paint' | 'engine' | 'electrical' | 'upholstery' | 'machining';

/** What a workshop offers to others; asking about one messages its owner. */
export type WorkshopService = {
	id: number;
	/** electronics, vehicle or both */
	field: string;
	category: ServiceCategory;
	name: string;
	description: string;
	/** free text, e.g. "From $40"; empty: not shown */
	price: string;
	created_at: string;
	updated_at: string;
	/** repairs done under it, and how many of those are done (the list only) */
	repairs?: number;
	done?: number;
};

/** A person in a conversation; null when there is none or their account is gone. */
export type MessagePerson = { handle: string; display_name: string; avatar_url?: string } | null;

/** The workshop of a workshop conversation (null once it is deleted). */
export type MessageWorkshop = { slug: string; name: string; logo_url: string | null } | null;

/**
 * 'person': two people. 'workshop': someone asking about a service, and the
 * workshop's owner and admins (as_staff: the caller answers for it).
 */
export type ConversationKind = 'person' | 'workshop';

export type ConversationSummary = {
	id: number;
	kind: ConversationKind;
	/** the other person; null for the asker of a workshop conversation */
	other: MessagePerson;
	workshop: MessageWorkshop;
	as_staff: boolean;
	/** shortened */
	last_message: string;
	last_mine: boolean;
	last_message_at: string;
	unread: boolean;
};

export type Message = {
	id: number;
	mine: boolean;
	/** null: their account is gone */
	sender: MessagePerson;
	body: string;
	created_at: string;
	/** the service it asks about (null: none, or since removed) */
	service: { id: number; name: string; category: ServiceCategory; workshop_slug: string; workshop_name: string } | null;
};

/** GET /v1/conversations/{id}: messages newest first. */
export type Conversation = {
	id: number;
	kind: ConversationKind;
	other: MessagePerson;
	workshop: MessageWorkshop;
	as_staff: boolean;
	/** the caller blocked the other side */
	blocked: boolean;
	/** why the caller cannot write here ('' when they can) */
	cannot_reply: string;
	messages: Message[];
	has_more: boolean;
};

export type WorkshopMember = {
	user_id: number;
	display_name: string;
	handle: string;
	role: Role;
	joined_at: string;
	is_me: boolean;
	avatar_url?: string;
};

export type WorkshopInvitation = {
	id: number;
	email: string;
	role: Exclude<Role, 'owner'>;
	created_at: string;
	expires_at: string;
	invited_by_handle: string;
	invited_by_name: string;
};

export type MyInvitation = {
	id: number;
	role: Exclude<Role, 'owner'>;
	created_at: string;
	expires_at: string;
	workshop_slug: string;
	workshop_name: string;
	invited_by_handle: string;
	invited_by_name: string;
};

/** One line in the notification list; grouped lines carry several ids. */
export type NotificationItem = {
	ids: number[];
	kind: string;
	text: string;
	url: string;
	actor_name: string;
	count: number;
	created_at: string;
	read: boolean;
};

export type NotificationSetting = {
	kind: string;
	label: string;
	description: string;
	email_available: boolean;
	email_enabled: boolean;
	email_locked: boolean;
};

/** How many follow something, and the viewer's own follow of it (id absent: none). */
export type FollowState = { followers: number; id?: number; notify?: boolean };
/** What a Follow button follows, as its form sends it (/following?/follow). */
export type FollowTarget = { of: 'item'; key: number } | { of: 'workshop' | 'person'; key: string } | { of: 'model'; brand: string; model: string; generation: string; field: string };
/** A line of GET /v1/follows; not seen: it may not be looked at any more (no name). */
export type Follow = {
	id: number;
	of: 'item' | 'workshop' | 'model' | 'person';
	field?: string;
	notify: boolean;
	created_at: string;
	seen: boolean;
	name?: string;
	/** an item's workshop, a person's @handle */
	about?: string;
	/** a model's */
	items?: number;
	url?: string;
	image_url?: string;
	kind?: string;
	vehicle_type?: string;
	status?: string;
	outcome?: string;
};
export type FollowsPage = { follows: Follow[]; has_more: boolean; counts: Record<Follow['of'], number> };

/** GET /v1/profiles/{handle}: what anyone may see about a person. */
export type PublicProfile = {
	handle: string;
	display_name: string;
	bio: string;
	joined_at: string;
	is_me: boolean;
	/** profile photo, 256 px (absent: none) */
	avatar_url?: string;
	workshops: Workshop[];
	follow: FollowState;
	/** reputation, counted where the viewer may look */
	stats: ProfileStats;
	badges: ProfileBadge[];
	/** own profile: the next badge on each track */
	next?: { track: string; name: string; have: number; need: number; what: string }[];
};
export type ProfileStats = {
	repairs_done: number;
	projects_working: number;
	entries: number;
	comments: number;
	helped: number;
	help_solved: number;
	likes_received: number;
};
export type ProfileBadge = { key: string; track: 'fixer' | 'maker' | 'helper' | 'writer'; name: string; description: string; level: number };

/** One photo of an asset; the caption is optional and also the alt text. */
export type AssetPhoto = { id: number; url: string; thumb_url: string; width: number; height: number; caption: string };

/** One physical unit of a tool: its own serial number and condition. */
export type AssetUnit = {
	id: number;
	label: string;
	serial: string;
	condition: import('#lib/assets.js').UnitCondition;
	condition_note: string;
	/** of its latest calibration */
	calibrated_on?: string;
	calibration_due?: string;
	/** past that day, or within 30 days of it */
	calibration_state?: 'overdue' | 'soon';
};

/** One calibration of a tool's unit. */
export type Calibration = {
	id: number;
	unit_id: number;
	calibrated_on: string;
	due_on?: string;
	by?: string;
	/** what it was held against */
	reference?: string;
	/** the certificate's number */
	certificate?: string;
	/** before anything was changed */
	found?: 'within' | 'outside';
	adjusted?: boolean;
	note?: string;
	/** the readings of it */
	sheet?: { id: number; name: string };
	/** in the tool's logbook */
	entry_id?: number;
};

export type StockMovement = {
	id: number;
	delta: number;
	reason: string;
	created_at: string;
	by: string;
	/** parts used for this device */
	device_id?: number;
	device_name?: string;
	device_kind?: string; // device or project
	/** parts added: what was paid for them all together, and where */
	cost?: Money;
	shop?: string;
	/** bought on this receipt: the price is changed there */
	receipt_id?: number;
};

/** An amount in whole hundredths of the currency's unit, for every currency (see #lib/money). */
export type Money = { amount: number; currency: string };
/** Prices added up: a total per currency, and how many different parts have none. */
export type CostSum = { totals: Money[]; unpriced: number };
/** What a part costs: its last purchase, and all of them in that currency (their average). */
export type PartPrice = {
	currency: string;
	last_cost: number;
	last_quantity: number;
	last_shop: string;
	last_at: string;
	total_cost: number;
	total_quantity: number;
};

/** Parts used on a device (members only). cost: of these pieces, by what had been paid by then. */
export type PartUsed = { id: number; part_id: number; part_name: string; quantity: number; unit: string; reason: string; created_at: string; by: string; cost?: Money };

/**
 * A line of a logbook entry's parts: what went in, where, and what came out.
 * Visitors get them too when the workshop shows its parts; part_id and stock
 * are for its members (absent: the part was not from the stock).
 */
export type LogPart = {
	id: number;
	/** "": nothing was fitted, only taken out */
	part_name: string;
	part_number?: string;
	quantity: number;
	unit: string;
	place?: string;
	removed?: string;
	origin?: string;
	part_id?: number;
	stock?: number;
};
/** Such a line on the item's own list, with its entry. */
export type FittedPart = LogPart & { entry_id: number; worked_at: string };

/** A logbook photo with its entry (the Photos tab lists them all). */
/** A photo after parts of it were hidden: new files, the same photo. */
export type RedactedPhoto = { id: number; url: string; thumb_url: string; width: number; height: number };

export type LogPhoto = {
	id: number;
	url: string;
	thumb_url: string;
	width: number;
	height: number;
	caption: string;
	entry_id: number;
	entry_created_at: string;
	/** a drawing (Excalidraw) whose scene is kept to change it (a draft's photos say so) */
	scene?: boolean;
};

export type LogEntry = {
	id: number;
	/** finished a repair or project with a photo: the item's first photo and this one */
	before_after?: { before: LogPhoto; after: LogPhoto };
	title?: string;
	milestone?: boolean;
	/** when the work was done (the logbook's order); created_at: when it was written */
	worked_at?: string;
	body: string;
	/** the new repair status, when the entry changed it */
	status?: string;
	/** the job it was for, whether it finished it, and how long it took (absent: not said, or not shown) */
	job?: { id: number; name: string };
	finished_job?: boolean;
	minutes?: number;
	/** vehicles: what the odometer showed */
	odometer?: import('#lib/vehicle/types.js').Distance;
	created_at: string;
	updated_at: string;
	by: string;
	can_edit: boolean;
	/** also what was handed over with the item, which cannot be changed */
	can_delete: boolean;
	/** what was taken out and fitted in it, a line per place */
	parts?: LogPart[];
	/** tools used in it */
	tools?: { tool_id: number; tool_name: string }[];
	/** comments (visible ones), likes, whether you liked it, and the comment to show under it */
	comments?: number;
	likes?: number;
	liked?: boolean;
	top_comment?: TopComment;
	/** parts it found needed (members only); they went onto the item's parts needed */
	needed?: { part_id: number; part_name: string; quantity: number; unit: string; note?: string }[];
	/** photos of what was found or done */
	/** scene: a drawing (Excalidraw), changed again from Edit entry */
	photos?: { id: number; url: string; thumb_url: string; width: number; height: number; caption: string; scene?: boolean }[];
	/** attached files (PDFs, logs, archives, etc.) */
	attachments?: LogAttachment[];
};

export type LogAttachment = { id: number; name: string; url: string; size: number };

export type WorkshopLogEntry = {
	id: number;
	body: string;
	status?: string;
	created_at: string;
	by: string;
	asset_id: number;
	asset_kind: string;
	asset_name: string;
	cover_thumb_url: string | null;
};

/** A manual, schematic or datasheet: an uploaded PDF or a link (members only). */
export type AssetDocument = { id: number; title: string; url: string; is_file: boolean; size?: number; /** a link visitors see too */ public?: boolean; created_at: string };

/** A job a tool was used on: a logbook entry of another item. */
export type ToolUse = {
	id: number;
	entry_id: number;
	entry_created_at: string;
	excerpt: string;
	asset_id: number;
	asset_name: string;
	asset_kind: string;
	/** a vehicle: car, motorcycle or other */
	vehicle_type?: import('#lib/vehicle/types.js').VehicleType;
};

/** An entry of the workshop's logbook, with the item it is about. */
export type WorkshopLogbookEntry = LogEntry & {
	asset_id: number;
	asset_kind: string;
	asset_field?: string;
	/** a vehicle: car, motorcycle or other */
	vehicle_type?: import('#lib/vehicle/types.js').VehicleType;
	asset_name: string;
	asset_status?: string;
	cover_thumb_url: string | null;
	/** lists across workshops (a device model's page): where it lives */
	workshop_slug?: string;
};

/** One part of a project's bill of materials (members only). */
export type BomLine = { id: number; part_id: number; /** the job it is for */ job_id?: number; part_name: string; part_number?: string; note: string; unit: string; needed: number; used: number; stock: number; missing: number; /** what the missing ones cost at the last price */ estimate?: Money };

/** A part the open projects still need beyond the stock. */
/** A job (an open repair or project) that still needs a part, and how many. */
export type ShoppingFor = { id: number; kind: 'device' | 'project'; vehicle_type?: string; name: string; short: number };
export type ShoppingItem = { part_id: number; part_name: string; part_number?: string; spec?: string; equivalents?: string; unit: string; stock: number; /** how many the workshop keeps on the shelf */ min_stock?: number; needed: number; to_buy: number; for: ShoppingFor[]; /** what those to buy cost at the last price */ estimate?: Money };

/** One purchase of several parts (members only). */
export type Receipt = {
	id: number;
	shop: string;
	bought_on: string; // 2026-12-31
	note: string;
	currency: string; // '': no price on it
	shipping?: Money;
	lines: { part_id: number; part_name: string; quantity: number; unit: string; /** all of them together */ cost?: Money; stock: number }[];
	/** parts deleted since: what they cost still counts */
	gone_parts: number;
	gone_cost?: Money;
	total: CostSum;
	/** the repair or project it was bought for: its shipping counts there */
	for?: { id: number; kind: 'device' | 'project'; vehicle_type?: string; name: string };
	files: ReceiptFile[];
	by: string;
	created_at: string;
	can_edit: boolean;
};
/** thumb_url: a photo; without it: a PDF */
export type ReceiptFile = { id: number; name: string; url: string; thumb_url?: string; width?: number; height?: number; size: number };
export type ReceiptSummary = { id: number; shop: string; bought_on: string; parts: number; names: string[]; files: number; total: CostSum };
export type ReceiptList = { receipts: ReceiptSummary[]; has_more: boolean; count: number; totals: Money[]; can_edit: boolean };

export type DeviceOwner = { name: string; address: string; contact: string };

/** What a customer pays for a repair (members only). Amounts: hundredths of its currency. */
export type InvoiceLine = { kind: 'work' | 'part'; description: string; quantity: number; /** h, L, m...; "": just a number */ unit: string; unit_price: number };
export type Invoice = {
	id: number;
	number: string; // INV-0001
	issued_on: string; // 2026-12-31
	paid_on: string; // '': not paid yet
	customer: DeviceOwner;
	item: string;
	/** what the item is: electronics or a vehicle */
	field: string;
	/** while the repair is still there */
	repair?: { id: number; name: string };
	currency: string;
	lines: InvoiceLine[];
	subtotal: number;
	discount: number;
	total: number;
	note: string;
	/** the work is under warranty until then (absent: not said), and what that covers */
	warranty_until?: string;
	warranty_note?: string;
	/** the estimate it was made from */
	estimate?: { id: number; number: string };
	created_at: string;
	can_edit: boolean;
};
export type InvoiceSummary = { id: number; number: string; issued_on: string; paid_on: string; customer: string; item: string; total: Money; warranty_until?: string };
export type InvoiceList = { invoices: InvoiceSummary[]; has_more: boolean; count: number; unpaid: number; to_pay: Money[]; can_edit: boolean };
/** A new invoice as it could start: the repair's owner, device, service and parts. */
export type InvoiceDraft = {
	repair: { id: number; name: string };
	item: string;
	field: string;
	customer: DeviceOwner;
	/** cost_each: what each cost the workshop (null: not known); unit_price: the price in the estimate it is made from */
	lines: { kind: 'work' | 'part'; description: string; quantity: number; unit: string; cost_each: number | null; unit_price?: number }[];
	/** how long the logbook says the work took, by job ('': in none) */
	hours?: { job: string; hours: number }[];
	invoices?: InvoiceSummary[];
	/** made from this estimate: with its discount, note and currency */
	estimate?: { id: number; number: string };
	discount?: number;
	note?: string;
	currency?: string;
};

/** What a repair is going to cost (members only): written like an invoice, then approved or refused by the customer. */
export type EstimateStatus = 'draft' | 'sent' | 'approved' | 'refused';
export type Estimate = Omit<Invoice, 'paid_on' | 'warranty_until' | 'warranty_note' | 'estimate'> & {
	status: EstimateStatus;
	/** not answered, and no longer valid */
	expired: boolean;
	valid_until: string; // '': not said
	sent_on: string;
	answered_on: string;
	/** made from it */
	invoices: { id: number; number: string }[];
};
export type EstimateSummary = { id: number; number: string; status: EstimateStatus; expired: boolean; issued_on: string; valid_until: string; customer: string; item: string; total: Money; invoiced: boolean };
export type EstimateList = { estimates: EstimateSummary[]; has_more: boolean; count: number; open: number; can_edit: boolean };
/** A new estimate as it could start: the repair's owner, device, jobs (or service) and the parts it needs. */
export type EstimateDraft = Pick<InvoiceDraft, 'repair' | 'item' | 'field' | 'customer' | 'lines'> & { estimates: EstimateSummary[] };

/** A workshop's item: a device, a project, a tool or a part. */
/** An item on offer to someone else, from its workshop's side. */
export type HandoverOffer = { id: number; to: string; by: string; note?: string; documents: boolean; costs: boolean; identity: boolean; created_at: string; expires_at: string };
/** One of one's workshops an item can go to, or why it cannot. */
export type TakingChoice = { slug: string; name: string; visibility: Visibility; refused?: string };
/** What the page to move an item or hand it over needs. */
export type HandoverPage = { offer: HandoverOffer | null; workshops: TakingChoice[]; documents: number; costs: boolean; owner: boolean; /** a vehicle with a plate, a VIN or other numbers */ identity: boolean };
/** An item offered to the caller. */
export type Handover = { id: number; field: Asset['field']; item: string; kind: import('#lib/assets.js').AssetKind; vehicle_type?: string; workshop: string; by: string; by_handle: string; created_at: string; expires_at: string };
export type HandoverDetail = Handover & {
	brand: string;
	model: string;
	note: string;
	/** how many manuals come with it */
	documents: number;
	costs: boolean;
	/** its plate, VIN and other numbers come along */
	identity: boolean;
	entries: number;
	photos: number;
	cover_url?: string;
	/** its page, when they may look at it already */
	url?: string;
	workshop_slug?: string;
	people_only: boolean;
	workshops: TakingChoice[];
};
/** Where an item is after it moved. */
export type Moved = { workshop_slug: string; workshop_name: string; asset_id: number; kind: import('#lib/assets.js').AssetKind; section: string };
/** What went from a workshop to another, or is on offer. */
export type HandedOver = { id: number; field: Asset['field']; item: string; kind: import('#lib/assets.js').AssetKind; vehicle_type?: string; status: 'pending' | 'accepted' | 'moved'; by: string; to?: string; to_workshop?: string; url?: string; created_at: string; answered_at?: string; expires_at?: string };

export type Asset = {
	/** electronics or a vehicle; both: a tool or part used for either */
	field: import('#lib/fields.js').Field;
	/** a vehicle: car, motorcycle or other */
	vehicle_type?: import('#lib/vehicle/types.js').VehicleType;
	/** vehicles: "E30"; "M20B25"; what the odometer counts, and (detail) what it showed last */
	generation?: string;
	engine_code?: string;
	distance_unit?: import('#lib/vehicle/types.js').DistanceUnit;
	odometer?: import('#lib/vehicle/types.js').Distance & { on: string };
	/** repairs: the workshop's service it is done under */
	service?: { id: number; name: string; category: ServiceCategory };
	id: number;
	kind: import('#lib/assets.js').AssetKind;
	name: string;
	brand: string;
	model: string;
	year: number | null;
	serial: string;
	notes: string;
	/** hashtags: picked by hand (manual) or written as #tag in its notes or logbook */
	tags?: TagRef[];
	/** devices only */
	status?: import('#lib/assets.js').DeviceStatus;
	/** parts only: how much there is, in which unit, and what it is */
	quantity?: number;
	unit?: string;
	part_number?: string;
	spec?: string;
	equivalents?: string;
	/** where it is kept */
	location?: string;
	/** the workshop wants at least so many: below it, it is on the shopping list */
	min_stock?: number;
	origin?: string;
	/** repairs: how it ended (absent: not recorded), why it was not fixed, and the repair in three lines */
	outcome?: import('#lib/outcomes.js').Outcome;
	outcome_reason?: string;
	symptom?: string;
	cause?: string;
	fix?: string;
	cover_thumb_url: string | null;
	photo_count: number;
	/** only the workshop's people see it */
	people_only?: boolean;
	/** detail: search engines may list its page (anyone sees it, and there is something to read) */
	findable?: boolean;
	/** the workshop's people only: it is offered to someone */
	handover?: HandoverOffer;
	/** tools only */
	unit_count?: number;
	units_needing_attention?: number;
	units?: AssetUnit[];
	/** tools: the calibrations of its units, the latest first */
	calibrations?: Calibration[];
	/** tools in a list: units past their calibration date, and the next date when it is within 30 days */
	units_overdue?: number;
	calibration_due?: string;
	/** devices, and only for the workshop's own people: whose it is */
	owner?: DeviceOwner;
	/** vehicles: plate, VIN and the like, sent to the workshop's people only */
	identity?: import('#lib/vehicle/types.js').VehicleIdentity;
	/** vehicles: how original each part is, for anyone who sees it */
	originality?: import('#lib/vehicle/bags.js').OriginalPart[];
	/** vehicles, the workshop's people only: how many bags, and what is sent out */
	bags?: import('#lib/vehicle/bags.js').BagCounts;
	/** the vehicle it is a part of (its radio, its engine), for who may see that one */
	part_of?: { id: number; kind: string; name: string; vehicle_type: import('#lib/vehicle/types.js').VehicleType; workshop: { slug: string; name: string } };
	/** vehicles: the parts of it with a page of their own, those one may see */
	pieces?: { id: number; kind: Asset['kind']; field: 'electronics' | 'vehicle'; name: string; brand: string; model: string; vehicle_type?: import('#lib/vehicle/types.js').VehicleType; status: string; outcome?: string; cover_thumb_url: string | null; entries: number; workshop: { slug: string; name: string } }[];
	/** in a list, the workshop's people only: shipments still out, and past the promised day */
	sent_open?: number;
	sent_overdue?: number;
	/** repairs, the workshop's people only: what was billed for it */
	invoices?: InvoiceSummary[];
	/** ...and what it was going to cost */
	estimates?: EstimateSummary[];
	/** devices and tools: the logbook, newest first */
	log?: LogEntry[];
	/** what was taken out and fitted, by its logbook; visitors too when the workshop shows its parts */
	fitted?: FittedPart[];
	/** members only: every use of the stock for it */
	parts_used?: PartUsed[];
	/** The long lists come a page at a time: the first page above, then these. */
	log_total?: number;
	log_has_more?: boolean;
	log_photos?: LogPhoto[];
	log_photo_total?: number;
	log_photos_has_more?: boolean;
	stock_total?: number;
	stock_has_more?: boolean;
	parts_used_uses?: number;
	/** how many different parts */
	parts_used_parts?: number;
	parts_used_has_more?: boolean;
	/** tools: the jobs it was used on */
	used_in?: ToolUse[];
	used_in_total?: number;
	used_in_has_more?: boolean;
	/** repairs and projects: how many of their jobs are done (lists too), the jobs, and the hours */
	jobs_done?: number;
	jobs_total?: number;
	jobs?: Job[];
	minutes?: number;
	/** members only: everything it cost */
	costs?: ItemCosts;
	/** projects, members only: the bill of materials */
	bom?: BomLine[];
	/** members only: what the parts used cost, and (repairs, projects) what buying the missing ones should come to */
	parts_cost?: CostSum;
	bom_estimate?: CostSum;
	/** parts: absent until a price is recorded */
	price?: PartPrice;
	/** the workshop's people only */
	documents?: AssetDocument[];
	/** visitors: the links among them that may be shown to anyone */
	links?: AssetDocument[];
	created_at: string;
	updated_at: string;
	workshop?: { slug: string; name: string; visibility: Visibility };
	photos?: AssetPhoto[];
	stock?: StockMovement[];
	can_edit: boolean;
	can_delete: boolean;
	/** repairs and projects: comments in their discussion */
	discussion?: number;
	/** repairs and projects: open help requests (lists: how many; detail: each, a thread in the discussion) */
	help_count?: number;
	help_open?: HelpWanted[];
	/** repairs, projects and tools (detail) */
	follow?: FollowState;
	/** devices and tools with a brand and model: its page across a09f, and how many others */
	model_page?: { brand: string; model: string; generation?: string; brand_key: string; model_key: string; generation_key?: string; field: string; others: number };
	/** items with a logbook: working notes still open (detail), whether there are any (lists) */
	drafts?: LogDraft[];
	notes_open?: boolean;
	/** items with a logbook (detail): sheets of readings, checklists, and those not finished yet; absent: none */
	readings_total?: number;
	checklists_total?: number;
	checklists_open?: number;
};

/** A job inside a repair or project, with its tasks. */
export type JobStatus = 'todo' | 'in_progress' | 'waiting' | 'done' | 'not_needed';
export type Job = {
	id: number;
	name: string;
	note: string;
	status: JobStatus;
	done_at?: string;
	tasks: { id: number; text: string; done: boolean }[];
	/** logbook entries for it, and the newest */
	entries: number;
	last_entry?: number;
	/** absent: the workshop keeps its hours to itself */
	minutes?: number;
	/** members only */
	budget?: Money;
	cost?: CostSum;
};
/** A list of jobs to start from. */
export type JobTemplate = { id: string; field: string; kinds: string[]; name: string; description: string; jobs: { name: string; tasks: string[] }[] };

/** What was measured: a line with its limits and two values, before the work and after. */
export type ReadingState = 'ok' | 'low' | 'high';
export type ReadingRow = {
	/** V1, Left, Cylinder 1 */
	place?: string;
	label: string;
	unit?: string;
	min?: number;
	max?: number;
	expected?: string;
	before?: string;
	after?: string;
	/** where the limits come from */
	reference?: string;
	note?: string;
	/** against the limits; absent: nothing to compare */
	before_state?: ReadingState;
	after_state?: ReadingState;
};
export type ReadingSheet = {
	id: number;
	name: string;
	note?: string;
	job?: { id: number; name: string };
	tool?: { tool_id: number; tool_name: string };
	/** 2026-12-31 */
	before_on?: string;
	after_on?: string;
	version: number;
	/** lines whose latest value is out of its limits */
	out: number;
	rows: ReadingRow[];
	updated_at: string;
};
/** A part of an item's logbook from its first entry on; the last part also has its readings. */
export type Story = { entries: LogEntry[]; part: number; parts: number; /** entries in all */ total: number; sheets: ReadingSheet[] };
/** What a new sheet or checklist can start from: ready ones, and the workshop's own. */
export type OwnStart = { id: number; name: string; rows: number; item: string };
export type ReadingStarts = {
	templates: { id: string; name: string; description: string; /** the heading it is offered under */ group?: string; /** its lines once for each of these ("Tube": V1, V2) */ per?: string; places?: string[]; rows: ReadingRow[] }[];
	own: OwnStart[];
};
export type CheckResult = '' | 'pass' | 'fail' | 'na';
export type CheckItem = { id: number; section?: string; text: string; result: CheckResult; value?: string; note?: string };
export type Checklist = {
	id: number;
	name: string;
	note?: string;
	job?: { id: number; name: string };
	version: number;
	items: CheckItem[];
	checked: number;
	failed: number;
	finished_at?: string;
	finished_by?: string;
	finished_by_handle?: string;
	/** what it found, in the logbook */
	entry_id?: number;
	updated_at: string;
};
export type ChecklistStarts = { templates: { id: string; name: string; description: string; sections: { section: string; items: string[] }[] }[]; own: OwnStart[] };

export type CostKind = 'stock' | 'part' | 'material' | 'outside_work' | 'shipping' | 'tool_hire' | 'other' | 'item' | 'money_back';
export type CostLine = { id: number; kind: CostKind; description: string; vendor: string; /** 2026-12-31 */ paid_on: string; cost: Money; job_id?: number; by: string; created_at: string };
/** What a repair or project cost (members only). */
export type ItemCosts = {
	total: CostSum;
	kinds: { kind: CostKind; total: CostSum }[];
	lines: CostLine[];
	receipts: { id: number; shop: string; bought_on: string; parts: number; shipping?: Money }[];
	budget?: Money;
	/** what is in no job, when it has jobs */
	no_job?: CostSum;
};

export type AssetList = {
	assets: Asset[];
	counts: Partial<Record<import('#lib/assets.js').AssetKind, number>>;
	page: number;
	per_page: number;
	total: number;
	can_add: boolean;
	/** the list of tools, for the workshop's people: tools past their calibration date */
	calibrations_overdue?: number;
	/** repairs and projects, for the workshop's people: vehicles with parts not back on the promised day */
	sent_out_overdue?: number;
};

/** Who wrote a comment; badge: "author" (of the entry or item) or their workshop role. */
export type CommentAuthor = { handle: string; name: string; badge?: string; /** answers of theirs that helped others */ helped?: number; /** profile photo, 128 px */ avatar_url?: string };

/** A comment and (top-level only) its replies; see the Go API's commentResponse. */
export type CommentPhoto = { id: number; url: string; thumb_url: string; width: number; height: number; caption: string };

export type Comment = {
	id: number;
	photos?: CommentPhoto[];
	/** the first comment of a help thread */
	help?: { request_id: number; state: 'open' | 'solved' | 'withdrawn'; can_close?: boolean };
	parent_id?: number;
	author?: CommentAuthor;
	body: string;
	created_at: string;
	edited?: boolean;
	likes: number;
	liked?: boolean;
	helped?: boolean;
	pinned?: boolean;
	hidden?: boolean;
	removed?: boolean;
	can_edit?: boolean;
	can_help?: boolean;
	can_pin?: boolean;
	can_hide?: boolean;
	replies?: Comment[];
};

export type Thread = { comments: Comment[]; total: number; can_comment: boolean; comment_hint?: string; muted?: boolean };

export type TopComment = { id: number; author?: CommentAuthor; body: string; created_at: string; helped?: boolean; pinned?: boolean };

/** A help request: what is stuck, and its thread in the discussion (comment_id) with its answers. */
export type HelpWanted = { id?: number; note: string; since?: string; by?: string; comment_id?: number; answers?: number };
/** The comment that solved a help request (body empty when removed since). */
export type HelpAnswer = { comment_id: number; body: string; by: string; handle?: string; url: string };

/** A repair or project on the Needs help list. */
export type HelpItem = {
	request_id: number;
	id: number;
	kind: string;
	field: string;
	vehicle_type?: string;
	name: string;
	status?: string;
	cover_thumb_url: string | null;
	workshop: { slug: string; name: string; logo_url: string | null };
	help: HelpWanted;
	answers: number;
	solved_at?: string;
	helped?: HelpAnswer;
};
export type HelpPage = { items: HelpItem[]; has_more: boolean; total: number; solved_total: number };

/** One row of a Feed (a workshop's, or everyone's on /explore). */
export type FeedItem = {
	type: 'entry' | 'comment' | 'item' | 'help' | 'solved' | 'post';
	key: string;
	at: string;
	actor?: { handle: string; name: string; avatar_url?: string };
	first?: boolean;
	asset: { id: number; kind: string; field?: string; vehicle_type?: string; name: string; status?: string; outcome?: string; cover_thumb_url: string | null };
	workshop: { slug: string; name: string; logo_url: string | null };
	entry?: WorkshopLogbookEntry;
	comment?: {
		id: number;
		entry_id?: number;
		is_reply?: boolean;
		body: string;
		photos?: CommentPhoto[];
		count: number;
		others?: string[];
		more_people?: number;
	};
	help?: HelpWanted;
	helped?: HelpAnswer;
	/** type post: photos shared (asset empty; workshop empty when on a profile) */
	post?: PostCard;
};
export type FeedPage = { items: FeedItem[]; has_more: boolean; before?: string };

/** One generation of a vehicle's model, in the list on the model's page. */
export type ModelGeneration = {
	generation: string;
	generation_key: string;
	repairs: number;
	projects: number;
	fixed: number;
	year_from?: number;
	year_to?: number;
	engines: ModelEngine[];
	updated_at: string;
	cover_thumb_url: string | null;
};
export type ModelEngine = { code: string; vehicles: number };

/** A model across workshops (/models/<brand>/<model>, /models/vehicles/<brand>/<model>/<generation>). */
export type DeviceModel = {
	brand: string;
	model: string;
	brand_key: string;
	model_key: string;
	/** a vehicle's: the one the page is about; absent: it lists them all, and adds up those that do not say */
	generation?: string;
	generation_key?: string;
	generations?: ModelGeneration[];
	year_from?: number;
	year_to?: number;
	engines?: ModelEngine[];
	repairs: number;
	/** built on one (vehicles) */
	projects: number;
	fixed: number;
	/** done, and recorded as ending otherwise */
	not_fixed: number;
	tools: number;
	workshops: number;
	field: string;
	follow: FollowState;
	updated_at: string;
	problems: {
		id: number;
		note: string;
		asked_at: string;
		open: boolean;
		url: string;
		item: { id: number; kind: string; name: string; workshop: { slug: string; name: string } };
		helped?: HelpAnswer;
	}[];
	items: {
		id: number;
		kind: string;
		field: string;
		vehicle_type?: string;
		name: string;
		year?: number;
		/** a vehicle's */
		engine_code?: string;
		status?: string;
		outcome?: string;
		updated_at: string;
		cover_thumb_url: string | null;
		workshop: { slug: string; name: string };
		last_entry?: string;
		entries: number;
	}[];
	entries: WorkshopLogbookEntry[];
	/** added up from the repairs: what was wrong, in the words of the latest that ended */
	faults: {
		what: string;
		repairs: number;
		cases: { symptom?: string; cause?: string; fix?: string; status?: string; outcome?: string; reason?: string; item: ModelItemRef }[];
	}[];
	parts: { name?: string; part_number?: string; repairs: number; places?: string[]; removed?: string[] }[];
	/** how many repairs say which parts */
	parts_from: number;
	readings: {
		name: string;
		rows: { place?: string; label: string; unit?: string; min?: number; max?: number; expected?: string; reference?: string; healthy?: Measured; before?: Measured }[];
	}[];
	/** manuals on public websites */
	links: { title: string; url: string; item: ModelItemRef }[];
};
export type ModelItemRef = { id: number; kind: string; vehicle_type?: string; name: string; workshop: { slug: string; name: string } };
export type Measured = { low: number; middle: number; high: number; repairs: number };

/** A model in a list (a brand's page, the models repaired most). */
export type ModelSummary = { brand: string; model: string; brand_key: string; model_key: string; field: string; repairs: number; projects: number; fixed: number; tools: number; generations?: number; updated_at: string; cover_thumb_url: string | null };
export type Brand = { brand: string; brand_key: string; field: string; models: ModelSummary[]; repairs: number; projects: number; fixed: number; tools: number; updated_at: string };
export type BrandList = { field: string; brands: { brand: string; brand_key: string; models: number; repairs: number; projects: number; updated_at: string }[]; top: ModelSummary[] };

/** Someone's working notes on an item, open until posted to its logbook. */
export type LogDraft = {
	id: number;
	author: CommentAuthor;
	mine?: boolean;
	/** the entry being written, saved as typed, and the status chosen */
	body?: string;
	status?: string;
	title?: string;
	/** "2019-06-01"; absent: the day it is posted */
	worked_on?: string;
	milestone?: boolean;
	job_id?: number;
	finished_job?: boolean;
	minutes?: number;
	odometer?: import('#lib/vehicle/types.js').Distance;
	started_at: string;
	updated_at: string;
	notes: DraftNote[];
};
/** A line or a photo (with its caption) in a draft. */
export type DraftNote = { id: number; draft_id: number; body: string; photo?: LogPhoto; created_at: string };

/** The header's New entry dialog: where one may write, what, and one's drafts. */
export type WriteItem = { id: number; kind: string; vehicle_type?: string; name: string; status?: string; cover_thumb_url: string | null };
export type MyWrite = {
	workshops: { slug: string; name: string }[];
	workshop: string;
	bench: WriteItem[];
	recent: WriteItem[];
	/** item missing: a quick log, not assigned yet */
	drafts: { id: number; item?: WriteItem; workshop: { slug: string; name: string }; body?: string; notes: number; last_note?: string; updated_at: string }[];
};

/** A logbook entry started before choosing its item (New entry > Quick log). */
export type QuickLog = {
	id: number;
	author: CommentAuthor;
	mine?: boolean;
	body: string;
	started_at: string;
	updated_at: string;
	notes: DraftNote[];
	/** anyone in the workshop who may write */
	can_assign: boolean;
	/** its author */
	can_edit: boolean;
};
/** The workshop's Unfinished logs: its quick logs, and one's own drafts on its items. */
export type Unfinished = {
	quick_logs: QuickLog[];
	drafts: { id: number; item: WriteItem; body?: string; notes: number; last_note?: string; updated_at: string }[];
	can_write: boolean;
};

/** A hashtag: its key (lower case) and how it was written. */
export type TagRef = { name: string; label: string; manual?: boolean };

/** Everything tagged #name the reader may see, newest first. */
export type TagPage = {
	tag: TagRef;
	counts: { items: number; entries: number; comments: number; posts: number };
	items: {
		kind: 'item' | 'entry' | 'comment' | 'post';
		at: string;
		item?: DeviceModel['items'][number];
		entry?: WorkshopLogbookEntry;
		comment?: {
			id: number;
			body: string;
			author?: CommentAuthor;
			url: string;
			item: { id: number; kind: string; name: string; workshop: { slug: string } };
		};
		post?: PostCard & { author: CommentAuthor; workshop?: { slug: string; name: string } };
	}[];
	has_more: boolean;
	before?: string;
};

/** Tags with how often they are used: suggestions, or trending. */
export type TagUse = { name: string; label: string; uses: number };

/** A post's photo (its caption is also the alt text). */
export type PostPhoto = { id: number; url: string; thumb_url: string; width: number; height: number; caption: string };

/** A post as lists show it (the Feed, a tag's page). */
export type PostCard = { id: number; caption: string; photos: PostPhoto[]; likes: number; liked: boolean; comments: number };

/** Photos with a caption, on someone's profile (workshop absent) or in a workshop. */
export type Post = PostCard & {
	created_at: string;
	edited_at?: string;
	author: CommentAuthor;
	workshop?: { slug: string; name: string; visibility?: Visibility };
	tags?: TagRef[];
	can_edit: boolean;
	can_delete: boolean;
	thread: Thread;
};

/** A post in someone's profile grid. */
export type PostTile = {
	id: number;
	caption: string;
	created_at: string;
	cover_thumb_url: string;
	photos: number;
	likes: number;
	comments: number;
	workshop?: { slug: string; name: string };
};
export type PostTiles = { posts: PostTile[]; has_more: boolean; before?: number; /** first page: how many in all */ total?: number };

/** GET /v1/search: across a09f, only what the viewer may see. Snippets mark matches with ⟦ ⟧. */
export type SearchType = 'all' | 'models' | 'items' | 'entries' | 'comments' | 'posts' | 'workshops' | 'people';
export type SearchWorkshopRef = { slug: string; name: string };
export type SearchResults = {
	query: string;
	type: SearchType;
	page: number;
	counts: Record<Exclude<SearchType, 'all'>, number>;
	models: { brand: string; model: string; generation?: string; brand_key: string; model_key: string; generation_key?: string; field: string; repairs: number; projects: number; fixed: number; tools: number }[];
	items: { id: number; kind: string; field: string; vehicle_type?: string; name: string; brand?: string; model?: string; status?: string; outcome?: string; workshop: SearchWorkshopRef; cover_thumb_url: string | null; snippet?: string }[];
	entries: { id: number; title?: string; created_at: string; asset: { id: number; kind: string; field?: string; vehicle_type?: string; name: string }; workshop: SearchWorkshopRef; author?: CommentAuthor; snippet: string }[];
	comments: { id: number; created_at: string; is_reply: boolean; author?: CommentAuthor; asset?: { id: number; kind: string; name: string }; entry_id?: number; post_id?: number; workshop?: SearchWorkshopRef; snippet: string }[];
	posts: { id: number; created_at: string; author: CommentAuthor; workshop?: SearchWorkshopRef; cover_thumb_url: string | null; snippet: string }[];
	workshops: { slug: string; name: string; description: string; visibility: Visibility; logo_url: string | null; owner_handle?: string; owner_name?: string }[];
	people: { handle: string; display_name: string; bio: string; avatar_url?: string }[];
	has_more: boolean;
};
