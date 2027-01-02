/**
 * Form actions for a vehicle in pieces: its bags, what is sent out, and how
 * original its parts are. A refusal comes back with what it is about:
 * bagError, sentError + sentFor (the shipment), originalError + originalFor
 * (0: the new one).
 */
import { fail, type Cookies } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { parseAmount } from '#lib/money.js';

export type VehicleEvent = { request: Request; locals: App.Locals; params: { id?: string }; cookies: Cookies };
const text = (data: FormData, k: string) => String(data.get(k) ?? '').trim();
const idOf = (data: FormData, k: string) => (/^\d{1,18}$/.test(text(data, k)) ? Number(text(data, k)) : 0);
/** A whole number as typed; nothing: 0. What is not one is refused by the API (-1). */
const count = (data: FormData, k: string) => {
	const t = text(data, k).replace(/[\s,]/g, '');
	return !t ? 0 : /^\d{1,6}$/.test(t) ? Number(t) : -1;
};
/** "1,5,9" and repeated fields alike. */
const idsOf = (data: FormData, k: string) => data.getAll(k).flatMap((v) => String(v).split(',')).map(Number).filter((n) => Number.isSafeInteger(n) && n > 0);
const many = (n: number) => `${n} ${n === 1 ? 'bag' : 'bags'}`;

// ---- bags ----------------------------------------------------------------------------------

/** What the form of a bag sends (bag-form.svelte). */
export const bagOf = (data: FormData) => ({
	number: count(data, 'number'),
	name: text(data, 'name'),
	origin: text(data, 'origin'),
	side: text(data, 'side'),
	fastener_count: count(data, 'fastener_count'),
	fasteners: text(data, 'fasteners'),
	stored_at: text(data, 'stored_at'),
	verdict: text(data, 'verdict'),
	kept: data.get('kept') === '1',
	note: text(data, 'note'),
	job_id: idOf(data, 'job_id'),
	removed_on: text(data, 'removed_on'),
	mark: text(data, 'mark'),
	mark_year: count(data, 'mark_year')
});
export const photoKeys = (data: FormData) => data.getAll('photo_key').map(String);

const STATE_SAID: Record<string, string> = { refitted: 'refitted', left_off: 'marked as staying off', off: 'off again' };

export const bagActions = {
	// One bag or several: back on the vehicle, staying off (why), or off again.
	setBags: async (e: VehicleEvent) => {
		const data = await e.request.formData();
		const ids = idsOf(data, 'bag_id'), state = text(data, 'state');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/bags/state`, { method: 'POST', body: { ids, state, on: text(data, 'on'), why: text(data, 'why') } }));
		if (!r.ok) return fail(r.status, { bagError: r.message });
		flash(e.cookies, `${ids.length === 1 ? 'The bag is' : `${many(ids.length)} are`} ${STATE_SAID[state]}.`);
	},
	moveBags: async (e: VehicleEvent) => {
		const data = await e.request.formData();
		const ids = idsOf(data, 'bag_id'), stored_at = text(data, 'stored_at');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/bags/move`, { method: 'POST', body: { ids, stored_at } }));
		if (!r.ok) return fail(r.status, { bagError: r.message });
		flash(e.cookies, `${ids.length === 1 ? 'The bag is' : `${many(ids.length)} are`} in ${stored_at} now.`);
	}
};

// ---- sent out --------------------------------------------------------------------------------

