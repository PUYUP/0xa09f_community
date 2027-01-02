/** The next page of the home page's feed, as JSON, for "Show older": GET ?show=&before= */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { withField } from '#lib/server/field.js';
import { feedQuery } from '#lib/server/feed.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, url }) => {
	const r = await tryApi(() => api(locals, `/v1/feed?${withField(locals, feedQuery(url))}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
