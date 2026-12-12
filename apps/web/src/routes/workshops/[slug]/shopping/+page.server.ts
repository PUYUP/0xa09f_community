import { error, fail } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type ShoppingItem } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

// What to buy: the parts the workshop's open repairs and projects still need
// beyond the stock (members only, like parts).
export const load: PageServerLoad = async ({ locals, params }) => {
	const r = await tryApi(() => api<{ items: ShoppingItem[] }>(locals, `${workshopApi(params.slug)}/shopping`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { items: r.value.items };
};

export const actions: Actions = {
	// "Bought": a part's stock goes up (the stock dialog; Take out works too).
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
	}
};
