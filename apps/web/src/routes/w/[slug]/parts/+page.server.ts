import { error } from '@sveltejs/kit';
import { loadItemList } from '#lib/server/item-list.js';
import type { PageServerLoad } from './$types';

// Parts: the workshop's people only, even in a public workshop.
export const load: PageServerLoad = async ({ locals, params, url, parent }) => {
	const { workshop } = await parent();
	if (!workshop.my_role) error(404, 'Not found');
	return (await loadItemList(locals, params.slug, url, 'parts'))!;
};
