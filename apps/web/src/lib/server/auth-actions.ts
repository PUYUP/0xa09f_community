/**
 * Form actions for every way in:
 *   /login            email + password                 -> passwordLogin
 *   /login/code       email -> code                    -> codeFlow('code-login')
 *   /signup           email -> code -> /signup/password -> codeFlow('signup')
 *   /reset-password   email -> code -> new password    -> passwordReset
 *   Google (login + signup pages)                      -> google
 */
import { fail, redirect, type Action, type Cookies } from '@sveltejs/kit';
import { GOOGLE_CLIENT_ID } from '$app/env/public';
import { GOOGLE_CLIENT_SECRET } from '$app/env/private';
import { takeNext } from '#lib/server/next.js';
import {
	allauth,
	allErrors,
	firstError,
	pendingFlow,
	tokensOf,
	type AllauthResponse
} from './allauth.js';
import { flash } from './flash.js';
import { flow, writeTokens } from './session.js';

export type CodeFlowMode = 'code-login' | 'signup';

export type AuthFormState = {
	step: 'email' | 'code' | 'password';
	email?: string;
	/** Carried to the last reset step; only the member who received it has it. */
	code?: string;
	error?: string;
	/** Several messages at once, e.g. every password rule that is not met. */
	errors?: string[];
};

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const TOO_MANY = 'Too many attempts. Please wait a few minutes and try again.';

function text(data: FormData, key: string, { trim = true } = {}) {
	const v = data.get(key);
	if (typeof v !== 'string') return '';
	return trim ? v.trim() : v;
}

/** Store tokens if the response finished authentication. */
function done(cookies: Cookies, r: AllauthResponse): boolean {
	const tokens = tokensOf(r);
	if (!tokens) return false;
	writeTokens(cookies, tokens);
	return true;
}

function badEmail(email: string) {
	return fail(400, { step: 'email', email, error: 'Please enter a valid email address.' } satisfies AuthFormState);
}

// --- email + password ---------------------------------------------------------

export const passwordLogin: Action = async ({ request, cookies }) => {
	const data = await request.formData();
	const email = text(data, 'email').toLowerCase();
	const password = text(data, 'password', { trim: false });
	if (!EMAIL_RE.test(email)) return badEmail(email);
	if (!password) {
		return fail(400, { step: 'email', email, error: 'Please enter your password.' } satisfies AuthFormState);
	}

	const r = await allauth.login(email, password);
	if (done(cookies, r)) {
		flash(cookies, 'Welcome back! You are logged in.');
		redirect(303, takeNext(cookies));
	}
	if (r.status === 429) return fail(429, { step: 'email', email, error: TOO_MANY } satisfies AuthFormState);
	if (r.status === 401) {
		// Authenticated but something is pending (e.g. an unverified email).
		return fail(400, {
			step: 'email',
			email,
			error: 'Your account is not ready yet. Log in with an email code to finish setting it up.'
		} satisfies AuthFormState);
	}
	return fail(400, {
		step: 'email',
		email,
		error: 'That email and password do not match. Check both, or use "Forgot password?".'
	} satisfies AuthFormState);
};

// --- email -> code (code login and signup) ------------------------------------

export function codeFlow(mode: CodeFlowMode) {
	const send: Action = async ({ request, cookies }) => {
		const email = text(await request.formData(), 'email').toLowerCase();
		if (!EMAIL_RE.test(email)) return badEmail(email);

		const r = mode === 'signup' ? await allauth.signup(email) : await allauth.requestLoginCode(email);
		if (done(cookies, r)) {
			flash(cookies, 'Welcome back! You are logged in.');
			redirect(303, takeNext(cookies));
		}

		const pending = pendingFlow(r);
		if (!pending) {
			return fail(r.status === 429 ? 429 : 400, {
				step: 'email',
				email,
				error: r.status === 429 ? TOO_MANY : firstError(r)
			} satisfies AuthFormState);
		}
		flow.set(cookies, pending.flowToken);
		flash(
			cookies,
			mode === 'signup'
				? `We sent a verification code to ${email}.`
				: `If an account exists, we sent a login code to ${email}.`,
			'info'
		);
		return { step: 'code', email } satisfies AuthFormState;
	};

	const verify: Action = async ({ request, cookies }) => {
		const data = await request.formData();
		const email = text(data, 'email');
		const code = text(data, 'code').toUpperCase();
		const flowToken = flow.get(cookies);
		if (!flowToken) {
			return fail(400, {
				step: 'email',
				email,
				error: 'This code has expired. Please request a new one.'
			} satisfies AuthFormState);
		}
		if (!code) {
			return fail(400, { step: 'code', email, error: 'Enter the code from your email.' } satisfies AuthFormState);
		}

		const r =
			mode === 'signup'
				? await allauth.verifyEmail(code, flowToken)
				: await allauth.confirmLoginCode(code, flowToken);
		// New members choose a password next; returning members go home.
		if (done(cookies, r)) {
			if (mode === 'signup') {
				flash(cookies, 'Email confirmed. Now choose your password.');
				redirect(303, '/signup/password');
			}
			flash(cookies, 'Welcome back! You are logged in.');
			redirect(303, takeNext(cookies));
		}

		if (r.status === 409 || r.status === 410) {
			// Too many wrong codes or the flow expired: allauth discarded it.
			flow.clear(cookies);
			return fail(400, {
				step: 'email',
				email,
				error: 'This code can no longer be used. Please request a new one.'
			} satisfies AuthFormState);
		}
		return fail(400, { step: 'code', email, error: firstError(r, 'That code is not correct.') } satisfies AuthFormState);
	};

	return { send, verify, restart };
}

