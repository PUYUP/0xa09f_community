/** Where to upload a photo (or a drawing) for a quick log: POST {content_type, size} -> {url, headers, key}. */
import { json } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { guard } from '../guard.js';
import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request, locals, params }) => {
	guard(request, locals, params.id);
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const r = await tryApi(() =>
		api(locals, `/v1/drafts/${params.id}/photos/upload`, { method: 'POST', body: { content_type: String(body.content_type ?? ''), size: Number(body.size ?? 0) } })
	);
	return r.ok ? json(r.value) : json({ message: r.message }, { status: r.status });
};
