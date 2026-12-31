import { loadItemList } from '#lib/server/item-list.js';
import type { PageServerLoad } from './$types';

// Tools: readable by anyone who can see the workshop.
export const load: PageServerLoad = async ({ locals, params, url }) => (await loadItemList(locals, params.slug, url, 'tools'))!;
