import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, workshopApi, type AssetList, type Workshop } from '#lib/server/api.js';
import { qrSvg } from '#lib/server/qr.js';
import { siteOrigin } from '#lib/seo.js';
import type { PageServerLoad } from './$types';

// Labels for the items on one page of the inventory list, with its kind,
// search and filters (the same query string), for those who can add items.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const list = url.searchParams;
	const qs = new URLSearchParams();
	for (const k of ['kind', 'q', 'status', 'page']) {
		const v = list.get(k);
		if (v) qs.set(k, v.slice(0, 200));
	}
	if (list.get('attention') === '1') qs.set('attention', 'true');
	const back = `/workshops/${params.slug}/inventory${url.search}`;
	// Outside the workshop's layout (only the labels print), so its own load.
	let assets: AssetList, workshop: Workshop;
	try {
		[assets, workshop] = await Promise.all([
			api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`),
			api<Workshop>(locals, workshopApi(params.slug))
		]);
	} catch (err) {
		rethrowAsPageError(err);
	}
	if (!assets.can_add) redirect(303, back);
	const origin = siteOrigin(url.origin);
	return {
		workshop,
		back,
		labels: assets.assets.map((a) => ({ asset: a, qr: qrSvg(`${origin}/workshops/${params.slug}/inventory/${a.id}`) }))
	};
};
