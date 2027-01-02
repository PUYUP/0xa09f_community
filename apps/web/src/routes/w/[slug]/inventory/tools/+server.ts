/**
 * Tools to pick in a logbook entry's "Select tools" dialog, as JSON: the workshop's
 * tools matching ?q= (name, brand, model, serial; all when empty), most recently
 * changed first. For those writing the logbook (the API decides what they may see).
 *   GET ?q=fluke -> {tools: [{id, name, overdue?}]}; overdue: past its calibration date
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type AssetList } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const qs = new URLSearchParams({ kind: 'tool', page: '1' });
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	if (q) qs.set('q', q);
	const field = url.searchParams.get('field');
	if (field === 'electronics' || field === 'vehicle') qs.set('field', field);
	const r = await tryApi(() => api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`));
	if (!r.ok) return json({ message: r.message }, { status: r.status });
	return json(
		{ tools: r.value.assets.map((a) => ({ id: a.id, name: a.name, ...(a.units_overdue ? { overdue: true } : {}) })), total: r.value.total },
		{ headers: { 'cache-control': 'private, no-store' } }
	);
};
