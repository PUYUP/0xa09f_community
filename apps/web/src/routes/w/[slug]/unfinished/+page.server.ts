import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type AssetList, type Unfinished } from '#lib/server/api.js';
import type { PageServerLoad } from './$types';

// Unfinished logs: the workshop's quick logs (anyone's, to assign) and one's
// own drafts on its items. Its people only. With the bench (repairs and
// projects still going) for choosing where a quick log goes.
export const load: PageServerLoad = async ({ locals, params, depends }) => {
	depends('app:unfinished');
	const r = await tryApi(() => api<Unfinished>(locals, `${workshopApi(params.slug)}/unfinished`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	const benchOf = (k: 'device' | 'project') =>
		r.value.can_write ? api<AssetList>(locals, `${workshopApi(params.slug)}/assets?open=true&kind=${k}`).catch(() => null) : Promise.resolve(null);
	const [repairs, projects] = await Promise.all([benchOf('device'), benchOf('project')]);
	return { unfinished: r.value, bench: { repairs: repairs?.assets ?? [], projects: projects?.assets ?? [] } };
};
