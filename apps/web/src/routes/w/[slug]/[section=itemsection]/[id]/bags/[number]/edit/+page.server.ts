import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { bagOf, photoKeys } from '#lib/server/vehicle-actions.js';
import { bagNumber, loadBag, loadBags, loadVehicle, placesOf } from '#lib/server/vehicle-load.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, url }) => {
	const number = bagNumber(params.number);
	const asset = await loadVehicle(locals, params, url, true);
	const bag = await loadBag(locals, asset.id, number);
	if (!bag) redirect(303, `${itemHref(params.slug, asset.kind, asset.id)}/bags/new?number=${number}`);
	return { asset, bag, places: placesOf((await loadBags(locals, asset.id)).bags) };
};

const idOf = (data: FormData, k: string) => Number(data.get(k)) || 0;

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const path = `/v1/assets/${params.id}/bags/${idOf(data, 'bag_id')}`, bag = bagOf(data);
		const r = await tryApi(() => api(locals, path, { method: 'PUT', body: bag }));
		if (!r.ok) return fail(r.status, { bagError: r.message });
		for (const key of photoKeys(data)) {
			const p = await tryApi(() => api(locals, `${path}/photos`, { method: 'POST', body: { key } }));
			if (!p.ok) return fail(p.status, { bagError: `The bag is saved, but not every photo: ${p.message}` });
		}
		flash(cookies, `Bag ${bag.number} saved.`);
		redirect(303, `/w/${params.slug}/${params.section}/${params.id}/bags/${bag.number}`);
	},
	deletePhoto: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bags/${idOf(data, 'bag_id')}/photos/${idOf(data, 'photo_id')}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { bagError: r.message });
		flash(cookies, 'Photo removed.');
	}
};
