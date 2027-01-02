/**
 * The photos of the entry being written, kept with its draft (a refresh
 * loses none):  POST {photo_key, scene_key?, caption?, send_id?, by?} -> {id, draft_id,
 * photo} (scene_key: a drawing's scene; send_id and by: from the outbox, lib/outbox);
 * DELETE ?id=<n>;
 * PATCH ?id=<n> {caption};  PUT {ids} (their order, as they go into the entry)
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { sendOf } from '#lib/server/outbox.js';
import type { RequestHandler } from './$types';

const guard = (request: Request, locals: App.Locals, id: string) => {
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
};

export const POST: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/notes`, { method: 'POST', body: { body: String(body.caption ?? ''), photo_key: String(body.photo_key ?? ''), scene_key: String(body.scene_key ?? ''), ...sendOf(body) } }));
	return r.ok ? json(r.value, { status: 201 }) : json({ message: r.message }, { status: r.status });
};

export const DELETE: RequestHandler = async ({ request, locals, params, url }) => {
	guard(request, locals, params.id);
	const id = url.searchParams.get('id') ?? '';
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	const r = await tryApi(() => api(locals, `/v1/notes/${id}`, { method: 'DELETE' }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};

export const PATCH: RequestHandler = async ({ request, locals, params, url }) => {
	guard(request, locals, params.id);
	const id = url.searchParams.get('id') ?? '';
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/notes/${id}`, { method: 'PATCH', body: { body: String(body.caption ?? '') } }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};

export const PUT: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const ids = Array.isArray(body.ids) ? body.ids.map(Number).filter((n) => Number.isInteger(n) && n > 0) : [];
	const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/draft/order`, { method: 'PUT', body: { ids } }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};
