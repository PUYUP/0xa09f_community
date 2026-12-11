/**
 * "← Inventory" on an item's page goes back to the list as it was left: the
 * same kind filter and page. The list remembers its address for this tab when
 * it is actually shown (sessionStorage), not when SvelteKit merely preloads
 * it on hover, which a server-side cookie could not tell apart.
 */
const key = (slug: string) => `a09f:inventory-list:${slug}`;

export function rememberInventoryList(slug: string, address: string) {
	try {
		sessionStorage.setItem(key(slug), address);
	} catch {
		/* storage unavailable (private mode): fall back to the first page */
	}
}

export function inventoryListAddress(slug: string, fallback: string): string {
	try {
		const saved = sessionStorage.getItem(key(slug));
		return saved && saved.split('?')[0] === fallback ? saved : fallback;
	} catch {
		return fallback;
	}
}
