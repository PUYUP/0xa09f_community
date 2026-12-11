/**
 * The document uploader's two server calls (like the photos'): the PDF goes
 * straight from the browser to the object store.
 *   POST {step: "presign", size}                   -> {url, headers, key}
 *   POST {step: "confirm", key, file_name, title}  -> the new document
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
	const base = `/v1/assets/${params.id}/documents`;
	if (body.step === 'presign') {
		const r = await tryApi(() => api(locals, `${base}/upload`, { method: 'POST', body: { size: body.size } }));
		return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
	}
	if (body.step === 'confirm') {
		const r = await tryApi(() =>
			api(locals, base, { method: 'POST', body: { key: body.key, file_name: body.file_name, title: body.title } })
		);
		return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
	}
	return json({ message: 'Unknown step.' }, { status: 400 });
};
