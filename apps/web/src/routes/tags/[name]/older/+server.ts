/** The next page of a tag's list, as JSON, for "Show older": GET ?kind=&before= */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { withField } from '#lib/server/field.js';
import { tagQuery } from '#lib/server/tags.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	const r = await tryApi(() => api(locals, `/v1/tags/${encodeURIComponent(params.name.toLowerCase())}?${withField(locals, tagQuery(url))}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
