import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Receipt, type ShoppingItem } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { mayAdd } from '#lib/server/new-item.js';
import { receiptOf } from '#lib/server/receipt-form.js';
import { loadReceipt } from '#lib/server/receipt-load.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, parent }) => {
	const [{ workshop }, receipt, list] = await Promise.all([
		parent(),
		loadReceipt(locals, params.slug, params.rid),
		tryApi(() => api<{ items: ShoppingItem[] }>(locals, `${workshopApi(params.slug)}/shopping`))
	]);
	mayAdd(workshop, `/w/${params.slug}/receipts/${params.rid}`);
	return { receipt, toBuy: list.ok ? list.value.items : [] };
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const { error: bad, values, body } = receiptOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		if (!/^\d{1,18}$/.test(params.rid)) return fail(404, { error: 'Receipt not found.', values });
		const r = await tryApi(() => api<Receipt>(locals, `${workshopApi(params.slug)}/receipts/${params.rid}`, { method: 'PUT', body: { ...body, files: [] } }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		flash(cookies, 'Receipt saved.');
		redirect(303, `/w/${params.slug}/receipts/${params.rid}`);
	}
};
