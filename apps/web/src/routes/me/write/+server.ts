/**
 * What the header's "New entry" dialog needs, as JSON: the workshops one may
 * write in, for the one chosen (?workshop=) its bench and one's recent items,
 * and one's drafts.  GET ?workshop=<slug>
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const slug = url.searchParams.get('workshop') ?? '';
	const qs = /^[a-z0-9-]{1,60}$/.test(slug) ? `?workshop=${slug}` : '';
	const r = await tryApi(() => api(locals, `/v1/me/write${qs}`));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
