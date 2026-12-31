import { redirect } from '@sveltejs/kit';
import { movedInventory } from '#lib/server/item-section.js';
import type { PageServerLoad } from './$types';

// Adding a tool or a part has a page in each section now: old links move there.
export const load: PageServerLoad = ({ params, url }) => redirect(301, movedInventory(params.slug, url, '/new'));
