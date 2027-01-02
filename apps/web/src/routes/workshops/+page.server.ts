import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Handover, type MyInvitation, type Workshop, workshopApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { rememberWorkshopList } from '#lib/server/workshop-back.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url, cookies }) => {
	if (!locals.accessToken) redirect(303, '/login');
	rememberWorkshopList(cookies, url);
	const q = url.searchParams.get('q')?.trim().slice(0, 200) ?? '';
	const [mine, invites, offers] = await Promise.all([
		api<{ workshops: Workshop[] }>(locals, `/v1/workshops${q ? `?q=${encodeURIComponent(q)}` : ''}`),
		api<{ invitations: MyInvitation[] }>(locals, '/v1/invitations'),
		api<{ handovers: Handover[] }>(locals, '/v1/handovers')
	]);
	return { workshops: mine.workshops, invitations: invites.invitations, handovers: offers.handovers, q };
};

export const actions: Actions = {
	accept: async ({ request, locals, cookies }) => {
		const id = Number((await request.formData()).get('id'));
		const r = await tryApi(() =>
			api<{ workshop_slug?: string }>(locals, `/v1/invitations/${id}/accept`, { method: 'POST' })
		);
		if (!r.ok) return fail(r.status, { error: r.message });
		const slug = r.value.workshop_slug;
		if (!slug) redirect(303, '/workshops');
		const joined = await api<Workshop>(locals, workshopApi(slug));
		flash(cookies, `You joined ${joined.name}.`);
		redirect(303, `/w/${slug}`);
	},

	decline: async ({ request, locals, cookies }) => {
		const id = Number((await request.formData()).get('id'));
		const r = await tryApi(() => api(locals, `/v1/invitations/${id}/decline`, { method: 'POST' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Invitation declined.');
	}
};
