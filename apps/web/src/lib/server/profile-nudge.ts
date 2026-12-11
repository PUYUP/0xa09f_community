/**
 * The "Choose your name and handle" banner, shown to members who still have
 * no name yet (only their random starting handle). "Not now" hides it with a
 * cookie for 30 days; it also goes away for good once they pick a name or
 * a handle.
 */
import type { Cookies } from '@sveltejs/kit';
import type { Me } from '#lib/server/api.js';

const COOKIE = 'a09f_profile_nudge';

export function needsProfileNudge(me: Me, cookies: Cookies): boolean {
	return !me.display_name && cookies.get(COOKIE) !== 'later';
}

export function snoozeProfileNudge(cookies: Cookies) {
	cookies.set(COOKIE, 'later', { path: '/', httpOnly: true, sameSite: 'lax', maxAge: 60 * 60 * 24 * 30 });
}
