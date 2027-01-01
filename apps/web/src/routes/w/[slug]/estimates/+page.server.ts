import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type EstimateList } from '#lib/server/api.js';
import { idIn } from '#lib/server/invoice.js';
import type { PageServerLoad } from './$types';

// What repairs were going to cost, the newest first (?open=1: not answered
// yet; ?before=<id>: older ones). The workshop's people only.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const open = url.searchParams.get('open') === '1';
	const before = idIn(url, 'before');
	const q = new URLSearchParams({ ...(open ? { open: '1' } : {}), ...(before ? { before } : {}) });
	const r = await tryApi(() => api<EstimateList>(locals, `${workshopApi(params.slug)}/estimates?${q}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { list: r.value, open, older: !!before };
};
