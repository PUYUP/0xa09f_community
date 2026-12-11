import { redirect } from '@sveltejs/kit';
import { safeBack } from '#lib/server/redirect.js';
import { snoozeProfileNudge } from '#lib/server/profile-nudge.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = () => redirect(303, '/');

export const actions: Actions = {
	// "Not now": hide the banner and go back to the page it was on.
	later: async ({ request, cookies }) => {
		snoozeProfileNudge(cookies);
		redirect(303, safeBack((await request.formData()).get('back')));
	}
};
