import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { BAD_PRICE } from '#lib/server/stock-form.js';
import { sentOutOf } from '#lib/server/vehicle-actions.js';
import { loadSentOutForm } from '#lib/server/vehicle-load.js';
import type { Actions, PageServerLoad } from './$types';

// Parts to a specialist. ?bags=: ids of those ticked already.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const { asset, workshop, bags, shops } = await loadSentOutForm(locals, params, url);
	const asked = (url.searchParams.get('bags') ?? '').split(',').map(Number);
	return { asset, workshop, bags, shops, chosen: bags.filter((b) => asked.includes(b.id)).map((b) => b.id) };
};

export const actions: Actions = {
	default: async ({ request, locals, params, cookies }) => {
		const { bad, body } = sentOutOf(await request.formData());
		if (bad) return fail(400, { sentError: BAD_PRICE });
		const r = await tryApi(() => api<{ id: number }>(locals, `/v1/assets/${params.id}/sent-out`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { sentError: r.message });
		flash(cookies, `Sent out to ${body.shop}.`);
		redirect(303, `/w/${params.slug}/${params.section}/${params.id}?tab=bags#sent-${r.value.id}`);
	}
};
