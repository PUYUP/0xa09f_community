/** Hide parts of a photo for good (lib/components/hide-parts.svelte): POST {areas} -> the photo as it is now. */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, type RedactedPhoto } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const body = (await request.json().catch(() => ({}))) as { areas?: unknown };
	const r = await tryApi(() => api<RedactedPhoto>(locals, `/v1/photos/${params.id}/redact`, { method: 'POST', body: { areas: body.areas ?? [] } }));
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
