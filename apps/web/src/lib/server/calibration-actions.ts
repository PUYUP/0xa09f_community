/**
 * Form actions for the calibrations of a tool's units (unit-calibration.svelte).
 * A refusal comes back as calibrationError + calibrationFor: "u<unit>" for a
 * new one, "c<calibration>" for one being corrected.
 */
import { fail, type Cookies } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';

type Event = { request: Request; locals: App.Locals; params: { id?: string }; cookies: Cookies };
const text = (data: FormData, k: string) => String(data.get(k) ?? '').trim();
const idOf = (data: FormData, k: string) => (/^\d{1,18}$/.test(text(data, k)) ? Number(text(data, k)) : 0);

const bodyOf = (data: FormData) => ({
	calibrated_on: text(data, 'calibrated_on'),
	due_on: text(data, 'due_on'),
	by: text(data, 'by'),
	reference: text(data, 'reference'),
	certificate: text(data, 'certificate'),
	found: text(data, 'found'),
	adjusted: data.get('adjusted') === '1',
	note: text(data, 'note'),
	sheet_id: idOf(data, 'sheet_id')
});

export const calibrationActions = {
	addCalibration: async (e: Event) => {
		const data = await e.request.formData();
		const unit = idOf(data, 'unit_id'), log = data.get('log') === '1';
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/units/${unit}/calibrations`, { method: 'POST', body: { ...bodyOf(data), log } }));
		if (!r.ok) return fail(r.status, { calibrationError: r.message, calibrationFor: `u${unit}` });
		flash(e.cookies, log ? 'Calibration saved, and written in the logbook.' : 'Calibration saved.');
	},
	updateCalibration: async (e: Event) => {
		const data = await e.request.formData();
		const id = idOf(data, 'calibration_id');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/calibrations/${id}`, { method: 'PATCH', body: bodyOf(data) }));
		if (!r.ok) return fail(r.status, { calibrationError: r.message, calibrationFor: `c${id}` });
		flash(e.cookies, 'Calibration saved.');
	},
	deleteCalibration: async (e: Event) => {
		const id = idOf(await e.request.formData(), 'calibration_id');
		const r = await tryApi(() => api(e.locals, `/v1/assets/${e.params.id}/calibrations/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { calibrationError: r.message, calibrationFor: `c${id}` });
		flash(e.cookies, 'Calibration removed.');
	}
};
