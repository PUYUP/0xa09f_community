import { api, type SearchResults, type SearchType } from '#lib/server/api.js';
import { withField } from '#lib/server/field.js';
import type { PageServerLoad } from './$types';

const TYPES: SearchType[] = ['all', 'models', 'items', 'entries', 'comments', 'posts', 'workshops', 'people'];

// Open to everyone: signed-out visitors find public content only.
export const load: PageServerLoad = async ({ locals, url }) => {
	const q = url.searchParams.get('q')?.trim().slice(0, 200) ?? '';
	const picked = url.searchParams.get('type') as SearchType | null;
	const type = picked && TYPES.includes(picked) ? picked : 'all';
	const n = Number(url.searchParams.get('page') ?? '1');
	const page = Number.isInteger(n) && n >= 1 && n <= 50 ? n : 1;
	if (!q) return { q, type, page, results: null };
	const params = withField(locals, new URLSearchParams({ q, type, page: String(page) }));
	const results = await api<SearchResults>(locals, `/v1/search?${params}`);
	return { q, type, page, results };
};
