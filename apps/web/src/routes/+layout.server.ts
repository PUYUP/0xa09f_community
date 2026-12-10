import { api, ApiError, type Me } from '#lib/server/api.js';
import { takeFlash } from '#lib/server/flash.js';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals, cookies }) => {
	// Re-runs after every form action (invalidateAll / redirect), which is
	// exactly when a flash message is waiting.
	const flash = takeFlash(cookies);
	if (!locals.accessToken) return { me: null, flash };
	try {
		return { me: await api<Me>(locals, '/v1/me'), flash };
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) return { me: null, flash };
		throw err;
	}
};
