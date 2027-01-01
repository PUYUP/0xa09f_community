/**
 * Parts picked in a form (an entry's parts used or needed, a list of parts
 * needed, a receipt) before they are sent. An entry has a line per place, so
 * one part can be on several; the others have each part once.
 */
import type { BomLine, LogEntry } from '#lib/server/api.js';

export type PickedPart = {
	key: number;
	/** the part in the workshop's stock; 0: not from it */
	id: number;
	name: string;
	part_number?: string;
	/** how much the stock has (before this, when changing an entry) */
	stock: number;
	qty: number;
	unit: string;
	/** needed: where it goes */
	note?: string;
	/** an entry: where it went, what came out there, and where the part comes from */
	place?: string;
	removed?: string;
	origin?: string;
	/** a receipt: what was paid, as typed, and how many the stock already counts */
	price?: string;
	was?: number;
};

let keys = 0;
export const pickedPart = (p: Partial<PickedPart>): PickedPart => ({ id: 0, name: '', stock: 0, qty: 1, unit: 'pcs', ...p, key: ++keys });

/** An entry's lines, to change them: `stock` is the stock before the entry took its parts. */
export function usedOf(e: Pick<LogEntry, 'parts'>): PickedPart[] {
	const lines = e.parts ?? [];
	const taken = (id?: number) => lines.reduce((n, l) => (l.part_id === id ? n + l.quantity : n), 0);
	return lines.map((l) =>
		pickedPart({
			id: l.part_id ?? 0,
			name: l.part_name,
			part_number: l.part_number,
			stock: l.part_id ? (l.stock ?? 0) + taken(l.part_id) : 0,
			qty: l.quantity,
			unit: l.unit,
			place: l.place ?? '',
			removed: l.removed ?? '',
			origin: l.origin ?? ''
		})
	);
}

/** An entry's parts needed, to change them. */
export const neededOf = (e: Pick<LogEntry, 'needed'>): PickedPart[] =>
	(e.needed ?? []).map((n) => pickedPart({ id: n.part_id, name: n.part_name, qty: n.quantity, unit: n.unit, note: n.note ?? '' }));

/** What a job's list of parts still needs, as the parts dialog offers it. */
export type NeededPart = Pick<BomLine, 'part_id' | 'part_name' | 'needed' | 'used' | 'stock' | 'unit'> & { note?: string };
