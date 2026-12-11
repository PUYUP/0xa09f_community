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
		if (!Number.isInteger(amount) || amount <= 0) return fail(400, { stockError: 'Enter how many, a whole number above 0.' });
		const r = await tryApi(() =>
			api<{ quantity: number }>(locals, `/v1/assets/${params.id}/stock`, { method: 'POST', body: { delta: sign * amount, reason } })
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
