/**
 * The theme choice lives in a cookie, so the server renders the right
 * colours straight away (no white flash before JavaScript runs).
 */
import type { Cookies } from '@sveltejs/kit';
import { isTheme, type Theme } from '#lib/theme.js';

const COOKIE = 'a09f_theme';

export function readTheme(cookies: Cookies): Theme {
	const v = cookies.get(COOKIE);
	return isTheme(v) ? v : 'system';
}

export function writeTheme(cookies: Cookies, theme: Theme) {
	// Readable by the page's script on purpose: it is a display preference, not a secret.
	cookies.set(COOKIE, theme, { path: '/', httpOnly: false, sameSite: 'lax', maxAge: 60 * 60 * 24 * 365 });
}
