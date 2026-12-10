/**
 * One-time messages ("Workshop created.") that survive a redirect.
 *
 * A form action calls `flash(cookies, ...)`; the root layout load reads and
 * clears it on the next render and the layout shows it as a toast (or as a
 * plain banner when JavaScript is off). Works for actions that redirect and
 * for actions that stay on the page.
 */
import type { Cookies } from '@sveltejs/kit';

export type Flash = { id: string; type: 'success' | 'info' | 'error'; message: string };

const COOKIE = 'a09f_flash';
const options = { path: '/', httpOnly: true, sameSite: 'lax', maxAge: 60 } as const;

export function flash(cookies: Cookies, message: string, type: Flash['type'] = 'success') {
	const value: Flash = { id: crypto.randomUUID(), type, message };
	cookies.set(COOKIE, JSON.stringify(value), options);
}

/** Returns the pending message, if any, and clears it. */
export function takeFlash(cookies: Cookies): Flash | null {
	const raw = cookies.get(COOKIE);
	if (!raw) return null;
	cookies.delete(COOKIE, options);
	try {
		const f = JSON.parse(raw) as Flash;
		return f && typeof f.message === 'string' ? f : null;
	} catch {
		return null;
	}
}
