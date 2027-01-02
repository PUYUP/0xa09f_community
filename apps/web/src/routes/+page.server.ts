import { api, tryApi, type FeedPage, type HelpPage, type NotificationSetting } from '#lib/server/api.js';
import { fail } from '@sveltejs/kit';
import { flash } from '#lib/server/flash.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { withField } from '#lib/server/field.js';
import { feedQuery } from '#lib/server/feed.js';
import type { Actions, PageServerLoad } from './$types';

// The home page: who needs help (the newest few) and the feed: what happens across a09f (public workshops, "a09f
// members" ones when signed in, and one's own).
export const load: PageServerLoad = async ({ locals, url }) => {
	const [feed, help, settings] = await Promise.all([
		api<FeedPage>(locals, `/v1/feed?${withField(locals, feedQuery(url))}`),
		api<HelpPage>(locals, `/v1/help?${withField(locals, new URLSearchParams())}`),
		locals.accessToken ? api<{ settings: NotificationSetting[] }>(locals, '/v1/notification-settings').catch(() => null) : null
	]);
	// Signed in without the weekly summary: offer it (one line).
	const offerWeekly = settings ? !settings.settings.find((s) => s.kind === 'digest.weekly')?.email_enabled : false;
	return { feed, help: { items: help.items.slice(0, 3), total: help.total }, offerWeekly };
};

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = {
	...commentActions,
	// "Get a weekly summary by email": turns it on (Email settings turns it off).
	weeklyOn: async ({ locals, cookies }) => {
		const r = await tryApi(() => api(locals, '/v1/notification-settings', { method: 'PUT', body: { email: { 'digest.weekly': true } } }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Done. Your weekly summary comes every Monday.');
	}
};
