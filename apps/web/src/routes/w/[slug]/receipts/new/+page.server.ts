import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Receipt, type ShoppingItem } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { mayAdd } from '#lib/server/new-item.js';
import { receiptOf } from '#lib/server/receipt-form.js';
import type { Actions, PageServerLoad } from './$types';

// A receipt to add; the shopping list's parts are offered first.
export const load: PageServerLoad = async ({ locals, params, parent }) => {
	const { workshop } = await parent();
	if (!workshop.my_role) error(404, 'Not found');
	mayAdd(workshop, `/w/${params.slug}/receipts`);
	const r = await tryApi(() => api<{ items: ShoppingItem[] }>(locals, `${workshopApi(params.slug)}/shopping`));
	return { toBuy: r.ok ? r.value.items : [], today: new Date().toISOString().slice(0, 10) };
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const { error: bad, values, body } = receiptOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		const r = await tryApi(() => api<Receipt>(locals, `${workshopApi(params.slug)}/receipts`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		const n = r.value.lines.reduce((sum, l) => sum + l.quantity, 0);
		flash(cookies, `Receipt added. ${n} ${n === 1 ? 'piece' : 'pieces'} went into the stock.`);
		redirect(303, `/w/${params.slug}/receipts/${r.value.id}`);
	}
};
