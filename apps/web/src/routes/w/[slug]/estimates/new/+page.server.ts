import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Estimate, type EstimateDraft } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { idIn, invoiceOf } from '#lib/server/invoice.js';
import { mayAdd } from '#lib/server/new-item.js';
import type { Actions, PageServerLoad } from './$types';

// An estimate for the repair in ?repair=<id>, filled in from it.
export const load: PageServerLoad = async ({ locals, params, url, parent }) => {
	const { workshop } = await parent();
	if (!workshop.my_role) error(404, 'Not found');
	mayAdd(workshop, `/w/${params.slug}/estimates`);
	const repair = idIn(url, 'repair');
	if (!repair) redirect(303, `/w/${params.slug}/estimates`);
	const r = await tryApi(() => api<EstimateDraft>(locals, `/v1/assets/${repair}/estimate-draft`));
	if (!r.ok) error(404, 'Not found');
	return { draft: r.value, today: new Date().toISOString().slice(0, 10) };
};

export const actions: Actions = {
	save: async ({ request, locals, params, url, cookies }) => {
		const { error: bad, values, body } = invoiceOf(await request.formData());
		if (bad) return fail(400, { error: bad, values });
		const r = await tryApi(() => api<Estimate>(locals, `${workshopApi(params.slug)}/estimates`, { method: 'POST', body: { ...body, repair: Number(idIn(url, 'repair')) } }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		flash(cookies, `Estimate ${r.value.number} created. Export PDF makes the copy for the customer.`);
		redirect(303, `/w/${params.slug}/estimates/${r.value.id}`);
	}
};
