import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { BAD_PRICE } from '#lib/server/stock-form.js';
import { sentOutOf } from '#lib/server/vehicle-actions.js';
import { loadSentOutForm } from '#lib/server/vehicle-load.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, url }) => {
	const { asset, workshop, bags, shops, sent } = await loadSentOutForm(locals, params, url);
	const one = sent.find((s) => String(s.id) === params.sid);
	if (!one) error(404, "That is no longer on this vehicle's list.");
	return { asset, workshop, bags, shops, sent: one };
};

export const actions: Actions = {
	default: async ({ request, locals, params, cookies }) => {
		if (!/^\d{1,18}$/.test(params.sid)) error(404, 'Not found');
		const { bad, body } = sentOutOf(await request.formData());
		if (bad) return fail(400, { sentError: BAD_PRICE });
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/sent-out/${params.sid}`, { method: 'PUT', body }));
		if (!r.ok) return fail(r.status, { sentError: r.message });
		flash(cookies, 'Saved.');
		redirect(303, `/w/${params.slug}/${params.section}/${params.id}?tab=bags#sent-${params.sid}`);
	}
};
