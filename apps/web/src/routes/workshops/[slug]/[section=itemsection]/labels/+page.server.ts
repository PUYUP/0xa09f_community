import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, workshopApi, type AssetList, type Workshop } from '#lib/server/api.js';
import { qrSvg } from '#lib/server/qr.js';
import { siteOrigin } from '#lib/seo.js';
import { itemHref, sectionOf, type Section } from '#lib/assets.js';
import type { PageServerLoad } from './$types';

// Labels for the items on one page of a list (Repairs, Projects or the
// Inventory), with its search and filters (the same query string), for those
// who can add items.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const list = url.searchParams;
	const section = params.section as Section;
	const kind = list.get('kind') ?? '';
	// The label sheet used to live in the Inventory for every kind: old links move.
	if (section === 'inventory' && (kind === 'device' || kind === 'project')) {
		const rest = new URLSearchParams(list);
		rest.delete('kind');
		redirect(301, `/workshops/${params.slug}/${sectionOf(kind)}/labels${rest.size ? `?${rest}` : ''}`);
	}
	const qs = new URLSearchParams();
	for (const k of ['q', 'status', 'page']) {
		const v = list.get(k);
		if (v) qs.set(k, v.slice(0, 200));
	}
	if (list.get('attention') === '1') qs.set('attention', 'true');
	if (section === 'repairs') qs.set('kind', 'device');
	else if (section === 'projects') qs.set('kind', 'project');
	else {
		qs.set('scope', 'inventory');
		if (kind === 'tool' || kind === 'part') qs.set('kind', kind);
	}
	// Back to the list the labels came from.
	const back = `/workshops/${params.slug}/${section}${list.size ? `?${list}` : ''}`;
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
