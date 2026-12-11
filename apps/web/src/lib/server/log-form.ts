/**
 * A logbook entry form (see log-entry-form.svelte) as the API's JSON: the
 * text, the status, parts (part_id / part_qty pairs), photos (photo_key /
 * photo_caption pairs) and tools (tool_id). The API checks everything.
 */
export function logEntryBody(data: FormData) {
	const qty = data.getAll('part_qty').map(Number);
	return {
		body: String(data.get('body') ?? '').trim(),
		status: String(data.get('status') ?? ''),
		parts: data
			.getAll('part_id')
			.map((id, i) => ({ part_id: Number(id), quantity: qty[i] }))
			.filter((p) => Number.isInteger(p.part_id) && p.part_id > 0),
		photo_keys: data.getAll('photo_key').map(String),
		photo_captions: data.getAll('photo_caption').map(String),
		tool_ids: data.getAll('tool_id').map(Number).filter((n) => Number.isInteger(n) && n > 0)
	};
}
