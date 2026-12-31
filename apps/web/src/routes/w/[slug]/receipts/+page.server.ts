import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type ReceiptList } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// What the workshop bought, the newest first (?before=<id>: older ones).
// Its people only, like prices.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asked = url.searchParams.get('before') ?? '';
	const before = /^\d{1,18}$/.test(asked) ? asked : '';
	const r = await tryApi(() => api<ReceiptList>(locals, `${workshopApi(params.slug)}/receipts${before ? `?before=${before}` : ''}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { list: r.value, older: !!before };
};
