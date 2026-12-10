/**
 * Server-side client for the Django auth service (allauth headless, "app"
 * client). Browsers never talk to it directly; the Flutter app will use the
 * very same endpoints later.
 */
import { AUTH_URL, INTERNAL_SECRET } from '$app/env/private';

export type AllauthError = { message: string; code: string; param?: string };

export type AllauthResponse = {
	status: number;
	data?: {
		flows?: { id: string; is_pending?: boolean }[];
		access_token?: string;
		refresh_token?: string;
		user?: { id: number; email: string; has_usable_password?: boolean };
	};
	meta?: {
		is_authenticated?: boolean;
		session_token?: string;
		access_token?: string;
		refresh_token?: string;
	};
	errors?: AllauthError[];
};

export type Tokens = { access: string; refresh: string };

type Options = {
	body?: unknown;
	flowToken?: string;
	accessToken?: string;
	headers?: Record<string, string>;
};

async function call(method: string, path: string, opts: Options = {}): Promise<AllauthResponse> {
	const headers: Record<string, string> = {
		'X-A09f-Internal': INTERNAL_SECRET,
		Accept: 'application/json'
	};
	if (opts.body !== undefined) headers['Content-Type'] = 'application/json';
	if (opts.flowToken) headers['X-Session-Token'] = opts.flowToken;
	if (opts.accessToken) headers['Authorization'] = `Bearer ${opts.accessToken}`;
	Object.assign(headers, opts.headers);

	const res = await fetch(`${AUTH_URL}/_allauth/app/v1${path}`, {
		method,
		headers,
		body: opts.body === undefined ? undefined : JSON.stringify(opts.body)
	});
	try {
		return (await res.json()) as AllauthResponse;
	} catch {
		return { status: res.status, errors: [{ code: 'bad_response', message: 'The sign-in service did not respond correctly.' }] };
	}
}

/**
 * Tokens, once a flow has fully authenticated the member.
 * `currentRefresh`: on /tokens/refresh allauth omits the refresh token when it
 * did not rotate it (rotation is off), so the one we sent stays valid.
 */
export function tokensOf(r: AllauthResponse, currentRefresh?: string): Tokens | null {
	const access = r.meta?.access_token ?? r.data?.access_token;
	const refresh = r.meta?.refresh_token ?? r.data?.refresh_token ?? currentRefresh;
	return r.status === 200 && access && refresh ? { access, refresh } : null;
}

/** A pending step (e.g. "verify_email", "login_by_code") and its flow token. */
export function pendingFlow(r: AllauthResponse): { flow: string; flowToken: string } | null {
	const flow = r.data?.flows?.find((f) => f.is_pending)?.id;
	const flowToken = r.meta?.session_token;
	return r.status === 401 && flow && flowToken ? { flow, flowToken } : null;
}

export function firstError(r: AllauthResponse, fallback = 'Something went wrong. Please try again.'): string {
	return r.errors?.[0]?.message ?? fallback;
}

/** Every message, e.g. all the password rules a new password breaks. */
export function allErrors(r: AllauthResponse, fallback = 'Something went wrong. Please try again.'): string[] {
	const messages = r.errors?.map((e) => e.message).filter(Boolean) ?? [];
	return messages.length ? messages : [fallback];
}

export const allauth = {
	login: (email: string, password: string) =>
		call('POST', '/auth/login', { body: { email, password } }),
	signup: (email: string) => call('POST', '/auth/signup', { body: { email } }),
	verifyEmail: (code: string, flowToken: string) =>
		call('POST', '/auth/email/verify', { body: { key: code }, flowToken }),
	requestLoginCode: (email: string) => call('POST', '/auth/code/request', { body: { email } }),
	confirmLoginCode: (code: string, flowToken: string) =>
		call('POST', '/auth/code/confirm', { body: { code }, flowToken }),
	google: (idToken: string, clientId: string) =>
		call('POST', '/auth/provider/token', {
			body: { provider: 'google', process: 'login', token: { client_id: clientId, id_token: idToken } }
		}),
	refresh: (refreshToken: string) =>
		call('POST', '/tokens/refresh', { body: { refresh_token: refreshToken } }),
	logout: (accessToken: string) => call('DELETE', '/auth/session', { accessToken }),
	session: (accessToken: string) => call('GET', '/auth/session', { accessToken }),
	/**
	 * First password right after signup (no current password needed). Django
	 * cycles the session, so existing tokens die: log in again afterwards.
	 */
	setPassword: (accessToken: string, newPassword: string) =>
		call('POST', '/account/password/change', { body: { new_password: newPassword }, accessToken }),
	requestPasswordReset: (email: string) =>
		call('POST', '/auth/password/request', { body: { email } }),
	confirmPasswordResetCode: (code: string, flowToken: string) =>
		call('GET', '/auth/password/reset', { flowToken, headers: { 'X-Password-Reset-Key': code } }),
	/** Sets the new password and logs the member in (ACCOUNT_LOGIN_ON_PASSWORD_RESET). */
	resetPassword: (code: string, password: string, flowToken: string) =>
		call('POST', '/auth/password/reset', { body: { key: code, password }, flowToken })
};
