import { error, redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, tryApi, workshopApi, type Asset, type Workshop } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { Bag, BagList } from '#lib/vehicle/bags.js';

/**
 * A vehicle for a page about what came off it: for the workshop's people only
 * (edit: who can change it; others go to the vehicle). Anyone can scan a
 * label: signed out, they sign in first and come back.
 */
export async function loadVehicle(locals: App.Locals, params: { slug: string; section: string; id: string }, url: URL, edit: boolean): Promise<Asset> {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (!asset.bags) error(asset.vehicle_type ? 403 : 404, asset.vehicle_type ? 'What is in the bags of a vehicle is for the people of its workshop.' : 'Not found');
	if (edit && !asset.can_edit) redirect(303, `${itemHref(params.slug, asset.kind, asset.id)}?tab=bags`);
	return asset;
}

export const loadBags = (locals: App.Locals, asset: number) => api<BagList>(locals, `/v1/assets/${asset}/bags`).catch(rethrowAsPageError);

/** The number on a bag, from the address; 404: not one. */
export const bagNumber = (s: string) => (/^[1-9]\d{0,4}$/.test(s) ? Number(s) : error(404, 'Not found'));

/** The bag with this number on it; null: nothing is in it yet. */
export async function loadBag(locals: App.Locals, asset: number | string, number: number): Promise<Bag | null> {
	const r = await tryApi(() => api<Bag>(locals, `/v1/assets/${asset}/bags/numbered/${number}`));
	if (r.ok) return r.value;
	if (r.status === 404) return null;
	error(r.status, r.message);
}

/** Where bags are kept, to choose from: what was written before. */
export const placesOf = (bags: Bag[]) => [...new Set(bags.map((b) => b.stored_at).filter((p): p is string => !!p))].sort();

/** What the form of a shipment starts from: the bags that could go, and who had something before. */
export async function loadSentOutForm(locals: App.Locals, params: { slug: string; section: string; id: string }, url: URL) {
	const asset = await loadVehicle(locals, params, url, true);
	const [list, workshop] = await Promise.all([loadBags(locals, asset.id), api<Workshop>(locals, workshopApi(params.slug)).catch(rethrowAsPageError)]);
	const shops = new Map<string, { shop: string; contact: string }>();
	for (const s of list.sent_out) if (!shops.get(s.shop)?.contact) shops.set(s.shop, { shop: s.shop, contact: s.contact ?? '' });
	return { asset, workshop, sent: list.sent_out, bags: list.bags.filter((b) => b.state !== 'refitted' && !b.out), shops: [...shops.values()] };
}
