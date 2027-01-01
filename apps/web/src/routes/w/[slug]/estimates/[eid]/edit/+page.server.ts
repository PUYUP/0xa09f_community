import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Estimate } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { invoiceOf, loadEstimate } from '#lib/server/invoice.js';
import { mayAdd } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, parent }) => {
	const [{ workshop }, estimate] = await Promise.all([parent(), loadEstimate(locals, params.slug, params.eid)]);
	const page = `/w/${params.slug}/estimates/${params.eid}`;
	mayAdd(workshop, page);
	if (estimate.answered_on) redirect(303, page); // what the customer agreed to stays as it is
	return { estimate };
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const { error: bad, values, body } = invoiceOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		if (!/^\d{1,18}$/.test(params.eid)) return fail(404, { error: 'Estimate not found.', values });
		const r = await tryApi(() => api<Estimate>(locals, `${workshopApi(params.slug)}/estimates/${params.eid}`, { method: 'PUT', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		flash(cookies, 'Estimate saved.');
		redirect(303, `/w/${params.slug}/estimates/${params.eid}`);
	}
};
