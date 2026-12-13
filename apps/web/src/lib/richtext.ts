/**
 * Plain text with a little structure, as pieces to render (never as HTML):
 * ```fenced blocks``` are code (an optional language word after the opening
 * fence is dropped), `backticks` are inline code, and outside code the web
 * addresses become links (see linkify) and #hashtags links to their page
 * (/tags/<name>; the same rules as the API's: 2–40 letters, digits, - or _,
 * at least one letter, not glued to a word).
 */
import { linkify, type TextPiece } from '#lib/linkify.js';

export type RichPiece = { kind: 'text'; pieces: Inline[] } | { kind: 'code'; code: string };
export type Inline = TextPiece & { code?: boolean; tag?: string };

function inline(text: string): Inline[] {
	const out: Inline[] = [];
	const parts = text.split(/(`[^`\n]+`)/);
	for (const p of parts) {
		if (!p) continue;
		if (p.length > 2 && p.startsWith('`') && p.endsWith('`')) out.push({ text: p.slice(1, -1), code: true });
		else for (const piece of linkify(p)) out.push(...(piece.href ? [piece] : hashtags(piece.text)));
	}
	return out;
}

const TAG_RE = /(^|[^\p{L}\p{N}_&/#])#([\p{L}\p{N}][\p{L}\p{N}_-]{1,39})/gu;

/** A text's #hashtags as links to their page; the rest stays text. */
export function hashtags(text: string): Inline[] {
	const out: Inline[] = [];
	let at = 0;
	for (const m of text.matchAll(TAG_RE)) {
		const label = m[2].replace(/[-_]+$/, '');
		if (label.length < 2 || !/\p{L}/u.test(label)) continue;
		const start = (m.index ?? 0) + m[1].length; // the "#"
		if (start > at) out.push({ text: text.slice(at, start) });
		out.push({ text: `#${label}`, tag: label.toLowerCase() });
		at = start + 1 + label.length;
	}
	if (at < text.length) out.push({ text: text.slice(at) });
	return out;
}

export function richText(text: string): RichPiece[] {
	const out: RichPiece[] = [];
	const re = /```[^\n`]*\n?([\s\S]*?)```/g;
	let at = 0;
	for (const m of text.matchAll(re)) {
		const start = m.index ?? 0;
		if (start > at) out.push({ kind: 'text', pieces: inline(text.slice(at, start).replace(/\n$/, '')) });
		out.push({ kind: 'code', code: m[1].replace(/\n$/, '') });
		at = start + m[0].length;
		if (text[at] === '\n') at += 1;
	}
	if (at < text.length) out.push({ kind: 'text', pieces: inline(text.slice(at)) });
	return out;
}
