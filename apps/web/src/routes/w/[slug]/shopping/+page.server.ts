import { error, fail } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type CostSum, type ShoppingItem } from '#lib/server/api.js';
import { dialogStock } from '#lib/server/stock-form.js';
import type { Actions, PageServerLoad } from './$types';

// What to buy: the parts the workshop's open repairs and projects still need
// beyond the stock and those below the minimum kept (members only, like the
// stock), and what it should come to.
export const load: PageServerLoad = async ({ locals, params }) => {
	const r = await tryApi(() => api<{ items: ShoppingItem[]; estimate: CostSum }>(locals, `${workshopApi(params.slug)}/shopping`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { items: r.value.items, estimate: r.value.estimate };
};

export const actions: Actions = {
	// "Bought": a part's stock goes up (the stock dialog; Take out works too).
	partStock: async ({ request, locals, cookies }) => {
		const r = await dialogStock(locals, cookies, await request.formData());
		if (!r.ok) return fail(r.status, { stockError: r.message });
	}
};
