/**
 * Parts to pick in the logbook's "Use parts" dialog, as JSON: the workshop's
 * parts matching ?q= (name, brand, model; all when empty), most recently
 * changed first. Members only, like parts themselves (the API decides).
 *   GET ?q=ecc83 -> {parts: [{id, name, quantity}]}
 * And a new part, none in stock yet, named in the same dialog when the search
 * finds nothing (those who may add to the inventory; the API decides):
 *   POST {name} -> {id, name, quantity: 0}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type AssetList } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const qs = new URLSearchParams({ kind: 'part', page: '1' });
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	if (q) qs.set('q', q);
	const r = await tryApi(() => api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`));
	if (!r.ok) return json({ message: r.message }, { status: r.status });
	return json(
		{ parts: r.value.assets.map((a) => ({ id: a.id, name: a.name, quantity: a.quantity ?? 0 })), total: r.value.total },
		{ headers: { 'cache-control': 'private, no-store' } }
	);
};

export const POST: RequestHandler = async ({ locals, params, request }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const name = String(((await request.json().catch(() => ({}))) as { name?: unknown }).name ?? '')
		.trim()
		.slice(0, 200);
	if (!name) return json({ message: 'Give the part a name.' }, { status: 400 });
	const r = await tryApi(() => api<Asset>(locals, `${workshopApi(params.slug)}/assets`, { method: 'POST', body: { kind: 'part', name, quantity: 0 } }));
	if (!r.ok) return json({ message: r.message }, { status: r.status });
	return json({ id: r.value.id, name: r.value.name, quantity: 0 }, { status: 201 });
};
