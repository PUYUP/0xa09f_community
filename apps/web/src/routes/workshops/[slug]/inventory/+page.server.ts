import { loadItemList } from '#lib/server/item-list.js';
import type { PageServerLoad } from './$types';

// Inventory: readable by anyone who can see the workshop (parts: members only).
export const load: PageServerLoad = async ({ locals, params, url }) => (await loadItemList(locals, params.slug, url, 'inventory'))!;
