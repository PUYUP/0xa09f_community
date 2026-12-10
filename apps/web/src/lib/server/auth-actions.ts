/**
 * Shared form actions for /login (login by code) and /signup (signup + email
 * verification code). Both are the same two steps: email -> code.
 */
import { fail, redirect, type Action } from '@sveltejs/kit';
import { GOOGLE_CLIENT_ID } from '$app/env/public';
import { allauth, firstError, pendingFlow, tokensOf, type AllauthResponse } from './allauth.js';
import { flow, writeTokens } from './session.js';

export type Mode = 'login' | 'signup';

export type AuthFormState = {
	step: 'email' | 'code';
	email?: string;
	error?: string;
};

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function text(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

function done(cookies: Parameters<Action>[0]['cookies'], r: AllauthResponse): boolean {
	const tokens = tokensOf(r);
	if (!tokens) return false;
	writeTokens(cookies, tokens);
	return true;
}

export function authActions(mode: Mode) {
	const send: Action = async ({ request, cookies }) => {
		const email = text(await request.formData(), 'email').toLowerCase();
		if (!EMAIL_RE.test(email)) {
			return fail(400, { step: 'email', email, error: 'Please enter a valid email address.' } satisfies AuthFormState);
		}
		const r = mode === 'signup' ? await allauth.signup(email) : await allauth.requestLoginCode(email);
		if (done(cookies, r)) redirect(303, '/');

		const pending = pendingFlow(r);
		if (!pending) {
			return fail(r.status === 429 ? 429 : 400, {
				step: 'email',
				email,
				error: r.status === 429 ? 'Too many attempts. Please wait a few minutes.' : firstError(r)
			} satisfies AuthFormState);
		}
		flow.set(cookies, pending.flowToken);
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
		if (done(cookies, r)) redirect(303, '/');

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

	const google: Action = async ({ request, cookies }) => {
		const credential = text(await request.formData(), 'credential');
		if (!credential || !GOOGLE_CLIENT_ID) {
			return fail(400, { step: 'email', error: 'Google sign-in is not available.' } satisfies AuthFormState);
		}
		const r = await allauth.google(credential, GOOGLE_CLIENT_ID);
		if (done(cookies, r)) redirect(303, '/');
		return fail(400, { step: 'email', error: firstError(r, 'Google sign-in failed.') } satisfies AuthFormState);
	};

	const restart: Action = async ({ cookies }) => {
		flow.clear(cookies);
		return { step: 'email' } satisfies AuthFormState;
	};

	return { send, verify, google, restart };
}
