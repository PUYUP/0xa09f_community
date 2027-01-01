import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Invoice, type InvoiceDraft } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { idIn, invoiceOf } from '#lib/server/invoice.js';
import { mayAdd } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

// An invoice for the repair in ?repair=<id>, filled in from it, or as its
// approved estimate ?estimate=<id> says.
export const load: PageServerLoad = async ({ locals, params, url, parent }) => {
	const { workshop } = await parent();
	if (!workshop.my_role) error(404, 'Not found');
	mayAdd(workshop, `/w/${params.slug}/invoices`);
	const [repair, estimate] = [idIn(url, 'repair'), idIn(url, 'estimate')];
	if (!repair) redirect(303, `/w/${params.slug}/invoices`);
	const r = await tryApi(() => api<InvoiceDraft>(locals, `/v1/assets/${repair}/invoice-draft${estimate ? `?estimate=${estimate}` : ''}`));
	if (!r.ok) error(404, 'Not found');
	return { draft: r.value, today: new Date().toISOString().slice(0, 10) };
};

export const actions: Actions = {
	save: async ({ request, locals, params, url, cookies }) => {
		const { error: bad, values, body } = invoiceOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		const r = await tryApi(() => api<Invoice>(locals, `${workshopApi(params.slug)}/invoices`, { method: 'POST', body: { ...body, repair: Number(idIn(url, 'repair')), estimate: Number(idIn(url, 'estimate')) } }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		flash(cookies, `Invoice ${r.value.number} created. Export PDF makes the copy for the customer.`);
		redirect(303, `/w/${params.slug}/invoices/${r.value.id}`);
	}
};
