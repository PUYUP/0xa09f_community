import { api, rethrowAsPageError, type TagUse } from '#lib/server/api.js';
import { withField } from '#lib/server/field.js';
import type { PageServerLoad } from './$types';

// The tags used most in the last 30 days (where the reader may look).
export const load: PageServerLoad = async ({ locals }) => {
	try {
		const { tags } = await api<{ tags: TagUse[] }>(locals, `/v1/tags?${withField(locals, new URLSearchParams())}`);
		return { tags };
	} catch (err) {
		rethrowAsPageError(err);
	}
};
