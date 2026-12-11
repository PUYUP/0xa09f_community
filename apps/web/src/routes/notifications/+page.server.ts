import { fail, redirect } from '@sveltejs/kit';
import { safeBack } from '#lib/server/redirect.js';
import { api, tryApi, type NotificationItem } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

const rtf = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });
const STEPS: [Intl.RelativeTimeFormatUnit, number][] = [
	['year', 31536000],
	['month', 2592000],
	['week', 604800],
	['day', 86400],
	['hour', 3600],
	['minute', 60]
];

/** "5 minutes ago", computed on the server so the page renders identically. */
function ago(iso: string) {
	const seconds = (new Date(iso).getTime() - Date.now()) / 1000;
	for (const [unit, size] of STEPS) {
		if (Math.abs(seconds) >= size) return rtf.format(Math.round(seconds / size), unit);
	}
	return 'just now';
}

export const load: PageServerLoad = async ({ locals, url }) => {
	if (!locals.accessToken) redirect(303, '/login');
	const filter = url.searchParams.get('filter') === 'all' ? 'all' : 'unread';
	// A page at a time: ?before=<id> shows the ones older than it.
	const b = url.searchParams.get('before') ?? '';
	const before = /^\d{1,18}$/.test(b) ? b : '';
	const r = await api<{ notifications: NotificationItem[]; unread_count: number; next_before?: number }>(
		locals,
		`/v1/notifications?filter=${filter}${before ? `&before=${before}` : ''}`
	);
	return {
		filter,
		before,
		nextBefore: r.next_before ?? 0,
		notifications: r.notifications.map((n) => ({ ...n, ago: ago(n.created_at) })),
		unreadCount: r.unread_count
	};
};

/** Checkbox and button values are comma-joined id lists (grouped lines). */
function idsFrom(data: FormData) {
	return data
		.getAll('ids')
		.flatMap((v) => String(v).split(','))
		.map(Number)
		.filter((n) => Number.isInteger(n) && n > 0);
}

const DONE = { read: 'Marked as read.', unread: 'Marked as unread.', delete: 'Deleted.' } as const;

export const actions: Actions = {
	bulk: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const action = String(data.get('action') ?? '');
		const ids = idsFrom(data);
		if (!ids.length) return fail(400, { error: 'Tick at least one notification first.' });
		if (!(action in DONE)) return fail(400, { error: 'Choose what to do with them.' });
		const r = await tryApi(() =>
			api(locals, '/v1/notifications/bulk', { method: 'POST', body: { action, ids } })
		);
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, DONE[action as keyof typeof DONE]);
	},

	readAll: async ({ locals, cookies }) => {
		const r = await tryApi(() => api(locals, '/v1/notifications/read-all', { method: 'POST' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'All notifications marked as read.');
	},

	/** Clicking a notification marks it read, then goes where it points. */
	open: async ({ request, locals }) => {
		const data = await request.formData();
		const ids = idsFrom(data);
		const to = safeBack(data.get('url'), '/notifications');
		if (ids.length) {
			await tryApi(() => api(locals, '/v1/notifications/bulk', { method: 'POST', body: { action: 'read', ids } }));
		}
		// Only same-site paths: never an open redirect.
		redirect(303, to);
	}
};
