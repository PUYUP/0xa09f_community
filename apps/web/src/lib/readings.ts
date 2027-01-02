/**
 * Readings (what was measured, before and after) and checklists: how they are
 * shown and typed. The rules live in the Go API (readings.go, checklists.go).
 */
import type { CheckItem, CheckResult, ReadingRow } from '#lib/server/api.js';

/** A limit as typed: "4,75" is 4.75, empty is none (undefined), anything else NaN. */
export function limitOf(typed: string): number | undefined {
	const t = typed.trim().replace(',', '.');
	if (!t) return undefined;
	return /^[+-]?\d{1,12}(\.\d{1,9})?$/.test(t) ? Number(t) : NaN;
}

/** A value against its limits, while it is typed; the API says it again. */
export function stateOf(value: string, min?: number, max?: number): '' | 'ok' | 'low' | 'high' {
	const t = value.trim().replace(',', '.');
	if (!/^[+-]?\d{1,12}(\.\d{1,9})?$/.test(t) || (min === undefined && max === undefined)) return '';
	const n = Number(t);
	return min !== undefined && n < min ? 'low' : max !== undefined && n > max ? 'high' : 'ok';
}
/** What the two columns are called: a tool is measured as it was found and as it was left. */
export const columnsOf = (kind: string) => (kind === 'tool' ? { before: 'As found', after: 'As left' } : { before: 'Before', after: 'After' });

export const STATE_TEXT = { ok: 'Within limits', low: 'Below limit', high: 'Above limit' } as const;

/** "4.75 to 5.25 V", "at most 50 mV", "expect 33.33 rpm"; "" without limits. */
export function limitsText(r: Pick<ReadingRow, 'min' | 'max' | 'expected' | 'unit'>): string {
	const unit = r.unit ? ` ${r.unit}` : '';
	const range =
		r.min !== undefined && r.max !== undefined
			? r.min === -r.max ? `±${r.max}${unit}` : `${r.min} to ${r.max}${unit}`
			: r.min !== undefined ? `at least ${r.min}${unit}` : r.max !== undefined ? `at most ${r.max}${unit}` : '';
	return [range, r.expected ? `expect ${r.expected}` : ''].filter(Boolean).join(', ');
}

/** Lines one after the other for the same place ("V1"), together. */
export function byPlace<T extends { place?: string }>(rows: T[]): { place: string; rows: T[] }[] {
	const out: { place: string; rows: T[] }[] = [];
	for (const r of rows) {
		const last = out.at(-1);
		if (last && last.place === (r.place ?? '')) last.rows.push(r);
		else out.push({ place: r.place ?? '', rows: [r] });
	}
	return out;
}

/** "Plate voltage (V)" measures "Plate voltage" in V. */
export function lineOf(text: string): { label: string; unit: string } {
	const m = text.trim().match(/^(.+?)\s*\(([^()]{1,20})\)$/);
	return m ? { label: m[1], unit: m[2].trim() } : { label: text.trim(), unit: '' };
}

export const RESULTS: { value: Exclude<CheckResult, ''>; label: string }[] = [
	{ value: 'pass', label: 'Passed' },
	{ value: 'fail', label: 'Failed' },
	{ value: 'na', label: 'Not needed' }
];

/** "12 passed, 1 failed, 2 not checked" */
export function countsText(items: Pick<CheckItem, 'result'>[]): string {
	const n = (r: CheckResult) => items.filter((i) => i.result === r).length;
	return [[n('pass'), 'passed'], [n('fail'), 'failed'], [n('na'), 'not needed'], [n(''), 'not checked']]
		.filter(([c]) => c)
		.map(([c, t]) => `${c} ${t}`)
		.join(', ');
}

/** Things one after the other in the same section, together. */
export function bySection<T extends { section?: string }>(items: T[]): { section: string; items: T[] }[] {
	const out: { section: string; items: T[] }[] = [];
	for (const i of items) {
		const last = out.at(-1);
		if (last && last.section === (i.section ?? '')) last.items.push(i);
		else out.push({ section: i.section ?? '', items: [i] });
	}
	return out;
}

/** A checklist as text, to change it: one thing per line, "Sound:" starts a section. */
export const listText = (items: Pick<CheckItem, 'section' | 'text'>[]) =>
	bySection(items)
		.map((s) => [...(s.section ? [`${s.section}:`] : []), ...s.items.map((i) => i.text)].join('\n'))
		.join('\n\n');

/**
 * ...and back. What is still there word for word keeps its result (`old`); a
 * line that was reworded is a new thing to check.
 */
export function itemsOf(text: string, old: CheckItem[] = []): { id?: number; section: string; text: string }[] {
	const left = [...old];
	let section = '';
	const out: { id?: number; section: string; text: string }[] = [];
	for (const line of text.split('\n').map((l) => l.trim().replace(/\s+/g, ' ')).filter(Boolean)) {
		if (line.length > 1 && line.endsWith(':')) {
			section = line.slice(0, -1).trim();
			continue;
		}
		out.push({ section, text: line });
	}
	// Those in the same section first, so that two alike keep their own.
	for (const same of [(o: CheckItem, n: { section: string }) => (o.section ?? '') === n.section, () => true])
		for (const item of out) {
			if (item.id) continue;
			const at = left.findIndex((o) => o.text === item.text && same(o, item));
			if (at >= 0) item.id = left.splice(at, 1)[0].id;
		}
	return out;
}
