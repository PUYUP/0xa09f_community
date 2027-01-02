/**
 * Start a quick log in this workshop (New entry > Quick log):
 * POST {body?} -> the quick log (its id: its page is /w/<slug>/unfinished/<id>).
 * From the outbox (lib/outbox), written without a connection: also send_id, by,
 * started_at and worked_on; gone: it was sent before and discarded since.
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { sendOf } from '#lib/server/outbox.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/quick-logs`, { method: 'POST', body: { body: String(body.body ?? ''), ...sendOf(body), ...(body.started_at ? { started_at: String(body.started_at) } : {}), worked_on: String(body.worked_on ?? '') } }));
	return r.ok ? json(r.value, { status: 201 }) : json({ message: r.message }, { status: r.status });
};
