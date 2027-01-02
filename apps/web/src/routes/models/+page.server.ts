import { api, rethrowAsPageError, type BrandList } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// The brands and the models repaired most (what the reader may see).
export const load: PageServerLoad = async ({ locals }) => {
	try {
		return { list: await api<BrandList>(locals, '/v1/models') };
	} catch (err) {
		rethrowAsPageError(err);
	}
};