const restart: Action = async ({ cookies }) => {
	flow.clear(cookies);
	return { step: 'email' } satisfies AuthFormState;
};

// --- forgot password: email -> code -> new password ---------------------------

export const passwordReset = {
	send: (async ({ request, cookies }) => {
		const email = text(await request.formData(), 'email').toLowerCase();
		if (!EMAIL_RE.test(email)) return badEmail(email);

		const r = await allauth.requestPasswordReset(email);
		const pending = pendingFlow(r);
		if (!pending) {
			return fail(r.status === 429 ? 429 : 400, {
				step: 'email',
				email,
				error: r.status === 429 ? TOO_MANY : firstError(r)
			} satisfies AuthFormState);
		}
		flow.set(cookies, pending.flowToken);
		flash(cookies, `If an account exists, we sent a code to ${email}.`, 'info');
		return { step: 'code', email } satisfies AuthFormState;
	}) satisfies Action,

	verify: (async ({ request, cookies }) => {
		const data = await request.formData();
		const email = text(data, 'email');
		const code = text(data, 'code').toUpperCase();
		const flowToken = flow.get(cookies);
		if (!flowToken) {
			return fail(400, {
				step: 'email',
				email,
				error: 'This code has expired. Please request a new one.'
			} satisfies AuthFormState);
		}
		if (!code) {
			return fail(400, { step: 'code', email, error: 'Enter the code from your email.' } satisfies AuthFormState);
		}

		const r = await allauth.confirmPasswordResetCode(code, flowToken);
		if (r.status === 200) {
			flash(cookies, 'Code accepted. Choose your new password.');
			return { step: 'password', email, code } satisfies AuthFormState;
		}
		if (r.status === 409 || r.status === 410) {
			flow.clear(cookies);
			return fail(400, {
				step: 'email',
				email,
				error: 'This code can no longer be used. Please request a new one.'
			} satisfies AuthFormState);
		}
		return fail(400, { step: 'code', email, error: firstError(r, 'That code is not correct.') } satisfies AuthFormState);
	}) satisfies Action,

	reset: (async ({ request, cookies }) => {
		const data = await request.formData();
		const email = text(data, 'email');
		const code = text(data, 'code').toUpperCase();
		const password = text(data, 'password', { trim: false });
		const flowToken = flow.get(cookies);
		if (!flowToken || !code) {
			return fail(400, {
				step: 'email',
				email,
				error: 'This code has expired. Please request a new one.'
			} satisfies AuthFormState);
		}

		const r = await allauth.resetPassword(code, password, flowToken);
		if (done(cookies, r)) {
			flash(cookies, 'Your new password is saved. You are logged in.');
			redirect(303, takeNext(cookies));
		}
		if (r.status === 409 || r.status === 410) {
			flow.clear(cookies);
			return fail(400, {
				step: 'email',
				email,
				error: 'This code can no longer be used. Please request a new one.'
			} satisfies AuthFormState);
		}
		return fail(400, { step: 'password', email, code, errors: allErrors(r) } satisfies AuthFormState);
	}) satisfies Action,

	restart
};

// --- Google --------------------------------------------------------------------

// Our own Google button: the popup gives an authorization code (code flow,
// redirect_uri "postmessage"); trade it for the ID token the auth service checks.
async function idTokenFromCode(code: string): Promise<string> {
	const res = await fetch('https://oauth2.googleapis.com/token', {
		method: 'POST',
		headers: { 'content-type': 'application/x-www-form-urlencoded' },
		body: new URLSearchParams({ code, client_id: GOOGLE_CLIENT_ID, client_secret: GOOGLE_CLIENT_SECRET, redirect_uri: 'postmessage', grant_type: 'authorization_code' })
	}).catch(() => null);
	if (!res?.ok) return '';
	const data = (await res.json().catch(() => ({}))) as { id_token?: string };
	return data.id_token ?? '';
}

export const google: Action = async ({ request, cookies }) => {
	const data = await request.formData();
	// Google's own button posts the ID token (credential); ours, the code.
	let credential = text(data, 'credential');
	const code = text(data, 'code');
	if (!credential && code && GOOGLE_CLIENT_SECRET) credential = await idTokenFromCode(code);
	if (!credential || !GOOGLE_CLIENT_ID) {
		return fail(400, { step: 'email', error: 'Google sign-in is not available.' } satisfies AuthFormState);
	}
	const r = await allauth.google(credential, GOOGLE_CLIENT_ID);
	if (done(cookies, r)) {
		flash(cookies, 'You are logged in with Google.');
		redirect(303, takeNext(cookies));
	}
	// allauth answers a bad or mismatched id_token with a bare "Invalid token.";
	// say something a member can act on instead.
	return fail(400, {
		step: 'email',
		error: 'Signing in with Google did not work. Please try again, or log in with your email instead.'
	} satisfies AuthFormState);
};
