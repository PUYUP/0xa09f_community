/**
 * One page of a workshop's items for its three lists: Repairs (devices),
 * Projects, and the Inventory (tools and parts, ?kind= one of them), with
 * search words (?q=), a status (?status=, repairs and projects) or tools
 * needing attention (?attention=1), and ?page=.
 */
import { api, rethrowAsPageError, workshopApi, type AssetList } from '#lib/server/api.js';
import type { Section } from '#lib/assets.js';

const STATUSES: Record<string, Set<string>> = {
	device: new Set(['received', 'diagnosing', 'in_repair', 'testing', 'done']),
	project: new Set(['idea', 'waiting_parts', 'breadboard', 'building', 'testing', 'working'])
};

export async function loadItemList(locals: App.Locals, slug: string, url: URL, section: Section) {
	const k = url.searchParams.get('kind') ?? '';
	const kind = section === 'repairs' ? 'device' : section === 'projects' ? 'project' : k === 'tool' || k === 'part' ? k : '';
	const n = Number(url.searchParams.get('page') ?? '1');
	const page = Number.isInteger(n) && n >= 1 && n <= 10000 ? n : 1;
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	const statusParam = url.searchParams.get('status') ?? '';
	const status = STATUSES[kind]?.has(statusParam) ? statusParam : '';
	const attention = kind === 'tool' && url.searchParams.get('attention') === '1';
	const qs = new URLSearchParams({ page: String(page) });
	if (kind) qs.set('kind', kind);
	if (section === 'inventory') qs.set('scope', 'inventory');
	if (q) qs.set('q', q);
	if (status) qs.set('status', status);
	if (attention) qs.set('attention', 'true');
	try {
		const list = await api<AssetList>(locals, `${workshopApi(slug)}/assets?${qs}`);
		return { list, section, kind, q, status, attention, pages: Math.max(1, Math.ceil(list.total / list.per_page)) };
	} catch (err) {
		rethrowAsPageError(err);
	}
}
