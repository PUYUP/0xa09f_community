/**
 * Where "←" at the top of a workshop goes back to: My workshops for its
 * members, Discover for everyone else, and to the exact list they came from
 * (search and page included). The lists remember their URL in a cookie, so
 * this still works after moving between a workshop's tabs.
 */
import type { Cookies } from '@sveltejs/kit';

const COOKIE = 'a09f_workshop_list';
const MINE = '/workshops';
const DISCOVER = '/workshops/discover';

/** Called by the two list pages. */
export function rememberWorkshopList(cookies: Cookies, url: URL) {
	cookies.set(COOKIE, (url.pathname + url.search).slice(0, 300), { path: '/', httpOnly: true, sameSite: 'lax', maxAge: 60 * 60 * 24 });
}

export function workshopBackLink(cookies: Cookies, isMember: boolean): { href: string; label: string } {
	const list = isMember ? MINE : DISCOVER;
	const label = isMember ? 'My workshops' : 'Discover';
	const last = cookies.get(COOKIE) ?? '';
	// Only reuse the remembered URL when it is that same list (with its ?q= / ?page=).
	const path = last.split('?')[0];
	return { href: path === list ? last : list, label };
}

