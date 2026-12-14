/** More of someone's posts, as JSON, for "Show more": GET ?before=<post id> */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	const before = url.searchParams.get('before') ?? '';
	const qs = /^\d{1,18}$/.test(before) ? `?before=${before}` : '';
	const r = await tryApi(() => api(locals, `/v1/profiles/${encodeURIComponent(params.handle)}/posts${qs}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
