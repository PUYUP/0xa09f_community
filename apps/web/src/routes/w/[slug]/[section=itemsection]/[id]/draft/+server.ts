/**
 * Saving the entry being written as a draft (as it is typed, or "Save as
 * draft"):  PUT {body, status, title, worked_on, milestone, job_id, finished_job, minutes, odometer} -> {id, updated_at}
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
	const odo = body.odometer as { value?: unknown; unit?: unknown } | undefined;
	const odometer = typeof odo?.value === 'number' ? { value: odo.value, unit: String(odo.unit ?? '') } : undefined;
	const r = await tryApi(() =>
		api(locals, `/v1/assets/${params.id}/draft`, { method: 'PUT', body: { body: String(body.body ?? ''), status: String(body.status ?? ''), title: String(body.title ?? ''), worked_on: String(body.worked_on ?? ''), milestone: body.milestone === true, job_id: Number(body.job_id) || 0, finished_job: body.finished_job === true, minutes: Number(body.minutes) || 0, odometer } })
	);
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
