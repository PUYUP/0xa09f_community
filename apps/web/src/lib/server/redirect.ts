/**
 * Where to send someone back to after a small action ("Not now", the theme
 * switch, opening a notification): only a path on this site. Anything else,
 * including tricks like "//evil.example", "/\\evil.example" or control
 * characters, falls back to a safe default instead of redirecting away or
 * failing with an error.
 */
const BASE = 'http://a09f.invalid';

export function safeBack(value: FormDataEntryValue | null | undefined, fallback = '/'): string {
	const raw = typeof value === 'string' ? value : '';
	// Paths only, with no backslashes or control characters at all.
	if (!raw.startsWith('/') || raw.startsWith('//') || /[\\\u0000-\u001f\u007f]/.test(raw)) return fallback;
	try {
		const url = new URL(raw, BASE);
		if (url.origin !== BASE) return fallback;
		return url.pathname + url.search + url.hash;
	} catch {
		return fallback;
	}
}
