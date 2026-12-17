import { redirect } from '@sveltejs/kit';
import { api, movedTo, rethrowAsPageError, type PostTiles, type PublicProfile } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// Public: readable without signing in, like a public workshop.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	try {
		const handle = encodeURIComponent(params.handle);
		// ?before=<post id>: older posts, for "Show more posts" without JavaScript.
		const before = url.searchParams.get('before') ?? '';
		const qs = /^\d{1,18}$/.test(before) ? `?before=${before}` : '';
		const [profile, posts] = await Promise.all([
			api<PublicProfile>(locals, `/v1/profiles/${handle}`),
			api<PostTiles>(locals, `/v1/profiles/${handle}/posts${qs}`).catch(() => ({ posts: [], has_more: false }) as PostTiles)
		]);
		return { profile, posts };
	} catch (err) {
		// An old handle: the person's page under their handle now.
		const now = movedTo(err, 'handle');
		if (now) redirect(301, `/u/${encodeURIComponent(now)}`);
		rethrowAsPageError(err);
	}
};
