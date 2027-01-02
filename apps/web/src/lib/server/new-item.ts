/**
 * Adding an item, shared by the four "new" pages (Repairs, Projects, Tools,
 * Parts): who may add, and the save action, which then opens the new
 * item's edit page (for photos) at its section's address.
 */
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type Workshop } from '#lib/server/api.js';
import { assetBody } from '#lib/server/asset-form.js';
import { flash } from '#lib/server/flash.js';
import { priceOf } from '#lib/server/stock-form.js';
import { itemHref } from '#lib/assets.js';

export function mayAdd(workshop: Workshop, back: string) {
	if (!workshop.permissions.includes('edit_content')) redirect(303, back);
}

/** ?part_of=<id>: added from a vehicle's page, as a part of that vehicle. */
export async function startVehicle(locals: App.Locals, slug: string, url: URL) {
	const id = url.searchParams.get('part_of') ?? '';
	if (!/^\d{1,18}$/.test(id)) return undefined;
	const r = await tryApi(() => api<Asset>(locals, `/v1/assets/${id}`));
	if (!r.ok || !r.value.pieces || r.value.workshop?.slug !== slug) return undefined;
	const { name, kind, vehicle_type, status } = r.value;
	return { id: r.value.id, name, kind, vehicle_type, status: status ?? '' };
}

export async function saveNewItem({ request, locals, params, cookies }: RequestEvent<{ slug: string }>) {
	const data = await request.formData();
	// Parts: what the starting stock cost, if it was said.
	const price = priceOf(data);
	const typed = { price: String(data.get('price') ?? ''), shop: price.body.shop, currency: price.body.currency };
	const body = { ...assetBody(data), price: data.has('price') && !price.error ? price.body : undefined };
	const values = { ...body, price_typed: typed };
	if (price.error) return fail(400, { error: price.error, values });
	const r = await tryApi(() => api<Asset>(locals, `${workshopApi(params.slug)}/assets`, { method: 'POST', body }));
	if (!r.ok) return fail(r.status, { error: r.message, values });
	// To its page (what was made, where it now lives); photos are added from Edit there.
	flash(cookies, `${r.value.name} added. Use Edit to add photos.`);
	redirect(303, itemHref(params.slug, r.value.kind, r.value.id));
}
