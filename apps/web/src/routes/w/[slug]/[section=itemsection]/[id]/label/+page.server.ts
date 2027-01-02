import { redirect } from '@sveltejs/kit';
import { loadAsset } from '#lib/server/asset-load.js';
import { qrSvg } from '#lib/server/qr.js';
import { siteOrigin } from '#lib/seo.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { PageServerLoad } from './$types';

// One printable label for an item: for those who can edit it (they stick it on).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (!asset.can_edit) redirect(303, itemHref(params.slug, asset.kind, params.id));
	// The code opens the item's page (at its section's address).
	const address = `${siteOrigin(url.origin)}${itemHref(params.slug, asset.kind, asset.id)}`;
	return { asset, qr: qrSvg(address), address };
};
