import { redirect } from '@sveltejs/kit';
import { movedInventory } from '#lib/server/item-section.js';
import type { PageServerLoad } from './$types';

// The Inventory is two sections now, Tools and Parts: old links move there.
export const load: PageServerLoad = ({ params, url }) => redirect(301, movedInventory(params.slug, url));
