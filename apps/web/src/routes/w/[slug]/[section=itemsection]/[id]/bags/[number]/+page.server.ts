import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { bagActions } from '#lib/server/vehicle-actions.js';
import { bagNumber, loadBag, loadBags, loadVehicle, placesOf } from '#lib/server/vehicle-load.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

// One bag: what the code on its label opens. By the number on it, so that
// labels can be printed first: nothing in it yet, then it is filled in.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const number = bagNumber(params.number);
	const asset = await loadVehicle(locals, params, url, false);
	const bag = await loadBag(locals, asset.id, number);
	if (!bag && asset.can_edit) redirect(303, `${itemHref(params.slug, asset.kind, asset.id)}/bags/new?number=${number}`);
	if (!bag) error(404, `Nothing is in bag ${number} yet.`);
	const list = await loadBags(locals, asset.id);
	// The ones before and after it on the list, to leaf through.
	const i = list.bags.findIndex((b) => b.id === bag.id);
	return { asset, bag, places: placesOf(list.bags), before: list.bags[i - 1]?.number ?? 0, after: list.bags[i + 1]?.number ?? 0, off: list.bags.filter((b) => b.state === 'off').length };
};

export const actions: Actions = {
	...bagActions,
	delete: async ({ request, locals, params, cookies }) => {
		const id = Number((await request.formData()).get('bag_id')) || 0;
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/bags/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { bagError: r.message });
		flash(cookies, `Bag ${params.number} removed.`);
		redirect(303, `/w/${params.slug}/${params.section}/${params.id}?tab=bags`);
	}
};
