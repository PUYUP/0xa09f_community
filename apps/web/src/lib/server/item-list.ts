/**
 * One page of a workshop's items for its four lists: Repairs (devices),
 * Projects, Tools and Parts (members only; the API says so), with search words (?q=), a status (?status=, repairs and projects) or tools
 * needing attention (?attention=1) or due for calibration (?due=1), parts running low (?low=1), vehicles with parts at a specialist (?sent=1), how repairs ended (?outcome=, or
 * unrecorded: done and nobody said how), and ?page=.
 */
import { api, rethrowAsPageError, workshopApi, type AssetList, type WorkshopService } from '#lib/server/api.js';
import { SECTION_KIND, type Section } from '#lib/assets.js';
import { outcomeOf } from '#lib/outcomes.js';

const STATUSES: Record<string, Set<string>> = {
	device: new Set(['received', 'diagnosing', 'waiting_parts', 'in_repair', 'testing', 'done']),
	project: new Set(['idea', 'waiting_parts', 'breadboard', 'building', 'testing', 'working'])
};

export async function loadItemList(locals: App.Locals, slug: string, url: URL, section: Section) {
	const kind = SECTION_KIND[section];
	const n = Number(url.searchParams.get('page') ?? '1');
	const page = Number.isInteger(n) && n >= 1 && n <= 10000 ? n : 1;
	const q = (url.searchParams.get('q') ?? '').trim().slice(0, 200);
	const statusParam = url.searchParams.get('status') ?? '';
	const status = STATUSES[kind]?.has(statusParam) ? statusParam : '';
	const attention = kind === 'tool' && url.searchParams.get('attention') === '1';
	const due = kind === 'tool' && url.searchParams.get('due') === '1';
	const low = kind === 'part' && url.searchParams.get('low') === '1';
	const sent = (kind === 'device' || kind === 'project') && url.searchParams.get('sent') === '1';
	const outcomeParam = url.searchParams.get('outcome') ?? '';
	const outcome = kind === 'device' && (outcomeParam === 'unrecorded' || outcomeOf(outcomeParam)) ? outcomeParam : '';
	// Repairs: those done under one of the workshop's services (?service=<id>).
	const serviceId = kind === 'device' ? Number(url.searchParams.get('service')) || 0 : 0;
	// A workshop that does both: electronics or vehicles only (?field=).
	const fieldParam = url.searchParams.get('field');
	const field = fieldParam === 'electronics' || fieldParam === 'vehicle' ? fieldParam : '';
	const qs = new URLSearchParams({ page: String(page), kind });
	if (field) qs.set('field', field);
	if (q) qs.set('q', q);
	if (status) qs.set('status', status);
	if (outcome) qs.set('outcome', outcome);
	if (attention) qs.set('attention', 'true');
	if (due) qs.set('due', 'true');
	if (low) qs.set('low', 'true');
	if (sent) qs.set('sent_out', 'true');
	if (serviceId) qs.set('service', String(serviceId));
	try {
		const [list, services] = await Promise.all([
			api<AssetList>(locals, `${workshopApi(slug)}/assets?${qs}`),
			serviceId ? api<{ services: WorkshopService[] }>(locals, `${workshopApi(slug)}/services`) : null
		]);
		const found = services?.services.find((s) => s.id === serviceId);
		const service = found ? { id: found.id, name: found.name } : null;
		return { list, section, kind, q, field, status, outcome, attention, due, low, sent, service, pages: Math.max(1, Math.ceil(list.total / list.per_page)) };
	} catch (err) {
		rethrowAsPageError(err);
	}
}
