import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Visibility, type Workshop } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals }) => {
	if (!locals.accessToken) redirect(303, '/login');
};

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

const VISIBILITIES: Visibility[] = ['private', 'members', 'public'];

export const actions: Actions = {
	default: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const name = field(data, 'name');
		const description = field(data, 'description');
		const picked = field(data, 'visibility') as Visibility;
		const visibility = VISIBILITIES.includes(picked) ? picked : 'private';
		// Its handle (a09f.com/w/…): empty lets the API make one from the name.
		const slug = field(data, 'slug').toLowerCase();
		const fields = data.getAll('fields').map(String);
		if (!name) return fail(400, { name, description, visibility, slug, fields, error: 'Please give the workshop a name.' });

		const r = await tryApi(() =>
			api<Workshop>(locals, '/v1/workshops', { method: 'POST', body: { name, description, visibility, slug, fields } })
		);
		if (!r.ok) return fail(r.status, { name, description, visibility, slug, fields, error: r.message });
		flash(cookies, `Workshop "${r.value.name}" created. You can add a logo and invite people now.`);
		redirect(303, `/w/${r.value.slug}`);
	}
};
