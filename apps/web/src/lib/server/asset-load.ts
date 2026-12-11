import { error } from '@sveltejs/kit';
import { api, rethrowAsPageError, type Asset } from '#lib/server/api.js';

/** Loads an asset for a page under /workshops/{slug}/inventory/{id}; 404 if
 * it is not there, not visible, or belongs to another workshop. */
export async function loadAsset(locals: App.Locals, slug: string, id: string): Promise<Asset> {
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	let asset: Asset;
	try {
		asset = await api<Asset>(locals, `/v1/assets/${id}`);
	} catch (err) {
		rethrowAsPageError(err);
	}
	if (asset.workshop?.slug !== slug) error(404, 'Not found');
	return asset;
}
