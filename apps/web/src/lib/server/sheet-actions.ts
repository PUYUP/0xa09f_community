/**
 * Form actions for readings (asset-readings.svelte) and checklists
 * (asset-checklists.svelte). A refusal comes back as sheetError + sheetFor or
 * checkError + checkFor: 'add', or the id of the sheet or list (0: above all).
 * A sheet's values are saved as they are typed: readings/[sheet]/+server.ts.
 */
import { fail, type Cookies } from '@sveltejs/kit';
import { api, tryApi, type Checklist } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { minutesOf } from '#lib/jobs.js';
import { itemsOf, lineOf } from '#lib/readings.js';

type Event = { request: Request; locals: App.Locals; params: { id?: string }; cookies: Cookies };
const text = (data: FormData, k: string) => String(data.get(k) ?? '').trim();
const idOf = (data: FormData, k: string) => (/^\d{1,18}$/.test(text(data, k)) ? Number(text(data, k)) : 0);

const send = <T = unknown>(e: Event, path: string, method: 'POST' | 'PUT' | 'PATCH' | 'DELETE', body?: unknown) =>
	tryApi(() => api<T>(e.locals, `/v1/assets/${e.params.id}/${path}`, { method, body }));

/** What a new one starts from: "ready:<id>", "own:<id>", or nothing. */
function startOf(data: FormData): { template?: string; copy_id?: number } {
	const [from, id] = text(data, 'start').split(':', 2);
	return from === 'ready' ? { template: id } : from === 'own' ? { copy_id: Number(id) || 0 } : {};
}

export const sheetActions = {
	addSheet: async (e: Event) => {
		const data = await e.request.formData();
		const start = startOf(data);
		const own = !start.template && !start.copy_id;
		const r = await send<{ id: number }>(e, 'readings', 'POST', {
			...start,
			name: text(data, 'name'),
			places: text(data, 'places').split(/[,;\n]/).map((p) => p.trim()).filter(Boolean),
			...(own ? { rows: text(data, 'lines').split('\n').filter((l) => l.trim()).map(lineOf) } : {}),
			job_id: idOf(data, 'job_id'),
			tool_id: idOf(data, 'tool_id')
		});
		if (!r.ok) return fail(r.status, { sheetError: r.message, sheetFor: 'add' });
		flash(e.cookies, 'Sheet added. Fill in what you measure.');
		return { sheetAdded: r.value.id };
	},
	deleteSheet: async (e: Event) => {
		const r = await send(e, `readings/${idOf(await e.request.formData(), 'sheet_id')}`, 'DELETE');
		if (!r.ok) return fail(r.status, { sheetError: r.message, sheetFor: 0 });
		flash(e.cookies, 'Readings removed.');
	},

	addChecklist: async (e: Event) => {
		const data = await e.request.formData();
		const start = startOf(data);
		const own = !start.template && !start.copy_id;
		const r = await send<{ id: number }>(e, 'checklists', 'POST', {
			...start,
			name: text(data, 'name'),
			job_id: idOf(data, 'job_id'),
			...(own ? { items: itemsOf(text(data, 'items')) } : {})
		});
		if (!r.ok) return fail(r.status, { checkError: r.message, checkFor: 'add' });
		flash(e.cookies, 'Checklist added.');
	},
	setChecklist: async (e: Event) => {
		const data = await e.request.formData();
		const id = idOf(data, 'list_id');
		const no = (status: number, checkError: string) => fail(status, { checkError, checkFor: id });
		// What is there now, so that what stays keeps its result.
		const now = await tryApi(() => api<{ checklists: Checklist[] }>(e.locals, `/v1/assets/${e.params.id}/checklists`));
		if (!now.ok) return no(now.status, now.message);
		const list = now.value.checklists.find((k) => k.id === id);
		if (!list) return no(404, 'That checklist is no longer on this item.');
		const r = await send(e, `checklists/${id}`, 'PUT', {
			name: text(data, 'name'), note: text(data, 'note'), job_id: idOf(data, 'job_id'), items: itemsOf(text(data, 'items'), list.items), version: idOf(data, 'version')
		});
		if (!r.ok) return no(r.status, r.message);
		flash(e.cookies, 'Checklist saved.');
	},
	// A result says enough by itself: no toast for every one.
	checkItem: async (e: Event) => {
		const data = await e.request.formData();
		const id = idOf(data, 'list_id');
		const body = Object.fromEntries(['result', 'value', 'note'].filter((k) => data.has(k)).map((k) => [k, text(data, k)]));
		const r = await send(e, `checklists/${id}/items/${idOf(data, 'item_id')}`, 'PATCH', body);
		if (!r.ok) return fail(r.status, { checkError: r.message, checkFor: id });
	},
	finishChecklist: async (e: Event) => {
		const data = await e.request.formData();
		const id = idOf(data, 'list_id');
		const r = await send(e, `checklists/${id}/finish`, 'POST', { minutes: minutesOf(data.get('spent_hours'), data.get('spent_minutes')), finished_job: data.get('finished_job') === '1' });
		if (!r.ok) return fail(r.status, { checkError: r.message, checkFor: id });
		flash(e.cookies, 'Checklist finished. What it found is in the logbook.');
	},
	runAgain: async (e: Event) => {
		const data = await e.request.formData();
		const r = await send(e, 'checklists', 'POST', { copy_id: idOf(data, 'list_id'), name: text(data, 'name'), job_id: idOf(data, 'job_id') });
		if (!r.ok) return fail(r.status, { checkError: r.message, checkFor: 0 });
		flash(e.cookies, 'Ready to check again.');
	},
	deleteChecklist: async (e: Event) => {
		const r = await send(e, `checklists/${idOf(await e.request.formData(), 'list_id')}`, 'DELETE');
		if (!r.ok) return fail(r.status, { checkError: r.message, checkFor: 0 });
		flash(e.cookies, 'Checklist removed.');
	}
};
