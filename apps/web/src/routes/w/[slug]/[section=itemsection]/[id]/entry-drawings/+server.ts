/**
 * Drawings on a posted entry (its author or an admin, as editing it):
 *   POST {entry_id, photo_key, scene_key, replace_id?, caption?} -> the photo (a
 *     new drawing, or with replace_id a drawing changed in its place);
 *   GET ?entry=<id>&photo=<id>&what=scene|image -> a drawing's scene, or a
 *     photo itself to draw on (same site, so the editor may read it).
 */
import { error, json } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

const id = (v: unknown) => {
	const s = String(v ?? '');
	if (!/^\d{1,18}$/.test(s)) error(404, 'Not found');
	return s;
};

export const POST: RequestHandler = async ({ request, locals, params }) => {
	// Only our own page sends this header; a cross-site form cannot.
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() =>
		api(locals, `/v1/assets/${id(params.id)}/log/${id(body.entry_id)}/drawings`, {
			method: 'POST',
			body: { photo_key: String(body.photo_key ?? ''), scene_key: String(body.scene_key ?? ''), replace_id: Number(body.replace_id ?? 0), ...(typeof body.caption === 'string' ? { caption: body.caption } : {}) }
		})
	);
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const what = url.searchParams.get('what') === 'scene' ? 'scene' : 'image';
	const res = await fetch(`${API_URL}/v1/assets/${id(params.id)}/log/${id(url.searchParams.get('entry'))}/photos/${id(url.searchParams.get('photo'))}/${what}`, {
		headers: { Authorization: `Bearer ${locals.accessToken}` }
	});
	if (!res.ok) error(res.status === 403 ? 404 : res.status, 'Not found');
	return new Response(res.body, { headers: { 'content-type': what === 'scene' ? 'application/json' : 'image/jpeg', 'cache-control': 'private, no-store' } });
};
