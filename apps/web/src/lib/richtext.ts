/**
 * Plain text / Markdown with a little structure, as pieces to render:
 * - ```fenced blocks``` are code
 * - # / ## / ### headings, > blockquotes, - / * bullet lists, 1. ordered lists
 * - `backticks` inline code, **bold**, *italic*, [label](url), bare URLs, #hashtags
 * - Plus strict HTML sanitizer for Quill rich editor output.
 */
import { linkify, type TextPiece } from '#lib/linkify.js';

export type Inline = TextPiece & { code?: boolean; tag?: string; bold?: boolean; italic?: boolean };
export type RichPiece =
	| { kind: 'text'; pieces: Inline[] }
	| { kind: 'code'; code: string }
	| { kind: 'heading'; level: 1 | 2 | 3; pieces: Inline[] }
	| { kind: 'quote'; pieces: Inline[] }
	| { kind: 'list'; ordered: boolean; items: Inline[][] };

function styleInline(text: string): Inline[] {
	const out: Inline[] = [];
	const re = /\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)|\*\*([^*\n]+)\*\*|\*([^*\n]+)\*/g;
	let at = 0;
	for (const m of text.matchAll(re)) {
		const start = m.index ?? 0;
		if (start > at) {
			for (const piece of linkify(text.slice(at, start))) {
				out.push(...(piece.href ? [piece] : hashtags(piece.text)));
			}
		}
		if (m[1] !== undefined && m[2] !== undefined) {
			out.push({ text: m[1], href: m[2] });
		} else if (m[3] !== undefined) {
			out.push({ text: m[3], bold: true });
		} else if (m[4] !== undefined) {
			out.push({ text: m[4], italic: true });
		}
		at = start + m[0].length;
	}
	if (at < text.length) {
		for (const piece of linkify(text.slice(at))) {
			out.push(...(piece.href ? [piece] : hashtags(piece.text)));
		}
	}
	return out;
}

