import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, workshopApi, type AssetList, type Workshop } from '#lib/server/api.js';
import { qrSvg } from '#lib/server/qr.js';
import { siteOrigin } from '#lib/seo.js';
import { itemHref, SECTION_KIND, type Section } from '#lib/assets.js';
import { movedInventory } from '#lib/server/item-section.js';
import type { PageServerLoad } from './$types';

// Labels for the items on one page of a list (Repairs, Projects, Tools or
// Parts), with its search and filters (the same query string), for those
// who can add items.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const list = url.searchParams;
	// The label sheet used to live in the Inventory (?kind=): old links move.
	if (params.section === 'inventory') redirect(301, movedInventory(params.slug, url, '/labels'));
	const section = params.section as Section;
	const qs = new URLSearchParams();
	for (const k of ['q', 'field', 'status', 'outcome', 'service', 'page']) {
		const v = list.get(k);
		if (v) qs.set(k, v.slice(0, 200));
	}
	for (const [k, as] of [['attention', 'attention'], ['due', 'due'], ['low', 'low'], ['sent', 'sent_out']]) if (list.get(k) === '1') qs.set(as, 'true');
	qs.set('kind', SECTION_KIND[section]);
	// Back to the list the labels came from.
	const back = `/w/${params.slug}/${section}${list.size ? `?${list}` : ''}`;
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
		labels: assets.assets.map((a) => ({ asset: a, qr: qrSvg(`${origin}${itemHref(params.slug, a.kind, a.id)}`) }))
	};
};
