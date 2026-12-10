import type { Handle } from '@sveltejs/kit/hooks';
import { allauth, tokensOf } from '#lib/server/allauth.js';
import { clearTokens, readTokens, secondsLeft, writeTokens } from '#lib/server/session.js';

/** Refresh a little early so the token does not expire mid-request. */
const REFRESH_MARGIN_SECONDS = 30;

export const handle: Handle = async ({ event, resolve }) => {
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

	return resolve(event);
};
