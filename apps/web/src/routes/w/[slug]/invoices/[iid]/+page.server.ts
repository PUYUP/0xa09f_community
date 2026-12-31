import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { loadInvoice } from '#lib/server/invoice.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params }) => ({ invoice: await loadInvoice(locals, params.slug, params.iid) });

const ID = /^\d{1,18}$/;
export const actions: Actions = {
	// paid=1: paid (on paid_on, or else today); paid=0: not after all
	paid: async ({ request, locals, params, cookies }) => {
		if (!ID.test(params.iid)) return fail(404, { error: 'Invoice not found.' });
		const data = await request.formData();
		const paid = data.get('paid') === '1';
		const paid_on = paid ? String(data.get('paid_on') || new Date().toISOString().slice(0, 10)) : '';
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/invoices/${params.iid}/paid`, { method: 'PUT', body: { paid_on } }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, paid ? 'Marked as paid.' : 'Marked as not paid.');
	},
	delete: async ({ locals, params, cookies }) => {
		if (!ID.test(params.iid)) return fail(404, { error: 'Invoice not found.' });
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/invoices/${params.iid}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Invoice deleted.');
		redirect(303, `/w/${params.slug}/invoices`);
	}
};
