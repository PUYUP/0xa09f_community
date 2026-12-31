/**
 * Uploading a photo or PDF of a receipt: the file goes straight from the
 * browser to the object store; the receipt then takes the key.
 *   POST {content_type, size} -> {url, headers, key}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	// Only our own page sends this header; a cross-site form cannot.
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() =>
		api(locals, `${workshopApi(params.slug)}/receipt-files/upload`, { method: 'POST', body: { content_type: body.content_type, size: body.size } })
	);
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