function inline(text: string): Inline[] {
	const out: Inline[] = [];
	const parts = text.split(/(`[^`\n]+`)/);
	for (const p of parts) {
		if (!p) continue;
		if (p.length > 2 && p.startsWith('`') && p.endsWith('`')) out.push({ text: p.slice(1, -1), code: true });
		else out.push(...styleInline(p));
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

function parseMarkdownBlocks(chunk: string): RichPiece[] {
	const out: RichPiece[] = [];
	const lines = chunk.split('\n');
	let textBuf: string[] = [];
	let listBuf: { ordered: boolean; items: Inline[][] } | null = null;
	let quoteBuf: string[] = [];

	const flushText = () => {
		if (!textBuf.length) return;
		const joined = textBuf.join('\n').replace(/^\n+|\n+$/g, '');
		if (joined) out.push({ kind: 'text', pieces: inline(joined) });
		textBuf = [];
	};
	const flushList = () => {
		if (!listBuf) return;
		out.push({ kind: 'list', ordered: listBuf.ordered, items: listBuf.items });
		listBuf = null;
	};
	const flushQuote = () => {
		if (!quoteBuf.length) return;
		out.push({ kind: 'quote', pieces: inline(quoteBuf.join('\n')) });
		quoteBuf = [];
	};

	for (const line of lines) {
		const hMatch = line.match(/^(#{1,3})\s+(.+)$/);
		if (hMatch) {
			flushText();
			flushList();
			flushQuote();
			out.push({ kind: 'heading', level: hMatch[1].length as 1 | 2 | 3, pieces: inline(hMatch[2]) });
			continue;
		}
		const qMatch = line.match(/^>\s?(.*)$/);
		if (qMatch) {
			flushText();
			flushList();
			quoteBuf.push(qMatch[1]);
			continue;
		}
		flushQuote();

		const ulMatch = line.match(/^[-*]\s+(.+)$/);
		if (ulMatch) {
			flushText();
			if (!listBuf || listBuf.ordered) {
				flushList();
				listBuf = { ordered: false, items: [] };
			}
			listBuf.items.push(inline(ulMatch[1]));
			continue;
		}
		const olMatch = line.match(/^\d+\.\s+(.+)$/);
		if (olMatch) {
			flushText();
			if (!listBuf || !listBuf.ordered) {
				flushList();
				listBuf = { ordered: true, items: [] };
			}
			listBuf.items.push(inline(olMatch[1]));
			continue;
		}
		flushList();
		textBuf.push(line);
	}
	flushQuote();
	flushList();
	flushText();
	return out;
}

export function richText(text: string): RichPiece[] {
	const out: RichPiece[] = [];
	const re = /```[^\n`]*\n?([\s\S]*?)```/g;
	let at = 0;
	for (const m of text.matchAll(re)) {
		const start = m.index ?? 0;
		if (start > at) out.push(...parseMarkdownBlocks(text.slice(at, start).replace(/\n$/, '')));
		out.push({ kind: 'code', code: m[1].replace(/\n$/, '') });
		at = start + m[0].length;
		if (text[at] === '\n') at += 1;
	}
	if (at < text.length) out.push(...parseMarkdownBlocks(text.slice(at)));
	return out;
}

const HTML_BLOCK_RE = /^\s*<(p|ol|ul|div|h[1-6]|blockquote|pre)\b/i;
const ALLOWED_TAGS = new Set([
	'p',
	'br',
	'strong',
	'b',
	'em',
	'i',
	'u',
	'ol',
	'ul',
	'li',
	'a',
	'h1',
	'h2',
	'h3',
	'blockquote',
	'pre',
	'code'
]);
const SELF_CLOSING = new Set(['br']);

// Non-breaking spaces, as entities or the character: text pasted into the
// editor (from Facebook, for one) has one between every word, which keeps a
// paragraph on one line, broken only at hyphens ("TR-" / "123"). The API
// stores ordinary spaces now; this covers anything older.
const NBSP_RE = /&nbsp;|&#160;|&#x0*a0;|\u00a0/gi;

const ENTITIES: Record<string, string> = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: ' ' };

/**
 * The words of rich or plain text, for titles, descriptions and previews:
 * tags dropped, entities decoded (&amp; → &), spaces collapsed. Svelte
 * escapes it again where it is shown.
 */
export function plainText(text: string): string {
	return text
		.replace(/<[^>]+>/g, ' ')
		.replace(/&(#x[0-9a-f]+|#[0-9]+|[a-z]+);/gi, (whole, code: string) => {
			if (code[0] !== '#') return ENTITIES[code.toLowerCase()] ?? whole;
			const n = code[1].toLowerCase() === 'x' ? parseInt(code.slice(2), 16) : parseInt(code.slice(1), 10);
			return n === 0xa0 ? ' ' : n > 0 && n <= 0x10ffff ? String.fromCodePoint(n) : whole;
		})
		.replace(/\s+/g, ' ')
		.trim();
}

/** True when text is HTML from the Quill rich editor (as opposed to plain text). */
export function isRichHtml(text: string): boolean {
	return HTML_BLOCK_RE.test(text);
}

/**
 * Auto-link bare http(s) URLs and #hashtags in text nodes of already-sanitized
 * HTML (skipping text inside <a>, <code>, or <pre>).
 */
function linkifyHtml(html: string): string {
	let anchorDepth = 0;
	let codeDepth = 0;
	return html.replace(/(<[^>]+>)|([^<]+)/g, (match, tag: string | undefined, text: string | undefined) => {
		if (tag) {
			const m = tag.match(/^<\/?([a-zA-Z][a-zA-Z0-9]*)/);
			const name = m?.[1]?.toLowerCase() ?? '';
			const closing = tag.startsWith('</');
			if (name === 'a') anchorDepth = Math.max(0, anchorDepth + (closing ? -1 : 1));
			else if (name === 'code' || name === 'pre') codeDepth = Math.max(0, codeDepth + (closing ? -1 : 1));
			return tag;
		}
		if (!text || anchorDepth > 0 || codeDepth > 0) return match;
		let out = '';
		for (const piece of linkify(text)) {
			if (piece.href) {
				const safeHref = piece.href.replace(/"/g, '&quot;');
				out += `<a href="${safeHref}" target="_blank" rel="noopener noreferrer nofollow ugc" class="break-all underline">${piece.text}</a>`;
			} else {
				for (const hp of hashtags(piece.text)) {
					if (hp.tag) {
						out += `<a href="/tags/${encodeURIComponent(hp.tag)}" class="text-primary font-medium no-underline hover:underline">${hp.text}</a>`;
					} else {
						out += hp.text;
					}
				}
			}
		}
		return out;
	});
}

/**
 * Strict allowlist sanitizer for Quill HTML output (works in SSR and browser):
 * keeps only safe formatting, headings, lists, quotes, code, and http(s) links,
 * and auto-links bare URLs and #hashtags in text nodes.
 */
export function sanitizeRichHtml(html: string, autoLink = true): string {
	const clean = html.replace(NBSP_RE, ' ').replace(/<\/?([a-zA-Z][a-zA-Z0-9]*)\b([^>]*)>/g, (full, rawTag: string, attrs: string) => {
		const tag = rawTag.toLowerCase();
		if (!ALLOWED_TAGS.has(tag)) return '';
		if (full.startsWith('</')) return SELF_CLOSING.has(tag) ? '' : `</${tag}>`;
		if (tag === 'a') {
			const m = attrs.match(/\bhref\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))/i);
			const href = (m?.[1] ?? m?.[2] ?? m?.[3] ?? '').trim();
			if (/^https?:\/\//i.test(href)) {
				const safeHref = href.replace(/"/g, '&quot;');
				return `<a href="${safeHref}" target="_blank" rel="noopener noreferrer nofollow ugc" class="break-all underline">`;
			}
			return '<a>';
		}
		return `<${tag}>`;
	});
	// Quill writes a code block as <pre>\ncode\n</pre>: the last newline would
	// show as an empty line at the bottom of the block.
	const tidy = clean.replace(/\n?<\/pre>/g, '</pre>');
	return autoLink ? linkifyHtml(tidy) : tidy;
}
