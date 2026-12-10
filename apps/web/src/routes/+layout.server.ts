import { api, ApiError, type Me } from '#lib/server/api.js';
import { takeFlash } from '#lib/server/flash.js';
import { needsProfileNudge } from '#lib/server/profile-nudge.js';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals, cookies }) => {
	// Re-runs after every form action (invalidateAll / redirect), which is
	// exactly when a flash message is waiting.
	const flash = takeFlash(cookies);
	if (!locals.accessToken) return { me: null, flash };
	try {
		const [me, count] = await Promise.all([
			api<Me>(locals, '/v1/me'),
			api<{ unread_count: number }>(locals, '/v1/notifications/count')
		]);
		return { me, flash, unreadNotifications: count.unread_count, profileNudge: needsProfileNudge(me, cookies) };
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) return { me: null, flash };
		throw err;
	}
};
