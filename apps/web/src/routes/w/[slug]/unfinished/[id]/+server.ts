/**
 * A quick log, from its page:  PUT {body} (its text, saved as it is typed)
 * -> {id, updated_at};  DELETE (discard it, its author).
 */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { guard } from './guard.js';
import type { RequestHandler } from './$types';

export const PUT: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/drafts/${params.id}`, { method: 'PUT', body: { body: String(body.body ?? '') } }));
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};

export const DELETE: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const r = await tryApi(() => api(locals, `/v1/drafts/${params.id}`, { method: 'DELETE' }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};
