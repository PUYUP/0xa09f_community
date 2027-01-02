import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Asset, type Checklist, type ChecklistStarts, type JobTemplate, type ReadingSheet, type ReadingStarts, type Thread, type LogEntry, type LogPhoto, type PartUsed, type StockMovement, type ToolUse } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { flash } from '#lib/server/flash.js';
import { BAD_QUANTITY, dialogStock, moveStock, priceOf } from '#lib/server/stock-form.js';
import { parseQuantity, quantityText, stepped } from '#lib/units.js';
import { headingOf, logEntryBody, neededOf, odometerOf, partLinesOf, workOf } from '#lib/server/log-form.js';
import { jobActions } from '#lib/server/job-actions.js';
import { sheetActions } from '#lib/server/sheet-actions.js';
import { calibrationActions } from '#lib/server/calibration-actions.js';
import { bagActions, originalityActions, pieceActions, sentOutActions } from '#lib/server/vehicle-actions.js';
import { inSection } from '#lib/server/item-section.js';
import { commentActions } from '#lib/server/comment-actions.js';
import type { BagList } from '#lib/vehicle/bags.js';
import type { Actions, PageServerLoad } from './$types';

// The tabs beside the first one (the logbook, or a part's stock).
const tabs = new Set(['used', 'jobs', 'readings', 'parts', 'bom', 'bags', 'originality', 'costs', 'photos', 'discussion', 'details']);

