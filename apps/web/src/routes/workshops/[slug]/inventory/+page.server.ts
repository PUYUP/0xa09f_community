import { api, rethrowAsPageError, workshopApi, type AssetList } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

const KINDS = new Set(['device', 'tool', 'part']);

// Readable by anyone who can see the workshop; parts only for members.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const kindParam = url.searchParams.get('kind') ?? '';
	const kind = KINDS.has(kindParam) ? kindParam : '';
	const n = Number(url.searchParams.get('page') ?? '1');
	const page = Number.isInteger(n) && n >= 1 && n <= 10000 ? n : 1;
	const qs = new URLSearchParams({ page: String(page) });
	if (kind) qs.set('kind', kind);
	try {
		const list = await api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`);
		return { list, kind, pages: Math.max(1, Math.ceil(list.total / list.per_page)) };
	} catch (err) {
		rethrowAsPageError(err);
	}
};
