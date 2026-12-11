/**
 * The photo uploader's two server calls (like the logo's): the file itself
 * goes straight from the browser to the object store.
 *   POST {step: "presign", content_type, size} -> {url, headers, key}
 *   POST {step: "confirm", key, caption}        -> the new photo
 * and the drag-to-reorder save:
 *   POST {step: "order", ids: [photo ids, cover first]} -> 204
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	// Only our own page sends this header; a cross-site form cannot.
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const base = `/v1/assets/${params.id}/photos`;
	if (body.step === 'presign') {
		const r = await tryApi(() => api(locals, `${base}/upload`, { method: 'POST', body: { content_type: body.content_type, size: body.size } }));
		return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
	}
	if (body.step === 'confirm') {
		const r = await tryApi(() => api(locals, base, { method: 'POST', body: { key: body.key, caption: body.caption ?? '' } }));
		return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
	}
	if (body.step === 'order') {
		const ids = Array.isArray(body.ids) ? body.ids.filter((id) => Number.isSafeInteger(id) && (id as number) > 0) : [];
		const r = await tryApi(() => api(locals, `${base}/order`, { method: 'PUT', body: { ids } }));
		return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
	}
	return json({ message: 'Unknown step.' }, { status: 400 });
};
