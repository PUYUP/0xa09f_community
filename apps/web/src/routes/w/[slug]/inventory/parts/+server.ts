/**
 * Parts to pick in the logbook's "Use parts" dialog, as JSON: the workshop's
 * parts matching ?q= (name, brand, model, number, place; all when empty),
 * most recently changed first. Members only, like the stock (the API decides).
 *   GET ?q=ecc83 -> {parts: [{id, name, quantity, unit, part_number, location}]}
 * And a new part, none in stock yet, named in the same dialog when the search
 * finds nothing (those who may add to the inventory; the API decides):
 *   POST {name, field} -> the same, for the new part
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type AssetList } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

const found = (a: Asset) => ({ id: a.id, name: a.name, quantity: a.quantity ?? 0, unit: a.unit ?? 'pcs', part_number: a.part_number ?? '', location: a.location ?? '' });

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const qs = new URLSearchParams({ kind: 'part', page: '1' });
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	if (q) qs.set('q', q);
	const field = url.searchParams.get('field');
	if (field === 'electronics' || field === 'vehicle') qs.set('field', field);
	const r = await tryApi(() => api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`));
	if (!r.ok) return json({ message: r.message }, { status: r.status });
	return json(
		{ parts: r.value.assets.map(found), total: r.value.total },
		{ headers: { 'cache-control': 'private, no-store' } }
	);
};

export const POST: RequestHandler = async ({ locals, params, request }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const sent = (await request.json().catch(() => ({}))) as { name?: unknown; field?: unknown };
	const name = String(sent.name ?? '')
		.trim()
		.slice(0, 200);
	if (!name) return json({ message: 'Give the part a name.' }, { status: 400 });
	const r = await tryApi(() => api<Asset>(locals, `${workshopApi(params.slug)}/assets`, { method: 'POST', body: { kind: 'part', name, quantity: 0, field: String(sent.field ?? '') } }));
	if (!r.ok) return json({ message: r.message }, { status: r.status });
	return json(found(r.value), { status: 201 });
};
