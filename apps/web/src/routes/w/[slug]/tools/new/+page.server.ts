import { mayAdd, saveNewItem } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

// Add a tool: the form with its kind set.
export const load: PageServerLoad = async ({ parent, params }) => {
	const { workshop } = await parent();
	mayAdd(workshop, `/w/${params.slug}/tools`);
	return {};
};

export const actions: Actions = { save: (event) => saveNewItem(event) };
