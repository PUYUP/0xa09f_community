/**
 * Step 3 of signup: choose a password. Reached right after the email code is
 * verified, while the member is logged in and has no password yet.
 */
import { fail, redirect } from '@sveltejs/kit';
import { allauth, allErrors, tokensOf } from '#lib/server/allauth.js';
import { flash } from '#lib/server/flash.js';
import { clearTokens, writeTokens } from '#lib/server/session.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals }) => {
	if (!locals.accessToken) redirect(303, '/login');
	const r = await allauth.session(locals.accessToken);
	const user = r.data?.user;
	if (r.status !== 200 || !user) redirect(303, '/login');
	if (user.has_usable_password) redirect(303, '/');
	return { email: user.email };
};

export const actions: Actions = {
	default: async ({ request, cookies, locals }) => {
		if (!locals.accessToken) redirect(303, '/login');
		const password = (await request.formData()).get('password');
		if (typeof password !== 'string' || !password) {
			return fail(400, { errors: ['Please choose a password.'], expired: false });
		}

		const session = await allauth.session(locals.accessToken);
		const email = session.data?.user?.email;
		const r = await allauth.setPassword(locals.accessToken, password);

		if (r.status === 401) {
			// Too long since the code was verified ("recent login" expired).
			return fail(401, {
				errors: ['For your security this page timed out. Log in with an email code, then set your password.'],
				expired: true
			});
		}
		if (r.status !== 200) return fail(400, { errors: allErrors(r), expired: false });

		// Django signs out every session when the password is set, which also
		// kills our tokens. Log straight back in with the new password.
		const login = email ? tokensOf(await allauth.login(email, password)) : null;
		if (!login) {
			clearTokens(cookies);
			redirect(303, '/login');
		}
		writeTokens(cookies, login);
		flash(cookies, 'Password saved. Welcome to a09f!');
		redirect(303, '/');
	}
};
