/** Who is logged in: GET -> {user_id}. The outbox (lib/outbox) asks before it sends. */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, type Me } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const r = await tryApi(() => api<Me>(locals, '/v1/me'));
	return r.ok ? json({ user_id: r.value.user_id }, { headers: { 'cache-control': 'private, no-store' } }) : json({ message: r.message }, { status: r.status });
};
