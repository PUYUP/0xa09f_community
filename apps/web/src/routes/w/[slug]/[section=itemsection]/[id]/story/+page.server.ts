import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, type Story } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { PageServerLoad } from './$types';

// An item's logbook from its first entry on, to read through (?part=2).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (asset.kind === 'part') redirect(303, itemHref(params.slug, asset.kind, asset.id));
	const part = url.searchParams.get('part');
	try {
		const story = await api<Story>(locals, `/v1/assets/${asset.id}/story${part ? `?${new URLSearchParams({ part })}` : ''}`);
		return { asset, story };
	} catch (err) {
		rethrowAsPageError(err);
	}
};
