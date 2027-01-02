/**
 * What is being written, kept on this device until the server has it: a lost
 * connection, a flat battery or a closed page does not lose it. `had` is the
 * text the server had then. When the server has another one by now (written on
 * another device), neither is thrown away: the page offers the kept one
 * (components/kept-text.svelte).
 */
import { browser } from '$app/env';

type Written = { body: string };
export type Kept<T extends Written = Written> = { now: T; had: string; at: number };

// However the spaces are written: the server makes plain ones of them.
const bare = (s: string) => s.replace(/&nbsp;|\s+/g, '');
const same = (a: string, b: string) => bare(a) === bare(b);
const OTHER = ':other';

function read<T extends Written>(key: string): Kept<T> | null {
	try {
		const k = JSON.parse(localStorage.getItem(key) ?? 'null') as Kept<T> | null;
		return typeof k?.now?.body === 'string' ? k : null;
	} catch {
		return null;
	}
}

/** Keep it: until `letGo`, when the server has it. */
export function keepText<T extends Written>(key: string, now: T, had: string) {
	try {
		localStorage.setItem(key, JSON.stringify({ now, had, at: Date.now() } satisfies Kept<T>));
	} catch {
		// no room, or no storage in this browser: the page still has it
	}
}
export function letGo(key: string) {
	if (browser) localStorage.removeItem(key);
}
export const letGoOther = (key: string) => letGo(key + OTHER);

/**
 * What this device kept, now that the server says `has`: to go on with
 * (`mine`), and one that does not follow from it (`other`), set aside until
 * its owner decides.
 */
export function keptText<T extends Written>(key: string, has: string): { mine?: T; other?: Kept<T> } {
	const k = read<T>(key);
	if (k && (same(k.had, has) || same(k.now.body, has))) return { mine: k.now, other: read<T>(key + OTHER) ?? undefined };
	if (k?.now.body.trim()) localStorage.setItem(key + OTHER, JSON.stringify(k));
	letGo(key);
	return { other: read<T>(key + OTHER) ?? undefined };
}
