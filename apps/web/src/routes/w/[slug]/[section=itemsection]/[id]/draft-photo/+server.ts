/**
 * The photos of the entry being written, kept with its draft (a refresh
 * loses none):  POST {photo_key} -> {id, draft_id, photo};  DELETE ?id=<n>
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

const guard = (request: Request, locals: App.Locals, id: string) => {
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
};

export const POST: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/notes`, { method: 'POST', body: { body: '', photo_key: String(body.photo_key ?? '') } }));
	return r.ok ? json(r.value, { status: 201 }) : json({ message: r.message }, { status: r.status });
};

export const DELETE: RequestHandler = async ({ request, locals, params, url }) => {
	guard(request, locals, params.id);
	const id = url.searchParams.get('id') ?? '';
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	const r = await tryApi(() => api(locals, `/v1/notes/${id}`, { method: 'DELETE' }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};
