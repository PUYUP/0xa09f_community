import { mayAdd, saveNewItem } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

// Add a project: the form with its kind set.
export const load: PageServerLoad = async ({ parent, params }) => {
	const { workshop } = await parent();
	mayAdd(workshop, `/workshops/${params.slug}/projects`);
	return {};
};

export const actions: Actions = { save: (event) => saveNewItem(event) };
