/** Workshop form actions used on more than one page. */
import { fail, redirect, type Action } from '@sveltejs/kit';
import { api, tryApi } from './api.js';
import { flash } from './flash.js';

/** Leave the workshop (any role except owner). Content you made stays. */
export const leaveWorkshop: Action = async ({ request, locals, params, cookies }) => {
	const name = String((await request.formData()).get('workshop_name') ?? '').trim() || 'the workshop';
	const me = await api<{ user_id: number }>(locals, '/v1/me');
	const r = await tryApi(() =>
		api(locals, `/v1/workshops/${params.slug}/members/${me.user_id}`, { method: 'DELETE' })
	);
	if (!r.ok) return fail(r.status, { error: r.message });
	flash(cookies, `You left ${name}. What you made there stays on a09f.`);
	redirect(303, '/workshops');
};
