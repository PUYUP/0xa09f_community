/**
 * Devices and projects to pick (a part's "Used for", the logbook's "New
 * entry"), as JSON: the workshop's devices and projects matching ?q= (name,
 * brand, model, serial; all when empty), most recently changed first.
 *   GET ?q=grundig&field=electronics -> {devices: [{id, name, kind, vehicle_type?, status}], total}
 */
import { error, json } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type AssetList } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params, url }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	const field = url.searchParams.get('field');
	const list = (kind: string) => {
		const qs = new URLSearchParams({ kind, page: '1' });
		if (q) qs.set('q', q);
		if (field === 'electronics' || field === 'vehicle') qs.set('field', field);
		return tryApi(() => api<AssetList>(locals, `${workshopApi(params.slug)}/assets?${qs}`));
	};
	const [devices, projects] = await Promise.all([list('device'), list('project')]);
	if (!devices.ok) return json({ message: devices.message }, { status: devices.status });
	const found = [...devices.value.assets, ...(projects.ok ? projects.value.assets : [])]
		.sort((x, y) => y.updated_at.localeCompare(x.updated_at))
		.map((a) => ({ id: a.id, name: a.name, kind: a.kind, vehicle_type: a.vehicle_type, status: a.status ?? '' }));
	return json(
		{ devices: found, total: devices.value.total + (projects.ok ? projects.value.total : 0) },
		{ headers: { 'cache-control': 'private, no-store' } }
	);
};