// The detail has the first page of each long list. A link to an older page
// (?log_before=, ?log_from= for an entry, ?photos_before=, ?stock_before=,
// ?parts_before=; "Show older" without JavaScript, or a link to an old
// entry) gets that page instead, and says so (`older`).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	const older = { log: false, photos: false, stock: false, parts: false, used: false };
	const idParam = (k: string) => {
		const v = url.searchParams.get(k) ?? '';
		return /^\d{1,18}$/.test(v) ? v : '';
	};
	const page = <T>(path: string, qs: Record<string, string>) =>
		tryApi(() => api<T & { has_more: boolean }>(locals, `/v1/assets/${asset.id}/${path}?${new URLSearchParams(qs)}`));

	// ?job=<id>: that job's entries only (a job that is gone: all of them).
	const logBefore = idParam('log_before'), logFrom = idParam('log_from');
	const job = (asset.jobs ?? []).find((j) => String(j.id) === idParam('job'))?.id ?? 0;
	if (logBefore || logFrom || job) {
		const r = await page<{ entries: LogEntry[] }>('log', { ...(logFrom ? { from: logFrom } : logBefore ? { before: logBefore } : {}), ...(job ? { job: String(job) } : {}) });
		if (r.ok) [asset.log, asset.log_has_more, older.log] = [r.value.entries, r.value.has_more, !!(logBefore || logFrom)];
	}
	const photosBefore = idParam('photos_before');
	if (photosBefore) {
		const r = await page<{ photos: LogPhoto[] }>('log/photos', { before: photosBefore });
		if (r.ok) [asset.log_photos, asset.log_photos_has_more, older.photos] = [r.value.photos, r.value.has_more, true];
	}
	const stockBefore = idParam('stock_before');
	if (stockBefore) {
		const r = await page<{ stock: StockMovement[] }>('stock', { before: stockBefore });
		if (r.ok) [asset.stock, asset.stock_has_more, older.stock] = [r.value.stock, r.value.has_more, true];
	}
	const partsBefore = idParam('parts_before');
	if (partsBefore) {
		const r = await page<{ parts_used: PartUsed[] }>('parts-used', { before: partsBefore });
		if (r.ok) [asset.parts_used, asset.parts_used_has_more, older.parts] = [r.value.parts_used, r.value.has_more, true];
	}
	const usedBefore = idParam('used_before');
	if (usedBefore) {
		const r = await page<{ used_in: ToolUse[] }>('used-in', { before: usedBefore });
		if (r.ok) [asset.used_in, asset.used_in_has_more, older.used] = [r.value.used_in, r.value.has_more, true];
	}
	// A part opened from a job's list of parts or the shopping list (?for=<id>):
	// "Used for" starts at that repair or project.
	let usedFor: { id: number; name: string; status: string; kind: string } | null = null;
	const forId = asset.kind === 'part' ? idParam('for') : '';
	if (forId) {
		const r = await tryApi(() => api<Asset>(locals, `/v1/assets/${forId}`));
		if (r.ok && r.value.workshop?.slug === params.slug && (r.value.kind === 'device' || r.value.kind === 'project'))
			usedFor = { id: r.value.id, name: r.value.name, status: r.value.status ?? '', kind: r.value.kind };
	}
	// The Discussion tab (repairs, projects): its comments, when it is open.
	let thread: Thread | null = null;
	if (url.searchParams.get('tab') === 'discussion' && asset.discussion !== undefined) {
		const sort = url.searchParams.get('sort') === 'new' ? '&sort=new' : '';
		const r = await tryApi(() => api<Thread>(locals, `/v1/assets/${asset.id}/comments?entry=0${sort}`));
		if (r.ok) thread = r.value;
	}
	const more = async <T>(path: string) => {
		const r = await tryApi(() => api<T>(locals, path));
		return r.ok ? r.value : null;
	};
	const mine = `/v1/assets/${asset.id}`;
	// The Jobs tab: its checklists, and what jobs and checklists can start from.
	let templates: JobTemplate[] = [];
	let checklists: Checklist[] = [], checklistStarts: ChecklistStarts | null = null;
	if (url.searchParams.get('tab') === 'jobs' && asset.jobs) {
		const [ready, lists, starts] = await Promise.all([
			asset.can_edit ? more<{ templates: JobTemplate[] }>(`/v1/job-templates?${new URLSearchParams({ kind: asset.kind, field: asset.field, vehicle: asset.vehicle_type ?? '' })}`) : null,
			asset.checklists_total ? more<{ checklists: Checklist[] }>(`${mine}/checklists`) : null,
			asset.can_edit ? more<ChecklistStarts>(`${mine}/checklists/start`) : null
		]);
		templates = ready?.templates ?? [];
		checklists = lists?.checklists ?? [];
		checklistStarts = starts;
	}
	// The Readings tab: its sheets, and what a new one can start from.
	let sheets: ReadingSheet[] = [], sheetStarts: ReadingStarts | null = null;
	if (url.searchParams.get('tab') === 'readings') {
		const [all, starts] = await Promise.all([
			asset.readings_total ? more<{ sheets: ReadingSheet[] }>(`${mine}/readings`) : null,
			asset.can_edit && asset.kind !== 'part' ? more<ReadingStarts>(`${mine}/readings/start`) : null
		]);
		sheets = all?.sheets ?? [];
		sheetStarts = starts;
	} else if (asset.readings_total && asset.documents === undefined && !tabs.has(url.searchParams.get('tab') ?? '')) {
		// Visitors: under the logbook too (the page a search leads to).
		sheets = (await more<{ sheets: ReadingSheet[] }>(`${mine}/readings`))?.sheets ?? [];
	} else if (asset.kind === 'tool' && asset.can_edit && asset.readings_total) {
		// A calibration can say which sheet holds what was measured.
		sheets = (await more<{ sheets: ReadingSheet[] }>(`${mine}/readings`))?.sheets ?? [];
	}
	// A vehicle's Bags tab: what came off it, and what is sent out.
	const inBags = url.searchParams.get('tab') === 'bags' && asset.bags ? await more<BagList>(`${mine}/bags`) : null;
	return { asset, older, inBags, usedFor, thread, job, templates, checklists, checklistStarts, sheets, sheetStarts };
};

