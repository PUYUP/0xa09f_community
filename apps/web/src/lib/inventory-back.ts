/**
 * "← Repairs / Projects / Tools / Parts" on an item's page goes back to its list
 * as it was left: the same search, filter and page. Each list remembers its
 * address for this tab when it is actually shown (sessionStorage), not when
 * SvelteKit merely preloads it on hover, which a server-side cookie could not
 * tell apart. One memory per list (its path).
 */
const key = (listPath: string) => `a09f:list:${listPath}`;

export function rememberInventoryList(_slug: string, address: string) {
	try {
		sessionStorage.setItem(key(address.split('?')[0]), address);
	} catch {
		/* storage unavailable (private mode): fall back to the first page */
	}
}

export function inventoryListAddress(_slug: string, fallback: string): string {
	try {
		const saved = sessionStorage.getItem(key(fallback));
		return saved && saved.split('?')[0] === fallback ? saved : fallback;
	} catch {
		return fallback;
	}
}
