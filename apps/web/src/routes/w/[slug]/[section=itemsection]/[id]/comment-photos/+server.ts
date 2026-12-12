/**
 * Uploading a photo for a comment: the file goes straight from the browser
 * to the object store; the comment, when posted, then takes the key.
 *   POST {content_type, size} -> {url, headers, key}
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
	const r = await tryApi(() =>
		api(locals, `/v1/assets/${params.id}/comments/photos/upload`, { method: 'POST', body: { content_type: body.content_type, size: body.size } })
	);
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
