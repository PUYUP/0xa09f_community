import { redirect } from '@sveltejs/kit';
import { loadAsset } from '#lib/server/asset-load.js';
import { qrSvg } from '#lib/server/qr.js';
import { siteOrigin } from '#lib/seo.js';
import type { PageServerLoad } from './$types';

// One printable label for an item: for those who can edit it (they stick it on).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id);
	if (!asset.can_edit) redirect(303, `/workshops/${params.slug}/inventory/${params.id}`);
	const address = `${siteOrigin(url.origin)}/workshops/${params.slug}/inventory/${asset.id}`;
	return { asset, qr: qrSvg(address), address };
};
