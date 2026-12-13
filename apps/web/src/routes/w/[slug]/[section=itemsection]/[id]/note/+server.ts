/**
 * A quick note from elsewhere (the header's New entry dialog): one more line
 * at the end of one's draft on the item.  POST {body} -> {id, updated_at}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/draft/lines`, { method: 'POST', body: { line: String(body.body ?? '') } }));
	return r.ok ? json(r.value, { status: 201 }) : json({ message: r.message }, { status: r.status });
};
