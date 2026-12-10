import { api, ApiError, type Me } from '#lib/server/api.js';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals }) => {
	if (!locals.accessToken) return { me: null };
	try {
		return { me: await api<Me>(locals, '/v1/me') };
	} catch (err) {
		if (err instanceof ApiError && err.status === 401) return { me: null };
		throw err;
	}
};
