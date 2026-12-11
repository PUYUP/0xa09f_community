import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type LogEntry, type LogPhoto, type PartUsed, type StockMovement, type ToolUse } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { flash } from '#lib/server/flash.js';
import { logEntryBody } from '#lib/server/log-form.js';
import { inSection } from '#lib/server/item-section.js';
import type { Actions, PageServerLoad } from './$types';

// The detail has the first page of each long list. A link to an older page
// (?log_before=, ?log_from= for an entry, ?photos_before=, ?stock_before=,
// ?parts_before=; "Show older" without JavaScript, or a link to an old
// entry) gets that page instead, and says so (`older`).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	const older = { log: false, photos: false, stock: false, parts: false, used: false };
	const idParam = (k: string) => {
		const v = url.searchParams.get(k) ?? '';
		return /^\d{1,18}$/.test(v) ? v : '';
	};
	const page = <T>(path: string, qs: Record<string, string>) =>
		tryApi(() => api<T & { has_more: boolean }>(locals, `/v1/assets/${asset.id}/${path}?${new URLSearchParams(qs)}`));

	const logBefore = idParam('log_before'), logFrom = idParam('log_from');
	if (logBefore || logFrom) {
		const r = await page<{ entries: LogEntry[] }>('log', logFrom ? { from: logFrom } : { before: logBefore });
		if (r.ok) [asset.log, asset.log_has_more, older.log] = [r.value.entries, r.value.has_more, true];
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
	return { asset, older };
};

export const actions: Actions = {
	// Parts: "Add" or "Use" a number of them, with an optional reason.
	stock: async ({ request, locals, params }) => {
		const data = await request.formData();
		const amount = Number(data.get('amount'));
		const sign = data.get('direction') === 'out' ? -1 : 1;
		const reason = String(data.get('reason') ?? '').trim();
		// Using parts: for which device (optional; ignored when adding).
		const device = Number(data.get('device_id') ?? 0);
		const device_id = sign < 0 && Number.isInteger(device) && device > 0 ? device : undefined;
		if (!Number.isInteger(amount) || amount <= 0) return fail(400, { stockError: 'Enter how many, a whole number above 0.' });
		const r = await tryApi(() =>
			api<{ quantity: number }>(locals, `/v1/assets/${params.id}/stock`, { method: 'POST', body: { delta: sign * amount, reason, device_id } })
		);
		if (!r.ok) return fail(r.status, { stockError: r.message });
		return { stockSaved: true };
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

	// Projects: the bill of materials.
	addBom: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const qty = data.getAll('part_qty').map(Number);
		const lines = data
			.getAll('part_id')
			.map((id, i) => ({ part_id: Number(id), quantity: qty[i] }))
			.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0);
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bom`, { method: 'POST', body: { lines } }));
		if (!r.ok) return fail(r.status, { bomError: r.message });
		flash(cookies, lines.length === 1 ? 'Added to the bill of materials.' : `${lines.length} parts added to the bill of materials.`);
	},

	setBom: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('line_id'));
		// The stepper's - / + buttons send step (-1 / 1) without JavaScript.
		const quantity = Math.max(1, Math.trunc(Number(data.get('quantity'))) + (Number(data.get('step')) || 0));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bom/${id}`, { method: 'PATCH', body: { quantity } }));
		if (!r.ok) return fail(r.status, { bomError: r.message, bomLine: id });
		flash(cookies, 'Saved.');
	},

	// From the BOM: a part's stock, in a dialog (Add or Take out).
	partStock: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const part = Number(data.get('part_id'));
		const amount = Number(data.get('amount'));
		const sign = data.get('direction') === 'out' ? -1 : 1;
		const reason = String(data.get('reason') ?? '').trim().slice(0, 200);
		if (!Number.isInteger(part) || part <= 0) return fail(400, { stockError: 'Choose a part.' });
		if (!Number.isInteger(amount) || amount <= 0) return fail(400, { stockError: 'Enter how many, a whole number above 0.' });
		const r = await tryApi(() => api<{ quantity: number }>(locals, `/v1/assets/${part}/stock`, { method: 'POST', body: { delta: sign * amount, reason } }));
		if (!r.ok) return fail(r.status, { stockError: r.message });
		flash(cookies, `${sign > 0 ? 'Added' : 'Took out'} ${amount}. ${r.value.quantity} in stock now.`);
	},

	deleteBom: async ({ request, locals, params, cookies }) => {
		const id = Number((await request.formData()).get('line_id'));
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bom/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { bomError: r.message });
		flash(cookies, 'Removed from the bill of materials.');
	},

	// Documents: a link (uploads go through ./documents).
	addLink: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const body = { title: String(data.get('title') ?? '').trim(), url: String(data.get('url') ?? '').trim() };
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/documents`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { docError: r.message, docValues: body });
		flash(cookies, 'Link added.');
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
		flash(cookies, 'Added to the logbook.');
	},

	updateLog: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(data.get('entry_id'));
		const r = await tryApi(() =>
			api(locals, `/v1/assets/${params.id}/log/${id}`, {
				method: 'PATCH',
				body: {
					body: String(data.get('body') ?? '').trim(),
					photo_keys: data.getAll('photo_key').map(String),
					photo_captions: data.getAll('photo_caption').map(String),
					// captions of the photos already there: caption_<photo id>
					captions: [...data.keys()]
						.filter((k) => /^caption_\d+$/.test(k))
						.map((k) => ({ id: Number(k.slice(8)), caption: String(data.get(k) ?? '') })),
					// devices: the status the entry records ("" none)
					...(data.has('status') ? { status: String(data.get('status') ?? '') } : {}),
					// all the tools the entry used, when the editor showed them
					...(data.has('tools_edited') ? { tool_ids: data.getAll('tool_id').map(Number).filter((n) => Number.isInteger(n) && n > 0) } : {}),
					// all the parts the entry used, when the editor showed them
					...(data.has('parts_edited')
						? {
								parts: data
									.getAll('part_id')
									.map((id, i) => ({ part_id: Number(id), quantity: Number(data.getAll('part_qty')[i]) }))
									.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0)
							}
						: {})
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
		flash(cookies, params.section === 'inventory' ? 'Removed from the inventory.' : 'Removed.');
		redirect(303, `/workshops/${params.slug}/${params.section}`);
	}
};

function unitBody(data: FormData) {
	const text = (k: string) => String(data.get(k) ?? '').trim();
	return { label: text('label'), serial: text('serial'), condition: text('condition'), condition_note: text('condition_note') };
}
