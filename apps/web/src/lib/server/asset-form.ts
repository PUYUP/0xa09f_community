import { parseQuantity } from '#lib/units.js';
import { parseOdometer } from '#lib/vehicle/types.js';

/**
 * Reading the item form (new and edit pages) into the API's JSON. The
 * API validates everything; this only turns form strings into the right types.
 */
export function assetBody(data: FormData) {
	const text = (k: string) => String(data.get(k) ?? '').trim();
	const year = text('year');
	// A quantity; undefined: left empty. One that is none is refused by the API, with its reason.
	const amount = (k: string) => (text(k) === '' ? undefined : Number(text(k)) === 0 ? 0 : parseQuantity(text(k)) || -1);
	const units = text('units');
	const odometer = parseOdometer(data.get('odometer'));
	// Adding a tool: one row of fields per physical unit (repeated names).
	const all = (k: string) => data.getAll(k).map((v) => String(v).trim());
	const labels = all('unit_label');
	const serials = all('unit_serial');
	const conditions = all('unit_condition');
	const notes = all('unit_note');
	const unitList = labels.map((label, i) => ({
		label,
		serial: serials[i] ?? '',
		condition: conditions[i] || 'working',
		condition_note: notes[i] ?? ''
	}));
	return {
		kind: text('kind'),
		// what it is for: electronics, vehicle or both (absent: the workshop's only field, or unchanged)
		field: text('field') || undefined,
		// vehicles
		...(data.has('generation')
			? {
					vehicle_type: text('vehicle_type'),
					generation: text('generation'),
					engine_code: text('engine_code'),
					distance_unit: text('distance_unit'),
					odometer: odometer === null ? undefined : { value: Number.isNaN(odometer) ? -1 : odometer, unit: text('distance_unit') }
				}
			: {}),
		// vehicles: the numbers only the workshop's people see (absent: unchanged)
		identity: data.has('vin')
			? { plate: text('plate'), vin: text('vin'), engine_no: text('engine_no'), gearbox_no: text('gearbox_no'), body_no: text('body_no'), other: text('other_numbers') }
			: undefined,
		name: text('name'),
		brand: text('brand'),
		model: text('model'),
		year: year ? Number(year) : null,
		serial: text('serial'),
		notes: text('notes'),
		// hand-picked hashtags: "smps, #audio vintage" → ["smps","audio","vintage"]
		tags: data.has('tags')
			? text('tags')
					.split(/[\s,]+/)
					.map((t) => t.replace(/^#+/, ''))
					.filter(Boolean)
			: undefined,
		status: text('status') || undefined,
		// adding a repair or project: the text of its first logbook entry
		first_entry: text('first_entry') || undefined,
		started_on: text('started_on') || undefined,
		tz: text('tz') || undefined,
		quantity: amount('quantity'),
		// parts: what it is, where it is kept, and the least to keep
		...(data.has('part_number')
			? {
					unit: text('unit'),
					part_number: text('part_number'),
					spec: text('spec'),
					equivalents: text('equivalents'),
					location: text('location'),
					min_stock: amount('min_stock') ?? null,
					origin: text('origin')
				}
			: {}),
		units: units ? Number(units) : undefined,
		unit_list: unitList.length ? unitList : undefined,
		condition: text('condition') || undefined,
		// only for the workshop's people (absent: unchanged)
		people_only: data.has('people_only') ? text('people_only') === '1' : undefined,
		// repairs: the workshop's service it is done under (0: none; absent: unchanged)
		service_id: data.has('service_id') ? Number(text('service_id')) || 0 : undefined,
		// the vehicle it is a part of (0: none; absent: unchanged)
		vehicle_id: data.has('vehicle_id') && text('vehicle_id') !== text('vehicle_was') ? Number(text('vehicle_id')) || 0 : undefined,
		// devices: whose it is (the API keeps it for the workshop's people only)
		owner: { name: text('owner_name'), address: text('owner_address'), contact: text('owner_contact') }
	};
}
