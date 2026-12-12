/** The next page of a workshop's Feed, as JSON, for "Show older": GET ?show=&before= */
import { json } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { feedQuery } from '#lib/server/feed.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/feed?${feedQuery(url)}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
