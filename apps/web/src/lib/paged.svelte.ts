/**
 * A long list shown a page at a time, newest first: the first page comes
 * with the page's data; next() adds the following one (older than the last
 * shown). After the first page comes again (a change), the older pages shown
 * are fetched again too. Create it while a component starts.
 */
import { untrack } from 'svelte';

export type Page<T> = { items: T[]; has_more: boolean };

export class Paged<T extends { id: number }> {
	more = $state<T[]>([]);
	moreHasMore = $state(false);
	loading = $state(false);
	error = $state('');

	constructor(
		private first: () => T[],
		private firstHasMore: () => boolean,
		private fetchPage: (before: number, limit?: number) => Promise<Page<T>>
	) {
		$effect(() => {
			const f = this.first();
			const n = untrack(() => this.more.length);
			if (!n || !f.length) return;
			this.fetchPage(f.at(-1)!.id, n)
				.then((p) => {
					this.more = p.items;
					this.moreHasMore = p.has_more;
				})
				.catch(() => {});
		});
	}

	get items(): T[] {
		const f = this.first();
		const seen = new Set(f.map((x) => x.id));
		return [...f, ...this.more.filter((x) => !seen.has(x.id))];
	}

	get hasMore(): boolean {
		return this.more.length ? this.moreHasMore : this.firstHasMore();
	}

	get lastId(): number {
		return this.items.at(-1)?.id ?? 0;
	}

	/** For the "Show older" link: with JavaScript, add the next page here. */
	next = async (ev?: Event) => {
		ev?.preventDefault();
		if (this.loading) return;
		this.loading = true;
		this.error = '';
		try {
			const p = await this.fetchPage(this.lastId);
			this.more = [...this.more, ...p.items];
			this.moreHasMore = p.has_more;
		} catch (e) {
			this.error = e instanceof Error ? e.message : String(e);
		} finally {
			this.loading = false;
		}
	};
}
