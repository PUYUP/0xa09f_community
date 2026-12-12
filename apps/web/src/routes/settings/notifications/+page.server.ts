import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type NotificationSetting } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.accessToken) redirect(303, '/login');
	const r = await api<{ settings: NotificationSetting[] }>(locals, '/v1/notification-settings');
	return { settings: r.settings };
};

export const actions: Actions = {
	save: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const current = await api<{ settings: NotificationSetting[] }>(locals, '/v1/notification-settings');
		// An unticked checkbox is simply absent from the form, so every
		// changeable kind is sent explicitly as on or off.
		const email: Record<string, boolean> = {};
		for (const s of current.settings) {
			if (s.email_available && !s.email_locked) email[s.kind] = data.has(`email:${s.kind}`);
		}
		const r = await tryApi(() => api(locals, '/v1/notification-settings', { method: 'PUT', body: { email } }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Email settings saved.');
	},
	// The weekly summary, now: to see what it looks like.
	sendDigest: async ({ locals, cookies }) => {
		const r = await tryApi(() => api<{ sent: boolean }>(locals, '/v1/me/digest', { method: 'POST' }));
		if (!r.ok) return fail(r.status, { digestError: r.message });
		if (!r.value.sent) return { digestNote: 'Nothing happened in your workshops this week, so there is nothing to send yet.' };
		flash(cookies, "This week's summary is on its way to your inbox.");
	}
};
