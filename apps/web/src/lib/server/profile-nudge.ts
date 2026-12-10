/**
 * The "Choose your name and handle" banner, shown to members who still have
 * the random handle from sign-up and no name. "Not now" hides it with a
 * cookie for 30 days; it also goes away for good once they pick a name or
 * a handle.
 */
import type { Cookies } from '@sveltejs/kit';
import type { Me } from '#lib/server/api.js';
import { isStarterHandle } from '#lib/people.js';

const COOKIE = 'a09f_profile_nudge';

export function needsProfileNudge(me: Me, cookies: Cookies): boolean {
	return !me.display_name && isStarterHandle(me.handle) && cookies.get(COOKIE) !== 'later';
}

export function snoozeProfileNudge(cookies: Cookies) {
	cookies.set(COOKIE, 'later', { path: '/', httpOnly: true, sameSite: 'lax', maxAge: 60 * 60 * 24 * 30 });
}
