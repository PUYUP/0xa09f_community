/** When the work of a logbook entry was done, which may be long before it was written. */
type Entry = { worked_at?: string; created_at: string };

/** Written down later: its day counts, not the time. */
export const isBackDated = (e: Entry) => !!e.worked_at && new Date(e.created_at).getTime() - new Date(e.worked_at).getTime() > 60_000;

/** "Jun 1, 2019" for earlier work, "Jan 1, 2027, 9:14 PM" for an entry written as it was done. */
export function entryWhen(e: Entry, timeZone?: string): string {
	const date = { day: 'numeric', month: 'short', year: 'numeric', timeZone } as const;
	return isBackDated(e)
		? new Date(e.worked_at!).toLocaleDateString('en-US', date)
		: new Date(e.created_at).toLocaleString('en-US', { ...date, hour: 'numeric', minute: '2-digit' });
}

/** "2019-06-01" as the viewer's clock has it, for a date field. */
export function dayOf(iso: string | Date): string {
	const d = new Date(iso);
	return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}
