/**
 * Saving the entry being written as a draft (as it is typed, or "Save as
 * draft"):  PUT {body, status} -> {id, updated_at}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const PUT: RequestHandler = async ({ request, locals, params }) => {
	// Only our own page sends this header; a cross-site form cannot.
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() =>
		api(locals, `/v1/assets/${params.id}/draft`, { method: 'PUT', body: { body: String(body.body ?? ''), status: String(body.status ?? ''), title: String(body.title ?? ''), worked_on: String(body.worked_on ?? ''), milestone: body.milestone === true } })
	);
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
