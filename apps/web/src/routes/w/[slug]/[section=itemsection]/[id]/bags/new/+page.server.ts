import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { bagOf, photoKeys } from '#lib/server/vehicle-actions.js';
import { loadBags, loadVehicle, placesOf } from '#lib/server/vehicle-load.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

// A new bag. ?number=: the one on a label printed before; ?job= and ?kept=:
// as the bag before it.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadVehicle(locals, params, url, true);
	const list = await loadBags(locals, asset.id);
	const asked = Number(url.searchParams.get('number')) || 0;
	if (list.bags.some((b) => b.number === asked)) redirect(303, `${itemHref(params.slug, asset.kind, asset.id)}/bags/${asked}`);
	return {
		asset,
		number: Number.isInteger(asked) && asked > 0 && asked <= 99_999 ? asked : list.next_number,
		labeled: asked > 0,
		places: placesOf(list.bags),
		job: Number(url.searchParams.get('job')) || 0,
		kept: (url.searchParams.get('kept') ?? '').slice(0, 120)
	};
};

export const actions: Actions = {
	default: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const bag = bagOf(data);
		const r = await tryApi(() => api<{ id: number; number: number }>(locals, `/v1/assets/${params.id}/bags`, { method: 'POST', body: { ...bag, photo_keys: photoKeys(data) } }));
		if (!r.ok) return fail(r.status, { bagError: r.message });
		flash(cookies, `Bag ${r.value.number} saved.`);
		const here = `/w/${params.slug}/${params.section}/${params.id}`;
		if (data.get('then') !== 'next') redirect(303, `${here}/bags/${r.value.number}`);
		const next = new URLSearchParams();
		if (bag.stored_at) next.set('kept', bag.stored_at);
		if (bag.job_id) next.set('job', String(bag.job_id));
		redirect(303, `${here}/bags/new${next.size ? `?${next}` : ''}`);
	}
};
