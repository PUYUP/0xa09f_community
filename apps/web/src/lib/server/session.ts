/**
 * Token cookies. Only the SvelteKit server reads them (httpOnly); the browser
 * never sees a token. `secure` is on by default outside dev.
 */
import type { Cookies } from '@sveltejs/kit';
import type { Tokens } from './allauth.js';

const ACCESS = 'a09f_at';
const REFRESH = 'a09f_rt';
const FLOW = 'a09f_flow';

const base = { path: '/', httpOnly: true, sameSite: 'lax' } as const;
const REFRESH_MAX_AGE = 60 * 60 * 24 * 30; // matches JWT_REFRESH_TTL
const FLOW_MAX_AGE = 60 * 15; // a signup/login code is valid for minutes, not days

/** Seconds until the JWT expires (no signature check: the Go API verifies). */
export function secondsLeft(jwt: string): number {
	try {
		const payload = JSON.parse(atob(jwt.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')));
		return typeof payload.exp === 'number' ? payload.exp - Math.floor(Date.now() / 1000) : 0;
	} catch {
		return 0;
	}
}

export function readTokens(cookies: Cookies) {
	return { access: cookies.get(ACCESS), refresh: cookies.get(REFRESH) };
}

export function writeTokens(cookies: Cookies, t: Tokens) {
	cookies.set(ACCESS, t.access, { ...base, maxAge: Math.max(secondsLeft(t.access), 0) });
	cookies.set(REFRESH, t.refresh, { ...base, maxAge: REFRESH_MAX_AGE });
	cookies.delete(FLOW, base);
}

export function clearTokens(cookies: Cookies) {
	cookies.delete(ACCESS, base);
	cookies.delete(REFRESH, base);
	cookies.delete(FLOW, base);
}

/** The allauth session token of an unfinished signup/login (between "send code" and "enter code"). */
export const flow = {
	get: (cookies: Cookies) => cookies.get(FLOW),
	set: (cookies: Cookies, token: string) => cookies.set(FLOW, token, { ...base, maxAge: FLOW_MAX_AGE }),
	clear: (cookies: Cookies) => cookies.delete(FLOW, base)
};
