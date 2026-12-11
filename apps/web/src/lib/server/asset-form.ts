/**
 * Reading the inventory form (new and edit pages) into the API's JSON. The
 * API validates everything; this only turns form strings into the right types.
 */
export function assetBody(data: FormData) {
	const text = (k: string) => String(data.get(k) ?? '').trim();
	const year = text('year');
	const quantity = text('quantity');
	const units = text('units');
	return {
		kind: text('kind'),
		name: text('name'),
		brand: text('brand'),
		model: text('model'),
		year: year ? Number(year) : null,
		serial: text('serial'),
		notes: text('notes'),
		status: text('status') || undefined,
		quantity: quantity ? Number(quantity) : undefined,
		units: units ? Number(units) : undefined,
		condition: text('condition') || undefined
	};
}
