import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params }) => ({
	asset: await loadAsset(locals, params.slug, params.id)
});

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
		const data = await request.formData();
		// Parts used: repeated part_id / part_qty fields, one pair per part.
		const qty = data.getAll('part_qty').map(Number);
		const parts = data
			.getAll('part_id')
			.map((id, i) => ({ part_id: Number(id), quantity: qty[i] }))
			.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0);
		// Photos: photo_key / photo_caption pairs, in order.
		const photo_keys = data.getAll('photo_key').map(String);
		const photo_captions = data.getAll('photo_caption').map(String);
		const body = { body: String(data.get('body') ?? '').trim(), status: String(data.get('status') ?? ''), parts, photo_keys, photo_captions };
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
		flash(cookies, 'Removed from the inventory.');
		redirect(303, `/workshops/${params.slug}/inventory`);
	}
};

function unitBody(data: FormData) {
	const text = (k: string) => String(data.get(k) ?? '').trim();
	return { label: text('label'), serial: text('serial'), condition: text('condition'), condition_note: text('condition_note') };
}
