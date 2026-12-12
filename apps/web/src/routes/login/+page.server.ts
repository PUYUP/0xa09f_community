import { redirect } from '@sveltejs/kit';
import { google, passwordLogin } from '#lib/server/auth-actions.js';
import { rememberNext, safeNext } from '#lib/server/next.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = ({ locals, cookies, url }) => {
	if (locals.accessToken) redirect(303, safeNext(url.searchParams.get('next')));
	rememberNext(cookies, url); // ?next=: back there after logging in
};

export const actions: Actions = { login: passwordLogin, google };
