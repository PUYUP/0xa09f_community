import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type Receipt, type ShoppingItem } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { mayAdd } from '#lib/server/new-item.js';
import { receiptOf, type BoughtFor } from '#lib/server/receipt-form.js';
import type { Actions, PageServerLoad } from './$types';

// A receipt to add; the shopping list's parts are offered first. ?for=<id>: bought for that repair or project.
export const load: PageServerLoad = async ({ locals, params, parent, url }) => {
	const { workshop } = await parent();
	if (!workshop.my_role) error(404, 'Not found');
	mayAdd(workshop, `/w/${params.slug}/receipts`);
	const forId = url.searchParams.get('for') ?? '';
	const [r, item] = await Promise.all([
		tryApi(() => api<{ items: ShoppingItem[] }>(locals, `${workshopApi(params.slug)}/shopping`)),
		/^\d{1,18}$/.test(forId) ? tryApi(() => api<Asset>(locals, `/v1/assets/${forId}`)) : undefined
	]);
	const boughtFor: BoughtFor | null = item?.ok && item.value.jobs && item.value.workshop?.slug === params.slug ? { id: item.value.id, name: item.value.name, kind: item.value.kind, status: item.value.status ?? '' } : null;
	return { boughtFor, toBuy: r.ok ? r.value.items : [], today: new Date().toISOString().slice(0, 10) };
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const { error: bad, values, body } = receiptOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		const r = await tryApi(() => api<Receipt>(locals, `${workshopApi(params.slug)}/receipts`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		const n = r.value.lines.length;
		flash(cookies, `Receipt added. ${n} ${n === 1 ? 'part' : 'parts'} went into the stock.`);
		redirect(303, `/w/${params.slug}/receipts/${r.value.id}`);
	}
};
