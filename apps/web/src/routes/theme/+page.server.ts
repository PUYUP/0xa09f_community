import { redirect } from '@sveltejs/kit';
import { isTheme } from '#lib/theme.js';
import { writeTheme } from '#lib/server/theme.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = () => redirect(303, '/');

export const actions: Actions = {
	// The footer's Light / Dark / System buttons. Works without JavaScript;
	// with it, the page switches at once and this only stores the choice.
	default: async ({ request, cookies }) => {
		const data = await request.formData();
		const theme = data.get('theme');
		if (isTheme(theme)) writeTheme(cookies, theme);
		const back = String(data.get('back') ?? '/');
		redirect(303, back.startsWith('/') && !back.startsWith('//') ? back : '/');
	}
};
