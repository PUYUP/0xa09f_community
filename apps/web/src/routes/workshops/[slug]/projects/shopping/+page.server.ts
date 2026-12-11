import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type ShoppingItem } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// What to buy: the parts the workshop's open projects still need beyond the
// stock (members only, like parts).
export const load: PageServerLoad = async ({ locals, params }) => {
	const r = await tryApi(() => api<{ items: ShoppingItem[] }>(locals, `${workshopApi(params.slug)}/shopping`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { items: r.value.items };
};
