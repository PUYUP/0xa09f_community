/**
 * A quick log's photos (and lines):  POST {photo_key, body, scene_key?, send_id?, by?}
 * -> the note (scene_key: a drawing's scene; send_id and by: from the outbox, lib/outbox);
 * DELETE ?id=<n>;  PATCH ?id=<n> {caption}.
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { sendOf } from '#lib/server/outbox.js';
import { guard } from '../guard.js';
import type { RequestHandler } from './$types';

const noteId = (url: URL) => {
	const id = url.searchParams.get('id') ?? '';
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	return id;
};

export const POST: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() =>
		api(locals, `/v1/drafts/${params.id}/notes`, { method: 'POST', body: { body: String(body.body ?? ''), photo_key: String(body.photo_key ?? ''), scene_key: String(body.scene_key ?? ''), ...sendOf(body) } })
	);
	return r.ok ? json(r.value, { status: 201 }) : json({ message: r.message }, { status: r.status });
};

export const DELETE: RequestHandler = async ({ request, locals, params, url }) => {
	guard(request, locals, params.id);
	const r = await tryApi(() => api(locals, `/v1/notes/${noteId(url)}`, { method: 'DELETE' }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};

export const PATCH: RequestHandler = async ({ request, locals, params, url }) => {
	guard(request, locals, params.id);
	const id = noteId(url);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/notes/${id}`, { method: 'PATCH', body: { body: String(body.caption ?? '') } }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};
