import { api, rethrowAsPageError, type Workshop } from '#lib/server/api.js';
import type { LayoutServerLoad } from './$types';

// Public and "a09f members" workshops are readable without being a member,
// so this does not require a login; the API decides what the caller sees.
export const load: LayoutServerLoad = async ({ locals, params }) => {
	try {
		return { workshop: await api<Workshop>(locals, `/v1/workshops/${params.slug}`) };
	} catch (err) {
		rethrowAsPageError(err);
	}
};
