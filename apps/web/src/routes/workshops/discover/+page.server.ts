import { api, type Workshop } from '#lib/server/api.js';
import { rememberWorkshopList } from '#lib/server/workshop-back.js';
import type { PageServerLoad } from './$types';

type DiscoverPage = { workshops: Workshop[]; page: number; per_page: number; total: number };

// Open to everyone: signed-out visitors see public workshops only.
export const load: PageServerLoad = async ({ locals, url, cookies }) => {
	rememberWorkshopList(cookies, url);
	const n = Number(url.searchParams.get('page') ?? '1');
	const page = Number.isInteger(n) && n >= 1 && n <= 10000 ? n : 1;
	const q = url.searchParams.get('q')?.trim().slice(0, 200) ?? '';
	const params = new URLSearchParams({ page: String(page) });
	if (q) params.set('q', q);
	const r = await api<DiscoverPage>(locals, `/v1/discover/workshops?${params}`);
	return { ...r, q, signedIn: Boolean(locals.accessToken), pages: Math.max(1, Math.ceil(r.total / r.per_page)) };
};
