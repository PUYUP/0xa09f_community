import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type HandedOver } from '#lib/server/api.js';
import { idIn } from '#lib/server/invoice.js';
import type { PageServerLoad } from './$types';

// What went from this workshop to another, and what is on offer, the newest
// first (?before=<id>: older ones). The workshop's people only.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const before = idIn(url, 'before');
	const r = await tryApi(() => api<{ handovers: HandedOver[]; has_more: boolean }>(locals, `${workshopApi(params.slug)}/handovers${before ? `?before=${before}` : ''}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { list: r.value, older: !!before };
};
