import type { Cookies } from '@sveltejs/kit';

/**
 * Where to go after logging in: the page that sent the person to /login
 * (?next=/w/…, e.g. "Log in to comment"), kept in a short-lived cookie so
 * every way of logging in (password, code, Google, finishing a sign-up)
 * returns there. Only paths on this site; anything else goes home.
 */
const COOKIE = 'a09f_next';

export function safeNext(value: string | null | undefined): string {
	const v = (value ?? '').trim();
	if (!v.startsWith('/') || v.startsWith('//') || v.startsWith('/\\') || /^\/(login|signup|logout)(\/|$|\?)/.test(v) || v.length > 500) return '/';
	return v;
}

/** On /login or /signup with ?next=: remember it (10 minutes). */
export function rememberNext(cookies: Cookies, url: URL) {
	const next = safeNext(url.searchParams.get('next'));
	if (next !== '/') cookies.set(COOKIE, next, { path: '/', httpOnly: true, sameSite: 'lax', maxAge: 600 });
}

/** After logging in: the remembered page (once), else home. */
export function takeNext(cookies: Cookies): string {
	const next = safeNext(cookies.get(COOKIE));
	cookies.delete(COOKIE, { path: '/' });
	return next;
}
