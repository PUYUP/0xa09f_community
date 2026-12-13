/** Tags starting with ?q=, for the #… suggestions while typing. */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, url }) => {
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 40);
	if (!q) return json({ tags: [] });
	const r = await tryApi(() => api(locals, `/v1/tags?${new URLSearchParams({ q })}`));
	return json(r.ok ? r.value : { tags: [] }, { headers: { 'cache-control': 'private, no-store' } });
};
