import { api, rethrowAsPageError, type Workshop, workshopApi } from '#lib/server/api.js';
import { workshopBackLink } from '#lib/server/workshop-back.js';
import type { LayoutServerLoad } from './$types';

// Public and "a09f members" workshops are readable without being a member,
// so this does not require a login; the API decides what the caller sees.
export const load: LayoutServerLoad = async ({ locals, params, cookies }) => {
	let workshop: Workshop;
	try {
		workshop = await api<Workshop>(locals, workshopApi(params.slug));
	} catch (err) {
		rethrowAsPageError(err);
	}
	return { workshop, back: workshopBackLink(cookies, Boolean(workshop.my_role)) };
};
