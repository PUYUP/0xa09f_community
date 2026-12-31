import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { loadReceipt } from '#lib/server/receipt-load.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params }) => ({ receipt: await loadReceipt(locals, params.slug, params.rid) });

export const actions: Actions = {
	delete: async ({ locals, params, cookies }) => {
		if (!/^\d{1,18}$/.test(params.rid)) return fail(404, { error: 'Receipt not found.' });
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/receipts/${params.rid}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Receipt deleted. Its parts left the stock again.');
		redirect(303, `/w/${params.slug}/receipts`);
	},
	removeFile: async ({ request, locals, params, cookies }) => {
		const id = String((await request.formData()).get('file_id') ?? '');
		if (!/^\d{1,18}$/.test(id) || !/^\d{1,18}$/.test(params.rid)) return fail(404, { error: 'That file is not on this receipt.' });
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/receipts/${params.rid}/files/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'File removed.');
	}
};
