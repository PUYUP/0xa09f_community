import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type InvoiceList } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// What customers were billed, the newest first (?unpaid=1: not paid yet;
// ?before=<id>: older ones). The workshop's people only.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const unpaid = url.searchParams.get('unpaid') === '1';
	const asked = url.searchParams.get('before') ?? '';
	const before = /^\d{1,18}$/.test(asked) ? asked : '';
	const q = new URLSearchParams({ ...(unpaid ? { unpaid: '1' } : {}), ...(before ? { before } : {}) });
	const r = await tryApi(() => api<InvoiceList>(locals, `${workshopApi(params.slug)}/invoices?${q}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return { list: r.value, unpaid, older: !!before };
};
