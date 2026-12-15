import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Me } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.accessToken) redirect(303, '/login');
	return { profile: await api<Me>(locals, '/v1/me') };
};

export const actions: Actions = {
	save: async ({ request, locals, cookies }) => {
		if (!locals.accessToken) redirect(303, '/login');
		const data = await request.formData();
		const input = {
			display_name: String(data.get('display_name') ?? ''),
			handle: String(data.get('handle') ?? ''),
			bio: String(data.get('bio') ?? '')
		};
		const r = await tryApi(() => api<Me>(locals, '/v1/me', { method: 'PATCH', body: input }));
		// Give back what was typed, so a refused handle does not wipe the form.
		if (!r.ok) return fail(r.status, { error: r.message, field: r.field, values: input });
		flash(cookies, 'Profile saved.');
	},

	removePhoto: async ({ locals, cookies }) => {
		if (!locals.accessToken) redirect(303, '/login');
		const r = await tryApi(() => api(locals, '/v1/me/avatar', { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Profile photo removed. Your initial is shown instead.');
	}
};
