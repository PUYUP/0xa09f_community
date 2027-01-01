import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { loadEstimate } from '#lib/server/invoice.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params }) => ({ estimate: await loadEstimate(locals, params.slug, params.eid) });

const ID = /^\d{1,18}$/;
const DONE: Record<string, string> = { draft: 'Back to a draft.', sent: 'Marked as sent.', approved: 'Approved by the customer.', refused: 'Refused by the customer.' };
export const actions: Actions = {
	// status: what it is now; on: the day that happened (else today); back=1: the answer is taken back
	status: async ({ request, locals, params, cookies }) => {
		if (!ID.test(params.eid)) return fail(404, { error: 'Estimate not found.' });
		const data = await request.formData();
		const status = String(data.get('status') ?? '');
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/estimates/${params.eid}/status`, { method: 'PUT', body: { status, on: String(data.get('on') ?? '') } }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, data.get('back') === '1' ? 'The answer is taken back.' : DONE[status]);
	},
	delete: async ({ locals, params, cookies }) => {
		if (!ID.test(params.eid)) return fail(404, { error: 'Estimate not found.' });
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/estimates/${params.eid}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Estimate deleted.');
		redirect(303, `/w/${params.slug}/estimates`);
	}
};
