/**
 * A photo for a post (new or being edited), in two steps:
 *   POST {content_type, size} -> {url, headers, key}: the file goes straight
 *     from the browser to the object store;
 *   POST {key} -> {id, url, thumb_url, width, height}: the server processes
 *     it at once (so sharing many photos is quick); the post takes it by id.
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals }) => {
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r =
		typeof body.key === 'string'
			? await tryApi(() => api(locals, '/v1/posts/photos', { method: 'POST', body: { key: body.key } }))
			: await tryApi(() => api(locals, '/v1/posts/photos/upload', { method: 'POST', body: { content_type: body.content_type, size: body.size } }));
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
