import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type AssetList, type WorkshopLogbookEntry } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { logEntryBody } from '#lib/server/log-form.js';
import { LOG_KINDS, type LogKind } from '#lib/assets.js';
import { commentActions } from '#lib/server/comment-actions.js';
import type { Actions, PageServerLoad } from './$types';

type LogbookPage = { entries: WorkshopLogbookEntry[]; has_more: boolean; total: number; can_write: boolean };

const idParam = (url: URL, k: string) => {
	const v = url.searchParams.get(k) ?? '';
	return /^\d{1,18}$/.test(v) ? v : '';
};

const logKind = (url: URL): LogKind | '' => {
	const k = url.searchParams.get('kind') ?? '';
	return k in LOG_KINDS ? (k as LogKind) : '';
};

// The workshop's logbook: every entry of its devices, projects and tools,
// newest first (?kind=repairs|projects|tools one kind, ?open=1 only what is
// not done or working yet, ?photos=1 entries with photos, ?before= older), the
// repairs and projects on the bench, and with ?for=<id> the form to write an
// entry for that item (those who may write).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const kind = logKind(url);
	const open = url.searchParams.get('open') === '1' && kind !== 'tools'; // tools have no status
	const photos = url.searchParams.get('photos') === '1';
	const before = idParam(url, 'before');
	const qs = new URLSearchParams();
	if (kind) qs.set('kind', LOG_KINDS[kind]);
	if (open) qs.set('open', '1');
	if (photos) qs.set('photos', '1');
	if (before) qs.set('before', before);
	const benchOf = (k: 'device' | 'project') => api<AssetList>(locals, `${workshopApi(params.slug)}/assets?open=true&kind=${k}`);
	const [log, repairs, projects] = await Promise.all([
		api<LogbookPage>(locals, `${workshopApi(params.slug)}/logbook?${qs}`),
		benchOf('device'), // devices not done
		benchOf('project') // projects not working yet
	]);
	let target: Asset | null = null;
	const forId = idParam(url, 'for');
	if (forId && log.can_write) {
		const r = await tryApi(() => api<Asset>(locals, `/v1/assets/${forId}`));
		if (r.ok && r.value.workshop?.slug === params.slug && r.value.can_edit && r.value.kind !== 'part') target = r.value;
	}
	return {
		log,
		bench: { repairs: repairs.assets, repairsTotal: repairs.total, projects: projects.assets, projectsTotal: projects.total },
		target,
		kind,
		open,
		photos,
		before
	};
};

export const actions: Actions = {
	// ❤ and comments right on the entries of this list (the page stays).
	...commentActions,
	// A new entry for the item named by asset_id; back to the logbook (the form closes).
	addLog: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = String(data.get('asset_id') ?? '');
		if (!/^\d{1,18}$/.test(id)) return fail(400, { logError: 'Choose what the entry is about.', logId: 0 });
		const r = await tryApi(() => api(locals, `/v1/assets/${id}/log`, { method: 'POST', body: logEntryBody(data) }));
		if (!r.ok) return fail(r.status, { logError: r.message, logId: 0 });
		flash(cookies, 'Added to the logbook.');
		redirect(303, `/w/${params.slug}/logbook`);
	}
};
