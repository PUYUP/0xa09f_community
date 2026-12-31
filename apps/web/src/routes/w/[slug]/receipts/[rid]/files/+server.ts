/**
 * An uploaded photo or PDF goes on a receipt that is already there.
 *   POST {key, name}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	if (request.headers.get('x-a09f-upload') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.rid)) error(404, 'Not found');
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() =>
		api(locals, `${workshopApi(params.slug)}/receipts/${params.rid}/files`, { method: 'POST', body: { key: body.key, name: body.name } })
	);
	return r.ok ? json({ ok: true }) : json({ message: r.message }, { status: r.status });
};
