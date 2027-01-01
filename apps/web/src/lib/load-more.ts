/**
 * "Show older": the next page of an item's long list (logbook, its photos,
 * stock history, parts used), older than the last one shown.
 */
export type ListName = 'log' | 'photos' | 'stock' | 'parts' | 'used';

export async function loadMore<T>(slug: string, id: number, list: ListName, opts: { before?: number; from?: number; limit?: number; /** the logbook: this job's entries only */ job?: number }): Promise<T> {
	const qs = new URLSearchParams({ list });
	if (opts.before) qs.set('before', String(opts.before));
	if (opts.from) qs.set('from', String(opts.from));
	if (opts.job) qs.set('job', String(opts.job));
	if (opts.limit) qs.set('limit', String(opts.limit));
	const res = await fetch(`/w/${slug}/inventory/${id}/more?${qs}`);
	const data = (await res.json().catch(() => ({}))) as T & { message?: string };
	if (!res.ok) throw new Error(data.message ?? 'That did not load. Please try again.');
	return data;
}
