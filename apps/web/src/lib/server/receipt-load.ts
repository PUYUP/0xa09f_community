import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Receipt } from '#lib/server/api.js';

/** A receipt, for the workshop's people; anyone else: not found. */
export async function loadReceipt(locals: App.Locals, slug: string, rid: string): Promise<Receipt> {
	if (!/^\d{1,18}$/.test(rid)) error(404, 'Not found');
	const r = await tryApi(() => api<Receipt>(locals, `${workshopApi(slug)}/receipts/${rid}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return r.value;
}
