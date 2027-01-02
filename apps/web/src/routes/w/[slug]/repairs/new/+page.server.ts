import { mayAdd, saveNewItem, startVehicle } from '#lib/server/new-item.js';
import { workshopServices } from '#lib/server/workshop-services.js';
import type { Actions, PageServerLoad } from './$types';

// Add a repair: the form with its kind set.
// ?service=<id>: added from a service's page, with that service picked.
// ?part_of=<id>: added from a vehicle's page, as a part of it.
export const load: PageServerLoad = async ({ parent, params, locals, url }) => {
	const { workshop } = await parent();
	mayAdd(workshop, `/w/${params.slug}/repairs`);
	return { partOf: await startVehicle(locals, params.slug, url), services: await workshopServices(locals, params.slug), serviceId: Number(url.searchParams.get('service')) || 0 };
};

export const actions: Actions = { save: (event) => saveNewItem(event) };
