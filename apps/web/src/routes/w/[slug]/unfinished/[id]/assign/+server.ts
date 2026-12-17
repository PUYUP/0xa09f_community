/** File a quick log under a repair, project or tool: POST {asset_id} -> {draft_id, item, mine}. */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { guard } from '../guard.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() => api(locals, `/v1/drafts/${params.id}/assign`, { method: 'POST', body: { asset_id: Number(body.asset_id ?? 0) } }));
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