/** What the form of a shipment sends (sent-out-form.svelte): the bags ticked, then its lines. */
export function sentOutOf(data: FormData) {
	const ids = data.getAll('line_id').map((v) => Number(v) || 0);
	const inBag = data.getAll('line_bag').map((v) => Number(v) || 0);
	const quantities = data.getAll('line_quantity').map((v) => (String(v).trim() === '' ? 1 : /^\d{1,5}$/.test(String(v).trim()) ? Number(v) : -1));
	const lines = data
		.getAll('line_name')
		.map((v, i) => ({ id: ids[i] ?? 0, bag_id: inBag[i] ?? 0, name: String(v).trim(), quantity: quantities[i] ?? 1 }))
		.filter((l) => l.name);
	const bags = idsOf(data, 'bag_id').map((bag_id) => ({ id: 0, bag_id, name: '', quantity: 1 }));
	const amount = parseAmount(text(data, 'amount'));
	return {
		bad: Number.isNaN(amount),
		body: {
			shop: text(data, 'shop'),
			contact: text(data, 'contact'),
			work: text(data, 'work'),
			note: text(data, 'note'),
			sent_on: text(data, 'sent_on'),
			promised_on: text(data, 'promised_on'),
			job_id: idOf(data, 'job_id'),
			parts: [...bags, ...lines],
			amount,
			currency: text(data, 'currency')
		}
	};
}

export const sentOutActions = {
	// Each part still out: back, not coming back (why), or not yet. Also takes that back.
	sentBack: async (e: VehicleEvent) => {
		const data = await e.request.formData();
		const sid = idOf(data, 'sent_id');
		const parts = [...data.keys()]
			.filter((k) => /^part_\d+$/.test(k))
			.map((k) => ({ id: Number(k.slice(5)), state: text(data, k), why: text(data, `why_${k.slice(5)}`) }))
			.filter((p) => p.state !== text(data, `was_${p.id}`));
		const no = (status: number, sentError: string) => fail(status, { sentError, sentFor: sid });
		if (!parts.length) return no(400, 'Choose what is back, or what will not come back.');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/sent-out/${sid}/back`, { method: 'POST', body: { on: text(data, 'on'), parts } }));
		if (!r.ok) return no(r.status, r.message);
		flash(e.cookies, 'Saved.');
	},
	deleteSentOut: async (e: VehicleEvent) => {
		const sid = idOf(await e.request.formData(), 'sent_id');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/sent-out/${sid}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { sentError: r.message, sentFor: sid });
		flash(e.cookies, 'Removed.');
	}
};

// ---- how original its parts are --------------------------------------------------------------

const originalOf = (data: FormData) => ({ component: text(data, 'component'), mark: text(data, 'mark'), year: count(data, 'year'), note: text(data, 'note') });

export const originalityActions = {
	addOriginal: async (e: VehicleEvent) => {
		const body = originalOf(await e.request.formData());
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/originality`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { originalError: r.message, originalFor: 0 });
		flash(e.cookies, `${body.component} added.`);
	},
	setOriginal: async (e: VehicleEvent) => {
		const data = await e.request.formData();
		const id = idOf(data, 'original_id');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/originality/${id}`, { method: 'PUT', body: originalOf(data) }));
		if (!r.ok) return fail(r.status, { originalError: r.message, originalFor: id });
		flash(e.cookies, 'Saved.');
	},
	deleteOriginal: async (e: VehicleEvent) => {
		const id = idOf(await e.request.formData(), 'original_id');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/originality/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { originalError: r.message, originalFor: id });
		flash(e.cookies, 'Removed from the list.');
	}
};

// ---- its parts with a page of their own ------------------------------------------------------

export const pieceActions = {
	linkPiece: async (e: VehicleEvent) => {
		const piece = idOf(await e.request.formData(), 'piece_id');
		if (!piece) return fail(400, { pieceError: 'Choose the repair or project that is a part of it.' });
		const r = await tryApi(() => api(e.locals, `/v1/assets/${piece}/part-of`, { method: 'PUT', body: { vehicle_id: Number(e.params.id) } }));
		if (!r.ok) return fail(r.status, { pieceError: r.message });
		flash(e.cookies, 'Linked. The two pages now show each other.');
	},
	removePiece: async (e: VehicleEvent) => {
		const piece = idOf(await e.request.formData(), 'piece_id');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/pieces/${piece}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { pieceError: r.message });
		flash(e.cookies, 'Unlinked.');
	}
};
