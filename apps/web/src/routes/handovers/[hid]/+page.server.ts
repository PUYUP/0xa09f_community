import { error, fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type HandoverDetail, type Moved } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

const offer = (hid: string) => (/^\d{1,18}$/.test(hid) ? `/v1/handovers/${hid}` : error(404, 'Not found'));

// An item someone offers: what it is, and where it goes when accepted.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const path = offer(params.hid);
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname)}`);
	const r = await tryApi(() => api<HandoverDetail>(locals, path));
	// Taken back, expired, answered, or for another account: said in words, not "not found".
	if (!r.ok && r.status !== 404) error(r.status, r.message);
	return { handover: r.ok ? r.value : null, why: r.ok ? '' : r.message };
};

export const actions: Actions = {
	accept: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const values = { workshop: String(data.get('workshop') ?? ''), people_only: data.get('people_only') === '1' };
		const r = await tryApi(() => api<Moved>(locals, `${offer(params.hid)}/accept`, { method: 'POST', body: values }));
		if (!r.ok) return fail(r.status, { error: r.message, values });
		flash(cookies, `It is yours now, in ${r.value.workshop_name}.`);
		redirect(303, itemHref(r.value.workshop_slug, r.value.kind, r.value.asset_id));
	},

	decline: async ({ locals, params, cookies }) => {
		const r = await tryApi(() => api(locals, `${offer(params.hid)}/decline`, { method: 'POST' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Declined. It stays where it is.');
		redirect(303, '/workshops');
	}
};
