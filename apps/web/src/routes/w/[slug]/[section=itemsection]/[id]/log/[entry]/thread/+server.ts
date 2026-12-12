/**
 * An entry's comments as JSON, for reading and writing them right in a list
 * of entries (the logbook), without leaving it:
 *   GET ?sort=new -> Thread
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, type Thread } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!/^\d{1,18}$/.test(params.id) || !/^\d{1,18}$/.test(params.entry)) error(404, 'Not found');
	const sort = url.searchParams.get('sort') === 'new' ? '&sort=new' : '';
	const r = await tryApi(() => api<Thread>(locals, `/v1/assets/${params.id}/comments?entry=${params.entry}${sort}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
