/** "Dec 31, 2026": the day on a receipt, the same day in every time zone. */
export const boughtOn = (day: string) => new Date(`${day}T00:00:00Z`).toLocaleDateString('en-US', { timeZone: 'UTC', day: 'numeric', month: 'short', year: 'numeric' });

/** "EL84, Fuse 2A, Resistor 10k and 3 more" */
export function partNames(names: string[], parts: number): string {
	const shown = names.slice(0, 3);
	const more = parts - shown.length;
	return shown.join(', ') + (more > 0 ? (shown.length ? ` and ${more} more` : `${more} ${more === 1 ? 'part' : 'parts'} no longer listed`) : '');
}

/** "1.4 MB", "320 KB" */
export const fileSize = (n: number) => (n >= 1024 * 1024 ? `${(n / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`);

/** Today where the reader is, as a date field takes it: "2026-12-31". */
export function localDay(d = new Date()): string {
	return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}
