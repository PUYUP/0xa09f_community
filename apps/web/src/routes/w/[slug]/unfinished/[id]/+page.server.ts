import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type AssetList, type QuickLog } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// One quick log: its author writes and adds photos here; anyone in the
// workshop who may write can assign it to a repair, project or tool.
export const load: PageServerLoad = async ({ locals, params }) => {
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Not found');
	const r = await tryApi(() => api<{ quick_log: QuickLog; workshop: { slug: string; name: string } }>(locals, `/v1/drafts/${params.id}`));
	if (!r.ok || r.value.workshop.slug !== params.slug) error(r.ok || r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	const q = r.value.quick_log;
	const benchOf = (k: 'device' | 'project') =>
		q.can_assign ? api<AssetList>(locals, `${workshopApi(params.slug)}/assets?open=true&kind=${k}`).catch(() => null) : Promise.resolve(null);
	const [repairs, projects] = await Promise.all([benchOf('device'), benchOf('project')]);
	return { quickLog: q, bench: { repairs: repairs?.assets ?? [], projects: projects?.assets ?? [] } };
};
