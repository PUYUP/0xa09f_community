import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type MyInvitation, type Workshop } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.accessToken) redirect(303, '/login');
	const [mine, invites] = await Promise.all([
		api<{ workshops: Workshop[] }>(locals, '/v1/workshops'),
		api<{ invitations: MyInvitation[] }>(locals, '/v1/invitations')
	]);
	return { workshops: mine.workshops, invitations: invites.invitations };
};

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

export const actions: Actions = {
	create: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const name = field(data, 'name');
		const description = field(data, 'description');
		if (!name) return fail(400, { create: true, name, description, error: 'Please give the workshop a name.' });

		const r = await tryApi(() =>
			api<Workshop>(locals, '/v1/workshops', { method: 'POST', body: { name, description } })
		);
		if (!r.ok) return fail(r.status, { create: true, name, description, error: r.message });
		flash(cookies, `Workshop "${r.value.name}" created.`);
		redirect(303, `/workshops/${r.value.slug}`);
	},

	accept: async ({ request, locals, cookies }) => {
		const id = Number((await request.formData()).get('id'));
		const r = await tryApi(() =>
			api<{ workshop_slug?: string }>(locals, `/v1/invitations/${id}/accept`, { method: 'POST' })
		);
		if (!r.ok) return fail(r.status, { error: r.message });
		const slug = r.value.workshop_slug;
		if (!slug) redirect(303, '/workshops');
		const joined = await api<Workshop>(locals, `/v1/workshops/${slug}`);
		flash(cookies, `You joined ${joined.name}.`);
		redirect(303, `/workshops/${slug}`);
	},

	decline: async ({ request, locals, cookies }) => {
		const id = Number((await request.formData()).get('id'));
		const r = await tryApi(() => api(locals, `/v1/invitations/${id}/decline`, { method: 'POST' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Invitation declined.');
	}
};
