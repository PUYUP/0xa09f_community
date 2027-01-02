import { redirect } from '@sveltejs/kit';
import { isWorkField } from '#lib/fields.js';
import { writeField } from '#lib/server/field.js';
import { safeBack } from '#lib/server/redirect.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = () => redirect(303, '/');

export const actions: Actions = {
	// "Show: All / Electronics / Vehicles" on the pages that show everyone's
	// (field-filter.svelte): remembered, and back to the page.
	default: async ({ request, cookies }) => {
		const data = await request.formData();
		const field = data.get('field');
		writeField(cookies, isWorkField(field) ? field : '');
		redirect(303, safeBack(data.get('back')));
	}
};
