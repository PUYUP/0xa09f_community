/** Discarding one's draft (its text and photos):  DELETE ?id=<draft> */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const DELETE: RequestHandler = async ({ request, locals, url }) => {
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	const id = url.searchParams.get('id') ?? '';
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	const r = await tryApi(() => api(locals, `/v1/drafts/${id}`, { method: 'DELETE' }));
	return r.ok ? new Response(null, { status: 204 }) : json({ message: r.message }, { status: r.status });
};
