import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Invoice } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { invoiceOf, loadInvoice } from '#lib/server/invoice.js';
import { mayAdd } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, parent }) => {
	const [{ workshop }, invoice] = await Promise.all([parent(), loadInvoice(locals, params.slug, params.iid)]);
	mayAdd(workshop, `/w/${params.slug}/invoices/${params.iid}`);
	return { invoice };
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const { error: bad, values, body } = invoiceOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		if (!/^\d{1,18}$/.test(params.iid)) return fail(404, { error: 'Invoice not found.', values });
		const r = await tryApi(() => api<Invoice>(locals, `${workshopApi(params.slug)}/invoices/${params.iid}`, { method: 'PUT', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		flash(cookies, 'Invoice saved.');
		redirect(303, `/w/${params.slug}/invoices/${params.iid}`);
	}
};
