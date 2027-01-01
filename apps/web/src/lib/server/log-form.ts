/**
 * A logbook entry form (see log-entry-form.svelte) as the API's JSON: the
 * text, the status, parts (part_id / part_qty pairs), photos (photo_key /
 * photo_caption pairs), tools (tool_id) and parts found needed (needed_id /
 * needed_qty / needed_note). The API checks everything.
 */
export function logEntryBody(data: FormData) {
	const qty = data.getAll('part_qty').map(Number);
	return {
		body: String(data.get('body') ?? '').trim(),
		status: String(data.get('status') ?? ''),
		...headingOf(data),
		// ending a repair: how it ended (said only with the status Done)
		...(data.get('status') === 'done' && data.get('outcome') ? { outcome: String(data.get('outcome')), outcome_reason: String(data.get('outcome_reason') ?? '') } : {}),
		parts: data
			.getAll('part_id')
			.map((id, i) => ({ part_id: Number(id), quantity: qty[i] }))
			.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0),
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

/** The parts found needed in an entry form. */
export function neededOf(data: FormData) {
	const qty = data.getAll('needed_qty').map(Number);
	const note = data.getAll('needed_note').map(String);
	return data
		.getAll('needed_id')
		.map((id, i) => ({ part_id: Number(id), quantity: qty[i], note: (note[i] ?? '').trim() }))
		.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0);
}
