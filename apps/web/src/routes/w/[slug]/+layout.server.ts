import { redirect } from '@sveltejs/kit';
import { api, movedTo, rethrowAsPageError, type Workshop, workshopApi } from '#lib/server/api.js';
import { movedItem } from '#lib/server/asset-load.js';
import { workshopBackLink } from '#lib/server/workshop-back.js';
import type { LayoutServerLoad } from './$types';

// Public and "a09f members" workshops are readable without being a member,
// so this does not require a login; the API decides what the caller sees.
export const load: LayoutServerLoad = async ({ locals, params, cookies, url, depends }) => {
	// Counts in its menu change from its pages (a quick log written): invalidate('app:workshop').
	depends('app:workshop');
	let workshop: Workshop;
	try {
		workshop = await api<Workshop>(locals, workshopApi(params.slug));
	} catch (err) {
		// An old handle: the same page under the workshop's handle now.
		const now = movedTo(err, 'slug');
		if (now) {
			const rest = url.pathname.slice(`/w/${params.slug}`.length);
			redirect(301, `/w/${encodeURIComponent(now)}${rest}${url.search}`);
		}
		// An item that left a workshop this visitor may not look at.
		const item = await movedItem(locals, url);
		if (item) redirect(302, item);
		rethrowAsPageError(err);
	}
	return { workshop, back: workshopBackLink(cookies, Boolean(workshop.my_role)) };
};
