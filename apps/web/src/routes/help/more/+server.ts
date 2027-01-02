/** The next page of Needs help, as JSON, for "Show older": GET ?kind=&before= */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { withField } from '#lib/server/field.js';
import { helpQuery } from '#lib/server/help.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, url }) => {
	const r = await tryApi(() => api(locals, `/v1/help?${withField(locals, helpQuery(url))}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
