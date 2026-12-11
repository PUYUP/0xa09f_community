import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset, type AssetList, type WorkshopLogbookEntry } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { logEntryBody } from '#lib/server/log-form.js';
import type { Actions, PageServerLoad } from './$types';

type LogbookPage = { entries: WorkshopLogbookEntry[]; has_more: boolean; total: number; can_write: boolean };

const idParam = (url: URL, k: string) => {
	const v = url.searchParams.get(k) ?? '';
	return /^\d{1,18}$/.test(v) ? v : '';
};

// The workshop's logbook: every entry of its devices and tools, newest first
// (?open=1 devices not done, ?photos=1 entries with photos, ?before= older),
// the devices on the bench, and with ?for=<id> the form to write an entry
// for that item (those who may write).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const open = url.searchParams.get('open') === '1';
	const photos = url.searchParams.get('photos') === '1';
	const before = idParam(url, 'before');
	const qs = new URLSearchParams();
	if (open) qs.set('open', '1');
	if (photos) qs.set('photos', '1');
	if (before) qs.set('before', before);
	const [log, bench] = await Promise.all([
		api<LogbookPage>(locals, `${workshopApi(params.slug)}/logbook?${qs}`),
		api<AssetList>(locals, `${workshopApi(params.slug)}/assets?kind=device&open=true`)
	]);
	let target: Asset | null = null;
	const forId = idParam(url, 'for');
	if (forId && log.can_write) {
		const r = await tryApi(() => api<Asset>(locals, `/v1/assets/${forId}`));
		if (r.ok && r.value.workshop?.slug === params.slug && r.value.can_edit && (r.value.kind === 'device' || r.value.kind === 'tool')) target = r.value;
	}
	return { log, bench: bench.assets, benchTotal: bench.total, target, open, photos, before };
};

export const actions: Actions = {
	// A new entry for the item named by asset_id; back to the logbook (the form closes).
	addLog: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = String(data.get('asset_id') ?? '');
		if (!/^\d{1,18}$/.test(id)) return fail(400, { logError: 'Choose what the entry is about.', logId: 0 });
		const r = await tryApi(() => api(locals, `/v1/assets/${id}/log`, { method: 'POST', body: logEntryBody(data) }));
		if (!r.ok) return fail(r.status, { logError: r.message, logId: 0 });
		flash(cookies, 'Added to the logbook.');
		redirect(303, `/workshops/${params.slug}/logbook`);
	}
};
