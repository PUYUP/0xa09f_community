import { minutesOf } from '#lib/jobs.js';
import { parseQuantity } from '#lib/units.js';
import { parseOdometer } from '#lib/vehicle/types.js';

/**
 * A logbook entry form (see log-entry-form.svelte) as the API's JSON: the
 * text, the status, parts (a line per place: used-parts.svelte), photos (photo_key /
 * photo_caption pairs), tools (tool_id) and parts found needed (needed_id /
 * needed_qty / needed_note), the job it was for and the time it took
 * (entry-job-fields.svelte). The API checks everything.
 */
export function logEntryBody(data: FormData) {
	return {
		body: String(data.get('body') ?? '').trim(),
		status: String(data.get('status') ?? ''),
		...headingOf(data),
		...workOf(data),
		...odometerOf(data),
		// ending a repair: how it ended (said only with the status Done)
		...(data.get('status') === 'done' && data.get('outcome') ? { outcome: String(data.get('outcome')), outcome_reason: String(data.get('outcome_reason') ?? '') } : {}),
		parts: partLinesOf(data),
		photo_keys: data.getAll('photo_key').map(String),
		photo_captions: data.getAll('photo_caption').map(String),
		attachment_keys: data.getAll('attachment_key').map(String),
		attachment_names: data.getAll('attachment_name').map(String),
		tool_ids: data.getAll('tool_id').map(Number).filter((n) => Number.isInteger(n) && n > 0),
		needed: neededOf(data),
		// finishing working notes: they go first, with their times in this zone
		draft_id: Number(data.get('draft_id')) || 0
	};
}

/** What an entry is headed with (entry-heading-fields.svelte): its title, the day of the work (in tz) and milestone. */
export function headingOf(data: FormData) {
	return {
		title: String(data.get('title') ?? '').trim(),
		worked_on: String(data.get('worked_on') ?? ''),
		tz: String(data.get('tz') ?? '').slice(0, 64),
		milestone: data.get('milestone') === '1'
	};
}

/** The job an entry was for, whether that finished it, and the time it took (entry-job-fields.svelte). */
export function workOf(data: FormData) {
	const job = Number(data.get('job_id')) || 0;
	return { job_id: job, finished_job: job > 0 && data.get('finished_job') === '1', minutes: minutesOf(data.get('spent_hours'), data.get('spent_minutes')) };
}

/** Vehicles: what the odometer showed (vehicle/odometer-field.svelte). One that is no number is refused by the API, with its reason. */
export function odometerOf(data: FormData) {
	if (!data.has('odometer')) return {};
	const value = parseOdometer(data.get('odometer'));
	return { odometer: { value: Number.isNaN(value) ? -1 : value, unit: String(data.get('odometer_unit') ?? '') } };
}

// A quantity that is none is refused by the API, with its reason.
const quantityOf = (typed: unknown) => parseQuantity(typed) || -1;

/** What was taken out and fitted: a line per place, each field sent once per line (part_id 0: not from the stock). */
export function partLinesOf(data: FormData) {
	const all = (k: string) => data.getAll(k).map((v) => String(v).trim());
	const [names, qtys, units, places, removed, origins] = ['part_name', 'part_qty', 'part_unit', 'part_place', 'part_removed', 'part_origin'].map(all);
	return all('part_id').map((id, i) => ({
		part_id: /^\d{1,18}$/.test(id) ? Number(id) : 0,
		name: names[i] ?? '',
		quantity: quantityOf(qtys[i]),
		unit: units[i] ?? '',
		place: places[i] ?? '',
		removed: removed[i] ?? '',
		origin: origins[i] ?? ''
	}));
}

/** The parts found needed in an entry form. */
export function neededOf(data: FormData) {
	const qty = data.getAll('needed_qty').map(quantityOf);
	const note = data.getAll('needed_note').map(String);
	return data
		.getAll('needed_id')
		.map((id, i) => ({ part_id: Number(id), quantity: qty[i], note: (note[i] ?? '').trim() }))
		.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0);
}
