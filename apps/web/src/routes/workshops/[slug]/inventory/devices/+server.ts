/**
 * Devices to pick in a part's "Used for" dialog, as JSON: the workshop's
 * devices matching ?q= (name, brand, model, serial; all when empty), most recently
 * changed first. For those who may use parts (the API decides what they may see).
 *   GET ?q=grundig -> {devices: [{id, name, status}]}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type AssetList } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const qs = new URLSearchParams({ kind: 'device', page: '1' });
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	if (q) qs.set('q', q);
	const r = await tryApi(() => api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`));
	if (!r.ok) return json({ message: r.message }, { status: r.status });
	return json(
		{ devices: r.value.assets.map((a) => ({ id: a.id, name: a.name, status: a.status ?? '' })), total: r.value.total },
		{ headers: { 'cache-control': 'private, no-store' } }
	);
};
