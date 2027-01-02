import { mayAdd, saveNewItem, startVehicle } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

// Add a project: the form with its kind set.
// ?part_of=<id>: added from a vehicle's page, as a part of it.
export const load: PageServerLoad = async ({ parent, params, locals, url }) => {
	const { workshop } = await parent();
	mayAdd(workshop, `/w/${params.slug}/projects`);
	return { partOf: await startVehicle(locals, params.slug, url) };
};

export const actions: Actions = { save: (event) => saveNewItem(event) };
