import { redirect } from '@sveltejs/kit';
import { snoozeProfileNudge } from '#lib/server/profile-nudge.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = () => redirect(303, '/');

export const actions: Actions = {
	// "Not now": hide the banner and go back to the page it was on.
	later: async ({ request, cookies }) => {
		snoozeProfileNudge(cookies);
		const back = String((await request.formData()).get('back') ?? '/');
		// Only paths on this site (not "//elsewhere.example").
		redirect(303, back.startsWith('/') && !back.startsWith('//') ? back : '/');
	}
};
