/**
 * Workshop handles for the live check in forms, as JSON (signed-in people):
 *   GET ?h=teknisia&workshop=<slug> -> {handle, available, message?}
 *   GET ?name=Teknisia               -> {handle} (a free one for a new workshop)
 * The API decides; this only passes the question on.
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const h = (url.searchParams.get('h') ?? '').trim().slice(0, 60);
	const name = (url.searchParams.get('name') ?? '').trim().slice(0, 80);
	const workshop = (url.searchParams.get('workshop') ?? '').trim().slice(0, 60);
	const path = h
		? `/v1/workshop-handles/${encodeURIComponent(h)}${workshop ? `?workshop=${encodeURIComponent(workshop)}` : ''}`
		: `/v1/workshop-handles?name=${encodeURIComponent(name)}`;
	const r = await tryApi(() => api(locals, path));
	return r.ok ? json(r.value, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
