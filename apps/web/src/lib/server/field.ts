/**
 * Which field of work someone looks at on the pages that show everyone's
 * (Feed, Discover, Search, Needs help, Tags): electronics, vehicles or ('')
 * both. Kept in a cookie, so it stays as chosen on this device, and works
 * without an account and without JavaScript.
 */
import type { Cookies } from '@sveltejs/kit';
import { isWorkField, type WorkField } from '#lib/fields.js';

const COOKIE = 'a09f_field';

export function readField(cookies: Cookies): WorkField | '' {
	const v = cookies.get(COOKIE);
	return isWorkField(v) ? v : '';
}

export function writeField(cookies: Cookies, field: WorkField | '') {
	if (field) cookies.set(COOKIE, field, { path: '/', httpOnly: true, sameSite: 'lax', maxAge: 60 * 60 * 24 * 365 });
	else cookies.delete(COOKIE, { path: '/' });
}

/** Adds the field looked at to a query for the API. */
export function withField(locals: App.Locals, qs: URLSearchParams): URLSearchParams {
	if (locals.field) qs.set('field', locals.field);
	return qs;
}
