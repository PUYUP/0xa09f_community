import { redirect } from '@sveltejs/kit';
import { codeFlow, google } from '#lib/server/auth-actions.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals }) => {
	if (locals.accessToken) redirect(303, '/');
};

export const actions: Actions = { ...codeFlow('signup'), google };
