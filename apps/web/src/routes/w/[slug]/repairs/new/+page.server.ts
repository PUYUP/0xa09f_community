import { mayAdd, saveNewItem } from '#lib/server/new-item.js';
import { workshopServices } from '#lib/server/workshop-services.js';
import type { Actions, PageServerLoad } from './$types';

// Add a repair: the form with its kind set.
// ?service=<id>: added from a service's page, with that service picked.
export const load: PageServerLoad = async ({ parent, params, locals, url }) => {
	const { workshop } = await parent();
	mayAdd(workshop, `/w/${params.slug}/repairs`);
	return { services: await workshopServices(locals, params.slug), serviceId: Number(url.searchParams.get('service')) || 0 };
};

export const actions: Actions = { save: (event) => saveNewItem(event) };
