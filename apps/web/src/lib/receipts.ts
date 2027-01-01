/** "Dec 31, 2026": the day on a receipt, the same day in every time zone. */
export const boughtOn = (day: string) => new Date(`${day}T00:00:00Z`).toLocaleDateString('en-US', { timeZone: 'UTC', day: 'numeric', month: 'short', year: 'numeric' });

/** "until Dec 31, 2027", or "ended on …". Its last day counts, where the reader is. */
export const warrantyText = (until: string, today = localDay()) => `${until >= today ? 'until' : 'ended on'} ${boughtOn(until)}`;

/** "EL84, Fuse 2A, Resistor 10k and 3 more" */
export function partNames(names: string[], parts: number): string {
	const shown = names.slice(0, 3);
	const more = parts - shown.length;
	return shown.join(', ') + (more > 0 ? (shown.length ? ` and ${more} more` : `${more} ${more === 1 ? 'part' : 'parts'} no longer listed`) : '');
}

/** "1.4 MB", "320 KB" */
export const fileSize = (n: number) => (n >= 1024 * 1024 ? `${(n / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`);

/** A day so many days or months after another, as a date field takes it ("2026-01-31" and a month: "2026-02-28"). */
export function dayAfter(day: string, { days = 0, months = 0 }: { days?: number; months?: number }): string {
	const [y, m, d] = day.split('-').map(Number);
	if (!y || !m || !d) return '';
	const last = new Date(Date.UTC(y, m + months, 0)).getUTCDate();
	return new Date(Date.UTC(y, m - 1 + months, Math.min(d, last) + days)).toISOString().slice(0, 10);
}

/** Today where the reader is, as a date field takes it: "2026-12-31". */
export function localDay(d = new Date()): string {
	return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}
