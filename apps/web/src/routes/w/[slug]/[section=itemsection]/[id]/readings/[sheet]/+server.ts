/**
 * Saving a sheet of readings while it is filled in:  PUT the whole sheet
 * (name, note, job_id, tool_id, before_on, after_on, rows, version) -> {version}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const PUT: RequestHandler = async ({ request, locals, params }) => {
	// Only our own page sends this header; a cross-site form cannot.
	if (request.headers.get('x-a09f-readings') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.id) || !/^\d{1,18}$/.test(params.sheet)) error(404, 'Not found');
	const body = await request.json().catch(() => null);
	if (!body || typeof body !== 'object') error(400, 'Nothing to save.');
	const r = await tryApi(() => api<{ version: number }>(locals, `/v1/assets/${params.id}/readings/${params.sheet}`, { method: 'PUT', body }));
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
