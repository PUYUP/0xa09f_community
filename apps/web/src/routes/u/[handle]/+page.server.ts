import { redirect } from '@sveltejs/kit';
import { api, movedTo, rethrowAsPageError, type PublicProfile } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// Public: readable without signing in, like a public workshop.
export const load: PageServerLoad = async ({ locals, params }) => {
	try {
		return { profile: await api<PublicProfile>(locals, `/v1/profiles/${encodeURIComponent(params.handle)}`) };
	} catch (err) {
		// An old handle: the person's page under their handle now.
		const now = movedTo(err, 'handle');
		if (now) redirect(301, `/u/${encodeURIComponent(now)}`);
		rethrowAsPageError(err);
	}
};
