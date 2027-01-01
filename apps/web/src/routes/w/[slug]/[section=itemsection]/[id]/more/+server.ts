/**
 * The next page of one of an item's long lists, as JSON, for "Show older":
 *   GET ?list=log|photos|stock|parts|used&before=<last id shown>&limit=&job=<the logbook of one job>
 * (the API decides who may see what).
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

const PATHS: Record<string, string> = { log: 'log', photos: 'log/photos', stock: 'stock', parts: 'parts-used', used: 'used-in' };

export const GET: RequestHandler = async ({ locals, params, url }) => {
	const path = PATHS[url.searchParams.get('list') ?? ''];
	if (!path || !/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const qs = new URLSearchParams();
	for (const k of ['before', 'from', 'limit', 'job']) {
		const v = url.searchParams.get(k);
		if (v && /^\d{1,18}$/.test(v)) qs.set(k, v);
	}
	const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/${path}?${qs}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
