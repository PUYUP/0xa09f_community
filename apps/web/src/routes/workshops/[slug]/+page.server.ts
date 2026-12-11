import { api, workshopApi, type AssetList } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// The Overview shows the inventory at a glance: counts and the latest items.
export const load: PageServerLoad = async ({ locals, params }) => ({
	recent: await api<AssetList>(locals, `${workshopApi(params.slug)}/assets?page=1`)
});
