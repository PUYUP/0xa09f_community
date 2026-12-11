/**
 * Plain text with a little structure, as pieces to render (never as HTML):
 * ```fenced blocks``` are code (an optional language word after the opening
 * fence is dropped), `backticks` are inline code, and outside code the web
 * addresses become links (see linkify).
 */
import { linkify, type TextPiece } from '#lib/linkify.js';

export type RichPiece = { kind: 'text'; pieces: Inline[] } | { kind: 'code'; code: string };
export type Inline = TextPiece & { code?: boolean };

function inline(text: string): Inline[] {
	const out: Inline[] = [];
	const parts = text.split(/(`[^`\n]+`)/);
	for (const p of parts) {
		if (!p) continue;
		if (p.length > 2 && p.startsWith('`') && p.endsWith('`')) out.push({ text: p.slice(1, -1), code: true });
		else out.push(...linkify(p));
	}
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
