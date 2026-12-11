/**
 * The logo uploader's two server calls, made with fetch from the Settings
 * page. The file itself never passes through here: the browser PUTs it
 * straight to the object store with the presigned URL.
 *
 *   POST {step: "presign", content_type, size} -> {url, method, headers, key}
 *   POST {step: "confirm", key}                 -> {ok: true} (+ toast)
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params, cookies }) => {
	// Only our own page sends this header; a cross-site form cannot.
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');

	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const base = `${workshopApi(params.slug)}/logo`;

	if (body.step === 'presign') {
		const r = await tryApi(() =>
			api(locals, `${base}/upload`, {
				method: 'POST',
				body: { content_type: body.content_type, size: body.size }
			})
		);
		return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
	}

	if (body.step === 'confirm') {
		const r = await tryApi(() => api(locals, base, { method: 'PUT', body: { key: body.key } }));
		if (!r.ok) return json({ message: r.message }, { status: r.status });
		flash(cookies, 'Logo updated.');
		return json({ ok: true });
	}

	return json({ message: 'Unknown step.' }, { status: 400 });
};
