/**
 * Uploading a photo for a new post: the file goes straight from the browser
 * to the object store; the post, when shared, takes the keys.
 *   POST {content_type, size} -> {url, headers, key}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals }) => {
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, '/v1/posts/photos/upload', { method: 'POST', body: { content_type: body.content_type, size: body.size } }));
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
