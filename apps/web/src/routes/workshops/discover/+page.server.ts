import { api, type Workshop } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

type DiscoverPage = { workshops: Workshop[]; page: number; per_page: number; total: number };

// Open to everyone: signed-out visitors see public workshops only.
export const load: PageServerLoad = async ({ locals, url }) => {
	const n = Number(url.searchParams.get('page') ?? '1');
	const page = Number.isInteger(n) && n >= 1 && n <= 10000 ? n : 1;
	const r = await api<DiscoverPage>(locals, `/v1/discover/workshops?page=${page}`);
	return { ...r, signedIn: Boolean(locals.accessToken), pages: Math.max(1, Math.ceil(r.total / r.per_page)) };
};
