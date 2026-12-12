import { api, workshopApi, type AssetList, type WorkshopLogEntry } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// The Feed: the inventory's latest changes and the latest logbook entries.
export const load: PageServerLoad = async ({ locals, params }) => {
	const [recent, log] = await Promise.all([
		api<AssetList>(locals, `${workshopApi(params.slug)}/assets?page=1`),
		api<{ entries: WorkshopLogEntry[] }>(locals, `${workshopApi(params.slug)}/log`)
	]);
	return { recent, log: log.entries };
};
