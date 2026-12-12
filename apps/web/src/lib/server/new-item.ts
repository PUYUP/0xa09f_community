/**
 * Adding an item, shared by the three "new" pages (Repairs, Projects,
 * Inventory): who may add, and the save action, which then opens the new
 * item's edit page (for photos) at its section's address.
 */
import { fail, redirect, type RequestEvent } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type Workshop } from '#lib/server/api.js';
import { assetBody } from '#lib/server/asset-form.js';
import { flash } from '#lib/server/flash.js';
import { itemHref } from '#lib/assets.js';

export function mayAdd(workshop: Workshop, back: string) {
	if (!workshop.permissions.includes('edit_content')) redirect(303, back);
}

export async function saveNewItem({ request, locals, params, cookies }: RequestEvent<{ slug: string }>) {
	const body = assetBody(await request.formData());
	const r = await tryApi(() => api<Asset>(locals, `${workshopApi(params.slug)}/assets`, { method: 'POST', body }));
	if (!r.ok) return fail(r.status, { error: r.message, values: body });
	// To its page (what was made, where it now lives); photos are added from Edit there.
	flash(cookies, `${r.value.name} added. Use Edit to add photos.`);
	redirect(303, itemHref(params.slug, r.value.kind, r.value.id));
}
