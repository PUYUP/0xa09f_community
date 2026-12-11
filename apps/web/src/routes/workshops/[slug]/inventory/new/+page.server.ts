import { redirect } from '@sveltejs/kit';
import { mayAdd, saveNewItem } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

// Adding to the inventory: a tool or a part (repairs and projects have their own pages).
export const load: PageServerLoad = async ({ parent, url, params }) => {
	const { workshop } = await parent();
	mayAdd(workshop, `/workshops/${params.slug}/inventory`);
	// An old link for a device or project goes to its own page.
	const k = url.searchParams.get('kind');
	if (k === 'device') redirect(303, `/workshops/${params.slug}/repairs/new`);
	if (k === 'project') redirect(303, `/workshops/${params.slug}/projects/new`);
	return { kind: k === 'part' ? ('part' as const) : ('tool' as const) };
};

export const actions: Actions = { save: (event) => saveNewItem(event) };
