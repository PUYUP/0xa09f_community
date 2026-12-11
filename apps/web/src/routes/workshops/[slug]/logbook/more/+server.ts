/**
 * The next page of the workshop's logbook, as JSON, for "Show older":
 *   GET ?before=<last entry shown>&kind=repairs|projects|tools&open=1&photos=1
 */
import { json } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { LOG_KINDS } from '#lib/assets.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	const qs = new URLSearchParams();
	const before = url.searchParams.get('before') ?? '';
	if (/^\d{1,18}$/.test(before)) qs.set('before', before);
	const kind = url.searchParams.get('kind') ?? '';
	if (kind in LOG_KINDS) qs.set('kind', LOG_KINDS[kind as keyof typeof LOG_KINDS]);
	if (url.searchParams.get('open') === '1') qs.set('open', '1');
	if (url.searchParams.get('photos') === '1') qs.set('photos', '1');
	const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/logbook?${qs}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
