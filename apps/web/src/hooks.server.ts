import type { Handle } from '@sveltejs/kit/hooks';
import { INTERNAL_SECRET } from '$app/env/private';
import { allauth, tokensOf } from '#lib/server/allauth.js';
import { readField } from '#lib/server/field.js';
import { clearTokens, readTokens, secondsLeft, writeTokens } from '#lib/server/session.js';
import { readTheme } from '#lib/server/theme.js';

// The development value is public (.env.example); a production server using
// it would let anyone call the auth service as if they were this server.
if (!import.meta.env.DEV && (INTERNAL_SECRET === 'dev-internal-secret' || INTERNAL_SECRET.length < 32)) {
	throw new Error('INTERNAL_SECRET is the development value or too short; set a strong secret (32+ characters).');
}

const LOCAL_HOSTS = new Set(['localhost', '127.0.0.1', '[::1]', '::1']);

/** Refresh a little early so the token does not expire mid-request. */
const REFRESH_MARGIN_SECONDS = 30;

export const handle: Handle = async ({ event, resolve }) => {
	// A NUL character is never valid in an address (and the database cannot
	// store it): answer 400 straight away instead of failing further down.
	if (/%00|\u0000/i.test(event.url.pathname + event.url.search)) {
		return withSecurityHeaders(
			new Response('Bad request: the address contains characters that are not allowed.', {
				status: 400,
				headers: { 'Content-Type': 'text/plain; charset=utf-8' }
			}),
			event.url
		);
	}
	// One address per page for search engines: plain HTTP moves to HTTPS (not
	// on local development, which has no certificate).
	if (event.url.protocol === 'http:' && !LOCAL_HOSTS.has(event.url.hostname)) {
		const to = new URL(event.url);
		to.protocol = 'https:';
		return new Response(null, { status: 301, headers: { Location: to.href } });
	}
	event.locals.theme = readTheme(event.cookies);
	event.locals.field = readField(event.cookies);
	const { access, refresh } = readTokens(event.cookies);

	if (access && secondsLeft(access) > REFRESH_MARGIN_SECONDS) {
		event.locals.accessToken = access;
	} else if (refresh) {
		const tokens = tokensOf(await allauth.refresh(refresh), refresh);
		if (tokens) {
			writeTokens(event.cookies, tokens);
			event.locals.accessToken = tokens.access;
		} else {
			// Logged out elsewhere, session revoked, or refresh token expired.
			clearTokens(event.cookies);
		}
	}

	// <html class="light | dark | system">, see layout.css.
	const response = await resolve(event, {
		transformPageChunk: ({ html }) => html.replace('%a09f.theme%', event.locals.theme)
	});
	// A signed-in person's pages are theirs and change as they act: never
	// kept by the browser or anything between, so Back shows them as they are
	// now (a notification just opened is read; no spinner left from a form).
	if (event.locals.accessToken && response.headers.get('content-type')?.startsWith('text/html') && !response.headers.has('cache-control')) {
		try {
			response.headers.set('cache-control', 'private, no-store');
		} catch {
			// immutable headers (a fetched response passed through): leave them
		}
	}
	// Data for the pages' scripts (JSON) is never a search result: a crawler
	// that follows a link to it should not list it.
	if (!response.headers.get('content-type')?.startsWith('text/html') && response.headers.get('content-type')?.includes('json')) {
		try {
			response.headers.set('X-Robots-Tag', 'noindex');
		} catch {
			// immutable headers: leave them
		}
	}
	return withSecurityHeaders(response, event.url);
};

/**
 * Headers every response gets (the Content-Security-Policy itself comes from
 * the `csp` option in vite.config.ts, with per-request nonces).
 */
const SECURITY_HEADERS: Record<string, string> = {
	// No other site may frame our pages (clickjacking); CSP frame-ancestors says the same.
	'X-Frame-Options': 'DENY',
	'X-Content-Type-Options': 'nosniff',
	'Referrer-Policy': 'strict-origin-when-cross-origin',
	'Permissions-Policy': 'camera=(), microphone=(), geolocation=(), payment=(), usb=(), interest-cohort=()',
	// Google Sign-In opens a popup that must be able to message back.
	'Cross-Origin-Opener-Policy': 'same-origin-allow-popups'
};

function withSecurityHeaders(response: Response, url: URL): Response {
	try {
		for (const [name, value] of Object.entries(SECURITY_HEADERS)) {
			if (!response.headers.has(name)) response.headers.set(name, value);
		}
		// HTTPS only from now on, for a year. Not on plain-HTTP local development.
		if (url.protocol === 'https:') response.headers.set('Strict-Transport-Security', 'max-age=31536000');
		return response;
	} catch {
		// Some responses (e.g. fetched ones) have immutable headers: copy them.
		const copy = new Response(response.body, response);
		for (const [name, value] of Object.entries(SECURITY_HEADERS)) copy.headers.set(name, value);
		return copy;
	}
}
