import { redirect } from '@sveltejs/kit';
import { loadAsset } from '#lib/server/asset-load.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { PageServerLoad } from './$types';

// An item's whole history as a file, for the workshop's people.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (asset.documents === undefined || asset.kind === 'part') redirect(303, itemHref(params.slug, asset.kind, asset.id));
	return { asset };
};
