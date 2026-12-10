import { redirect } from '@sveltejs/kit';
import { allauth } from '#lib/server/allauth.js';
import { flash } from '#lib/server/flash.js';
import { clearTokens } from '#lib/server/session.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = () => redirect(303, '/');

export const actions: Actions = {
	default: async ({ cookies, locals }) => {
		// Ends the Django session too, which kills the refresh token.
		if (locals.accessToken) await allauth.logout(locals.accessToken).catch(() => undefined);
		clearTokens(cookies);
		flash(cookies, 'You are logged out. See you soon!');
		redirect(303, '/');
	}
};
