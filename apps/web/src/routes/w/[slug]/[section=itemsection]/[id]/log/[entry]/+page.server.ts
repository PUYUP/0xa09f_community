import { error } from '@sveltejs/kit';
import { api, rethrowAsPageError, type LogEntry, type Thread } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { inSection } from '#lib/server/item-section.js';
import { commentActions } from '#lib/server/comment-actions.js';
import type { Actions, PageServerLoad } from './$types';

// One logbook entry on a page of its own, with its comments (Threads-like):
// shareable, the place notifications about its comments link to.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	if (!/^\d{1,18}$/.test(params.entry)) error(404, 'Not found');
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	const sort = url.searchParams.get('sort') === 'new' ? '?sort=new' : '';
	try {
		const r = await api<{ entry: LogEntry; thread: Thread }>(locals, `/v1/assets/${asset.id}/log/${params.entry}${sort}`);
		return { asset, entry: r.entry, thread: r.thread };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

export const actions: Actions = { ...commentActions };
