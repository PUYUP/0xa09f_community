import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, type TagPage } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { withField } from '#lib/server/field.js';
import { tagQuery } from '#lib/server/tags.js';
import type { Actions, PageServerLoad } from './$types';

// Everything tagged #name: items, logbook entries and discussions the reader may see.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const name = params.name.toLowerCase();
	if (name !== params.name) redirect(301, `/tags/${encodeURIComponent(name)}${url.search}`);
	try {
		const tag = await api<TagPage>(locals, `/v1/tags/${encodeURIComponent(name)}?${withField(locals, tagQuery(url))}`);
		return { tag };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
