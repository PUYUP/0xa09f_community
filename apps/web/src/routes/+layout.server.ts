import { api, ApiError, type Me } from '#lib/server/api.js';
import { takeFlash } from '#lib/server/flash.js';
import { needsProfileNudge } from '#lib/server/profile-nudge.js';
import { GOOGLE_CLIENT_SECRET } from '$app/env/private';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals, cookies }) => {
	// Re-runs after every form action (invalidateAll / redirect), which is
	// exactly when a flash message is waiting.
	const flash = takeFlash(cookies);
	const theme = locals.theme;
	const showField = locals.field;
	// The Google button's code flow needs the client secret (server side only).
	const googleCodeFlow = Boolean(GOOGLE_CLIENT_SECRET);
	if (!locals.accessToken) return { me: null, flash, theme, showField, googleCodeFlow };
	try {
		const [me, count] = await Promise.all([
			api<Me>(locals, '/v1/me'),
			api<{ unread_count: number; unread_messages: number }>(locals, '/v1/notifications/count')
		]);
		return { me, flash, theme, showField, unreadNotifications: count.unread_count, unreadMessages: count.unread_messages, profileNudge: needsProfileNudge(me, cookies) };
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) return { me: null, flash, theme, showField, googleCodeFlow };
		throw err;
	}
};
