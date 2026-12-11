/**
 * Plain text with its web addresses as links, as pieces to render (never as
 * HTML): only http(s) addresses become links; trailing punctuation that ends
 * a sentence (".", ",", ")" without its "(" ...) stays text.
 */
export type TextPiece = { text: string; href?: string };

const URL_RE = /\bhttps?:\/\/[^\s<>"'`]+/gi;

function trimEnd(url: string): string {
	let u = url;
	for (;;) {
		const last = u.at(-1) ?? '';
		if (/[.,;:!?'"]/.test(last)) u = u.slice(0, -1);
		else if (last === ')' && (u.match(/\(/g)?.length ?? 0) < (u.match(/\)/g)?.length ?? 0)) u = u.slice(0, -1);
		else return u;
	}
}

export function linkify(text: string): TextPiece[] {
	const pieces: TextPiece[] = [];
	let at = 0;
	for (const m of text.matchAll(URL_RE)) {
		const url = trimEnd(m[0]);
		const start = m.index ?? 0;
		let ok = false;
		try {
			const parsed = new URL(url);
			ok = parsed.protocol === 'http:' || parsed.protocol === 'https:';
		} catch {
			ok = false;
		}
		if (!ok) continue;
		if (start > at) pieces.push({ text: text.slice(at, start) });
		pieces.push({ text: url, href: url });
		at = start + url.length;
	}
	if (at < text.length) pieces.push({ text: text.slice(at) });
	return pieces;
}
