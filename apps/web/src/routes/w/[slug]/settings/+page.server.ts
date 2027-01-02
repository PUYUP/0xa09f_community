import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Workshop, workshopApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, params }) => {
	const { workshop } = await parent();
	if (!workshop.permissions.includes('edit_settings')) redirect(303, `/w/${params.slug}`);
};

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

type Result = { update?: boolean; saved?: boolean; delete?: boolean; error?: string };

export const actions: Actions = {
	update: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const body = {
			name: field(data, 'name'),
			description: field(data, 'description'),
			visibility: field(data, 'visibility'),
			currency: field(data, 'currency'),
			fields: data.getAll('fields').map(String),
			show_parts: data.get('show_parts') === '1',
			show_hours: data.get('show_hours') === '1',
			// absent while the handle is locked (the box is disabled): unchanged
			...(data.has('slug') ? { slug: field(data, 'slug').toLowerCase() } : {})
		};
		if (!body.name) return fail(400, { update: true, error: 'Please give the workshop a name.' } satisfies Result);
		const r = await tryApi(() => api<Workshop>(locals, workshopApi(params.slug), { method: 'PATCH', body }));
		if (!r.ok) return fail(r.status, { update: true, error: r.message } satisfies Result);
		if (r.value.slug !== params.slug) {
			// A new handle: its pages live at the new address now.
			flash(cookies, `Saved. The workshop is at a09f.com/w/${r.value.slug} now; the old address leads there.`);
			redirect(303, `/w/${r.value.slug}/settings`);
		}
		flash(cookies, 'Changes saved.');
		return { update: true, saved: true } satisfies Result;
	},

	removeLogo: async ({ locals, params, cookies }) => {
		const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/logo`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message } satisfies Result);
		flash(cookies, 'Logo removed. The initials are shown instead.');
	},

	delete: async ({ request, locals, params, cookies }) => {
		const confirmName = field(await request.formData(), 'confirm_name');
		const r = await tryApi(() =>
			api(locals, workshopApi(params.slug), { method: 'DELETE', body: { confirm_name: confirmName } })
		);
		if (!r.ok) return fail(r.status, { delete: true, error: r.message } satisfies Result);
		flash(cookies, `Workshop "${confirmName}" deleted.`);
		redirect(303, '/workshops');
	}
};
