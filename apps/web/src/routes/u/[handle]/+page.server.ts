import { api, rethrowAsPageError, type PublicProfile } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// Public: readable without signing in, like a public workshop.
export const load: PageServerLoad = async ({ locals, params }) => {
	try {
		return { profile: await api<PublicProfile>(locals, `/v1/profiles/${encodeURIComponent(params.handle)}`) };
	} catch (err) {
		rethrowAsPageError(err);
	}
};
