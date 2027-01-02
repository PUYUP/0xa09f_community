import { error, redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, type Asset } from '#lib/server/api.js';

/** Loads an asset for a page under /w/{slug}/<section>/{id}; 404 if it is not
 * there or not visible. One that went to another workshop since (a printed
 * label, an old link): the same page there. For now, not for good: it can
 * come back. */
export async function loadAsset(locals: App.Locals, slug: string, id: string, url: URL): Promise<Asset> {
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
	let asset: Asset;
	try {
		asset = await api<Asset>(locals, `/v1/assets/${id}`);
	} catch (err) {
		rethrowAsPageError(err);
	}
	const now = asset.workshop?.slug;
	if (!now) error(404, 'Not found');
	if (now !== slug) redirect(302, `/w/${now}${url.pathname.slice(`/w/${encodeURIComponent(slug)}`.length)}${url.search}`);
	return asset;
}

/** Where an item's page is now, for an address under a workshop that is not
 * there (any more, or for this visitor). Null: not an item's, or not visible. */
export async function movedItem(locals: App.Locals, url: URL): Promise<string | null> {
	const m = /^\/w\/[^/]+(\/(?:repairs|projects|tools)\/(\d{1,18})(?:\/.*)?)$/.exec(url.pathname);
	if (!m) return null;
	const asset = await api<Asset>(locals, `/v1/assets/${m[2]}`).catch(() => null);
	return asset?.workshop ? `/w/${asset.workshop.slug}${m[1]}${url.search}` : null;
}