export const actions: Actions = {
	// Comments (the Discussion tab) and ❤ on its logbook entries.
	...commentActions,
	// Jobs and costs (their tabs).
	...jobActions,
	// Readings and checklists.
	...sheetActions,
	...calibrationActions,
	// A vehicle in pieces: bags, what is sent out, how original its parts are.
	...bagActions,
	...sentOutActions,
	...originalityActions,
	...pieceActions,
	// Help wanted: ask about one problem (a thread in the discussion; up to 3
	// open), change what is asked, close one (solved or no longer needed).
	askHelp: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const note = String(data.get('note') ?? '').trim();
		const rid = Number(data.get('request_id')) || 0;
		if (!note) return fail(400, { helpError: 'Say what you are stuck on, so people know how to help.', helpNote: note, helpFor: rid });
		const r = await tryApi(() =>
			rid ? api(locals, `/v1/help/${rid}`, { method: 'PATCH', body: { note } }) : api(locals, `/v1/assets/${params.id}/help`, { method: 'POST', body: { note } })
		);
		if (!r.ok) return fail(r.status, { helpError: r.message, helpNote: note, helpFor: rid });
		flash(cookies, rid ? 'Saved.' : 'Asked for help. It is in the discussion and on the Needs help list.');
	},
	solveHelp: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const outcome = data.get('outcome') === 'withdrawn' ? 'withdrawn' : 'solved';
		const r = await tryApi(() => api(locals, `/v1/help/${Number(data.get('request_id')) || 0}?outcome=${outcome}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, outcome === 'solved' ? 'Marked as solved. Well done!' : 'No longer asking for help with that.');
	},

	// Parts: "Add" or "Use" a number of them, with an optional reason.
	stock: async ({ request, locals, params }) => {
		const data = await request.formData();
		// Using parts: for which device (optional; ignored when adding).
		const device = Number(data.get('device_id') ?? 0);
		const r = await moveStock(locals, Number(params.id), data, Number.isInteger(device) && device > 0 ? device : undefined);
		if (!r.ok) return fail(r.status, { stockError: r.message });
		return { stockSaved: true };
	},

	// What parts added earlier cost: recorded, corrected, or taken off again.
	setPrice: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('movement_id'));
		const price = priceOf(data);
		const no = (status: number, priceError: string) => fail(status, { priceError, priceFor: id });
		if (price.error) return no(400, price.error);
		if (price.body.cost === null) return no(400, 'Enter what you paid for them, all together.');
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/stock/${id}`, { method: 'PATCH', body: price.body }));
		if (!r.ok) return no(r.status, r.message);
		flash(cookies, 'Price saved.');
	},
	removePrice: async ({ request, locals, params, cookies }) => {
		const id = Number((await request.formData()).get('movement_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/stock/${id}`, { method: 'PATCH', body: { cost: null, shop: '' } }));
		if (!r.ok) return fail(r.status, { priceError: r.message, priceFor: id });
		flash(cookies, 'Price removed.');
	},

	// Tools: their physical units.
	addUnit: async ({ request, locals, params }) => {
		const body = unitBody(await request.formData());
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/units`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { unitError: r.message, unitId: 0 });
		return { unitSaved: 'added' };
	},

	updateUnit: async ({ request, locals, params }) => {
		const data = await request.formData();
		const id = Number(data.get('unit_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/units/${id}`, { method: 'PATCH', body: unitBody(data) }));
		if (!r.ok) return fail(r.status, { unitError: r.message, unitId: id });
		return { unitSaved: id };
	},

	deleteUnit: async ({ request, locals, params }) => {
		const id = Number((await request.formData()).get('unit_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/units/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { unitError: r.message, unitId: id });
	},

	// Repairs and projects: the parts they need (a project's BOM, a repair's parts needed).
	addBom: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const qty = data.getAll('part_qty').map((n) => parseQuantity(n) || -1);
		const lines = data
			.getAll('part_id')
			.map((id, i) => ({ part_id: Number(id), quantity: qty[i] }))
			.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0);
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bom`, { method: 'POST', body: { lines, job_id: Number(data.get('job_id')) || 0 } }));
		if (!r.ok) return fail(r.status, { bomError: r.message });
		flash(cookies, lines.length === 1 ? 'Added to the list of parts.' : `${lines.length} parts added to the list.`);
	},

	setBom: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('line_id'));
		// Where it goes, for which job (their own little forms), or how many: the stepper's - / + send step (-1 / 1) without JavaScript.
		const body = data.has('note')
			? { note: String(data.get('note') ?? '').trim() }
			: data.has('job_id')
			? { job_id: Number(data.get('job_id')) || 0 }
			: { quantity: data.has('step') ? stepped(Number(data.get('quantity')), data.get('step') === '-1' ? -1 : 1, String(data.get('unit') ?? ''), 100_000) : parseQuantity(data.get('quantity')) || -1 };
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bom/${id}`, { method: 'PATCH', body }));
		if (!r.ok) return fail(r.status, { bomError: r.message, bomLine: id });
		flash(cookies, 'Saved.');
	},

	// From a job's list of parts: "Use N", taken from the stock for this repair or project.
	usePart: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const part = Number(data.get('part_id'));
		const amount = parseQuantity(data.get('amount'));
		const unit = String(data.get('unit') ?? '');
		if (!Number.isInteger(part) || part <= 0) return fail(400, { bomError: 'Choose a part.' });
		if (!amount) return fail(400, { bomError: BAD_QUANTITY });
		const r = await tryApi(() =>
			api<{ quantity: number }>(locals, `/v1/assets/${part}/stock`, { method: 'POST', body: { delta: -amount, reason: '', device_id: Number(params.id), job_id: Number(data.get('job_id')) || 0 } })
		);
		if (!r.ok) return fail(r.status, { bomError: r.message });
		flash(cookies, `Used ${quantityText(amount, unit)}. ${quantityText(r.value.quantity, unit)} left in stock.`);
	},

	// From the BOM: a part's stock, in a dialog (Add, with its price, or Take out).
	partStock: async ({ request, locals, cookies }) => {
		const r = await dialogStock(locals, cookies, await request.formData());
		if (!r.ok) return fail(r.status, { stockError: r.message });
	},

	deleteBom: async ({ request, locals, params, cookies }) => {
		const id = Number((await request.formData()).get('line_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bom/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { bomError: r.message });
		flash(cookies, 'Removed from the list of parts.');
	},

	// Documents: a link (uploads go through ./documents).
	addLink: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const body = { title: String(data.get('title') ?? '').trim(), url: String(data.get('url') ?? '').trim(), public: data.get('public') === '1' };
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/documents`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { docError: r.message, docValues: body });
		flash(cookies, 'Link added.');
	},

	// Whether visitors see a link too.
	showDocument: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const show = data.get('public') === '1';
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/documents/${Number(data.get('document_id'))}`, { method: 'PATCH', body: { public: show } }));
		if (!r.ok) return fail(r.status, { docError: r.message });
		flash(cookies, show ? 'Visitors see this link now.' : 'Only people in the workshop see this link now.');
	},

	deleteDocument: async ({ request, locals, params, cookies }) => {
		const id = Number((await request.formData()).get('document_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/documents/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { docError: r.message });
		flash(cookies, 'Document removed.');
	},

	// Devices and tools: the logbook.
	addLog: async ({ request, locals, params, cookies }) => {
		const body = logEntryBody(await request.formData());
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/log`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { logError: r.message, logId: 0 });
		flash(cookies, 'Saved to the logbook.');
	},

	// How a repair ended, and its symptom, cause and fix.
	setOutcome: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const body = Object.fromEntries(['outcome', 'reason', 'symptom', 'cause', 'fix'].filter((k) => data.has(k)).map((k) => [k, String(data.get(k))]));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/outcome`, { method: 'PUT', body }));
		if (!r.ok) return fail(r.status, { outcomeError: r.message });
		flash(cookies, 'Repair summary saved.');
	},

	// Working notes: one more line (and photo), take one back, discard them.
	addNote: async ({ request, locals, params }) => {
		const data = await request.formData();
		const r = await tryApi(() =>
			api(locals, `/v1/assets/${params.id}/notes`, {
				method: 'POST',
				body: { body: String(data.get('body') ?? ''), photo_key: String(data.get('photo_key') ?? '') }
			})
		);
		if (!r.ok) return fail(r.status, { noteError: r.message });
	},
	deleteNote: async ({ request, locals }) => {
		const id = Number((await request.formData()).get('note_id')) || 0;
		const r = await tryApi(() => api(locals, `/v1/notes/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { noteError: r.message });
	},
	discardNotes: async ({ request, locals, cookies }) => {
		const id = Number((await request.formData()).get('draft_id')) || 0;
		const r = await tryApi(() => api(locals, `/v1/drafts/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { noteError: r.message });
		flash(cookies, 'Working notes discarded.');
	},

	updateLog: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('entry_id'));
		const r = await tryApi(() =>
			api(locals, `/v1/assets/${params.id}/log/${id}`, {
				method: 'PATCH',
				body: {
					body: String(data.get('body') ?? '').trim(),
					...(data.has('heading_edited') ? headingOf(data) : {}),
					...(data.has('work_edited') ? workOf(data) : {}),
					...odometerOf(data),
					photo_keys: data.getAll('photo_key').map(String),
					photo_captions: data.getAll('photo_caption').map(String),
					attachment_keys: data.getAll('attachment_key').map(String),
					attachment_names: data.getAll('attachment_name').map(String),
					// captions of the photos already there: caption_<photo id>
					captions: [...data.keys()]
						.filter((k) => /^caption_\d+$/.test(k))
						.map((k) => ({ id: Number(k.slice(8)), caption: String(data.get(k) ?? '') })),
					// devices: the status the entry records ("" none)
					...(data.has('status') ? { status: String(data.get('status') ?? '') } : {}),
					// all the tools the entry used, when the editor showed them
					...(data.has('tools_edited') ? { tool_ids: data.getAll('tool_id').map(Number).filter((n) => Number.isInteger(n) && n > 0) } : {}),
					// all the parts the entry used, when the editor showed them
					...(data.has('parts_edited') ? { parts: partLinesOf(data) } : {}),
					// all the parts it found needed, when the editor showed them
					...(data.has('needed_edited') ? { needed: neededOf(data) } : {})
				}
			})
		);
		if (!r.ok) return fail(r.status, { logError: r.message, logId: id });
		flash(cookies, 'Logbook entry saved.');
	},

	deleteLogPhoto: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('entry_id'));
		const photo = Number(data.get('photo_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/log/${id}/photos/${photo}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { logError: r.message, logId: id });
		flash(cookies, 'Photo removed from the entry.');
	},

	deleteLogAttachment: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('entry_id'));
		const attachment = Number(data.get('attachment_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/log/${id}/attachments/${attachment}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { logError: r.message, logId: id });
		flash(cookies, 'Attachment removed from the entry.');
	},

	deleteLog: async ({ request, locals, params, cookies }) => {
		const id = Number((await request.formData()).get('entry_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/log/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { logError: r.message, logId: id });
		flash(cookies, 'Logbook entry removed.');
	},

	delete: async ({ locals, params, cookies }) => {
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		// Back to the list it was in (the section of the address).
		flash(cookies, 'Removed.');
		redirect(303, `/w/${params.slug}/${params.section}`);
	}
};

function unitBody(data: FormData) {
	const text = (k: string) => String(data.get(k) ?? '').trim();
	return { label: text('label'), serial: text('serial'), condition: text('condition'), condition_note: text('condition_note') };
}
