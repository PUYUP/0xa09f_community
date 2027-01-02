<!--
  Simple Quill rich text editor with Markdown shortcuts:
  - Toolbar: bold, italic, underline, ordered list, bullet list, inline code,
    code block (monospace, keeps indentation; Tab indents inside it)
  - Markdown shortcuts: # / ## / ### headings, - / * bullet list,
    1. ordered list, > quote, ``` code block, **bold**, *italic*, `code`
  Syncs semantic HTML into a hidden input for form submission, and loads
  Quill dynamically on mount so SSR (Cloudflare Workers) stays clean.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import type Quill from 'quill';
	import { isRichHtml, sanitizeRichHtml } from '#lib/richtext.js';

	let {
		id = 'quill-editor',
		name = 'body',
		value = $bindable(''),
		placeholder = '',
		maxlength = 20000,
		required = false,
		minHeight = '6.5rem'
	}: {
		id?: string;
		name?: string;
		value?: string;
		placeholder?: string;
		maxlength?: number;
		required?: boolean;
		minHeight?: string;
	} = $props();

	let host: HTMLDivElement | undefined = $state();
	let quill: Quill | undefined = $state();
	let lastEmitted = '';
	let mounted = false;
	// Nothing is cut off: near the limit its length is said, and past it the server says no.
	const size = $derived(value.length > maxlength * 0.9 ? [...value].length : 0);

	function setEditorContent(next: string) {
		if (!quill) return;
		if (!next) {
			quill.setContents([] as never, 'silent');
			lastEmitted = '';
			return;
		}
		if (isRichHtml(next)) {
			quill.clipboard.dangerouslyPasteHTML(sanitizeRichHtml(next, false), 'silent');
		} else {
			quill.setText(next, 'silent');
		}
		keepLineAfterCode(quill);
		lastEmitted = next;
	}

	/**
	 * Quill gives no way out of a code block that is the last line (only three
	 * Enters), so there is always a plain line after one: click it, or press
	 * the down arrow, to write below the code.
	 */
	function keepLineAfterCode(q: Quill) {
		const lines = q.getLines();
		const last = lines[lines.length - 1];
		if (!last || !last.formats()['code-block']) return;
		const sel = q.getSelection();
		const len = q.getLength();
		q.insertText(len - 1, '\n', 'silent');
		q.formatLine(len, 1, 'code-block', false, 'silent');
		if (sel) q.setSelection(sel, 'silent');
	}

	export function focus() {
		quill?.focus();
	}

	export function reset(next = '') {
		value = next;
		setEditorContent(next);
	}

	function applyMarkdownShortcuts(q: Quill): boolean {
		const sel = q.getSelection();
		if (!sel || sel.length !== 0) return false;
		const [, offset] = q.getLine(sel.index);
		if (offset <= 0) return false;
		const lineStart = sel.index - offset;
		const before = q.getText(lineStart, offset);

		const blockRules: [RegExp, (m: RegExpMatchArray) => void][] = [
			[/^(#{1,3}) $/, (m) => q.formatLine(lineStart, 1, 'header', m[1].length, 'user')],
			[/^[-*] $/, () => q.formatLine(lineStart, 1, 'list', 'bullet', 'user')],
			[/^1\. $/, () => q.formatLine(lineStart, 1, 'list', 'ordered', 'user')],
			[/^> $/, () => q.formatLine(lineStart, 1, 'blockquote', true, 'user')],
			[/^``` $/, () => q.formatLine(lineStart, 1, 'code-block', true, 'user')]
		];
		for (const [re, apply] of blockRules) {
			const m = before.match(re);
			if (m) {
				q.deleteText(lineStart, offset, 'silent');
				apply(m);
				q.setSelection(lineStart, 0, 'silent');
				return true;
			}
		}

		const boldMatch = before.match(/\*\*([^*\n]+)\*\*$/);
		if (boldMatch) {
			const start = lineStart + before.length - boldMatch[0].length;
			q.deleteText(start, boldMatch[0].length, 'silent');
			q.insertText(start, boldMatch[1], 'bold', true, 'user');
			q.setSelection(start + boldMatch[1].length, 0, 'silent');
			q.format('bold', false, 'silent');
			return true;
		}

		const italicMatch = before.match(/(^|[^*])\*([^*\n]+)\*$/);
		if (italicMatch) {
			const matchLen = italicMatch[0].length - italicMatch[1].length;
			const start = lineStart + before.length - matchLen;
			q.deleteText(start, matchLen, 'silent');
			q.insertText(start, italicMatch[2], 'italic', true, 'user');
			q.setSelection(start + italicMatch[2].length, 0, 'silent');
			q.format('italic', false, 'silent');
			return true;
		}

		const codeMatch = before.match(/`([^`\n]+)`$/);
		if (codeMatch) {
			const start = lineStart + before.length - codeMatch[0].length;
			q.deleteText(start, codeMatch[0].length, 'silent');
			q.insertText(start, codeMatch[1], 'code', true, 'user');
			q.setSelection(start + codeMatch[1].length, 0, 'silent');
			q.format('code', false, 'silent');
			return true;
		}

		return false;
	}

	onMount(() => {
		let destroyed = false;
		const form = host?.closest('form');
		const onFormReset = () => {
			queueMicrotask(() => {
				if (!value) setEditorContent('');
			});
		};
		form?.addEventListener('reset', onFormReset);
		(async () => {
			const [{ default: QuillCtor }] = await Promise.all([import('quill'), import('quill/dist/quill.snow.css')]);
			if (destroyed || !host) return;
			// The two code buttons look alike in the snow theme: the code block
			// gets a framed icon (lucide square-code), so the pair reads apart.
			const icons = QuillCtor.import('ui/icons') as Record<string, string>;
			icons['code-block'] =
				'<svg viewBox="0 0 24 24"><rect class="ql-stroke" x="3" y="3" width="18" height="18" rx="2" fill="none" stroke-width="2"/><path class="ql-stroke" d="m10 9-3 3 3 3M14 15l3-3-3-3" fill="none" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>';
			const q = new QuillCtor(host, {
				theme: 'snow',
				placeholder,
				formats: ['bold', 'italic', 'underline', 'list', 'header', 'blockquote', 'code-block', 'code', 'link'],
				modules: {
					keyboard: {
						bindings: {
							// Backspace at the start of a code block makes it plain text
							// first, as in most editors; Quill would merge the code into
							// the line above, or do nothing in an empty first line.
							'code block to text': {
								key: 'Backspace',
								collapsed: true,
								format: ['code-block'],
								offset: 0,
								handler(range: { index: number }, context: { line: { prev: { formats(): Record<string, unknown> } | null } }) {
									if (context.line.prev?.formats()['code-block']) return true; // inside the block: join lines as usual
									q.formatLine(range.index, 1, 'code-block', false, 'user');
									return false;
								}
							}
						}
					},
					toolbar: [['bold', 'italic', 'underline'], [{ list: 'ordered' }, { list: 'bullet' }], ['code', 'code-block']]
				}
			});
			const tips: Record<string, string> = {
				'.ql-bold': 'Bold',
				'.ql-italic': 'Italic',
				'.ql-underline': 'Underline',
				'.ql-list[value="ordered"]': 'Numbered list',
				'.ql-list[value="bullet"]': 'Bullet list',
				'.ql-code': 'Inline code',
				'.ql-code-block': 'Code block'
			};
			const bar = (q.getModule('toolbar') as { container?: HTMLElement } | undefined)?.container;
			for (const [sel, tip] of Object.entries(tips)) {
				const b = bar?.querySelector(sel);
				b?.setAttribute('title', tip);
				b?.setAttribute('aria-label', tip);
			}
			quill = q;
			mounted = true;
			if (value) setEditorContent(value);
			q.on('text-change', (_delta, _oldDelta, source) => {
				if (source === 'user') applyMarkdownShortcuts(q);
				keepLineAfterCode(q);
				const text = q.getText().trim();
				// The plain line kept after a code block is not content.
				const html = q.getSemanticHTML().replace(/(<p>(<br\s*\/?>)?<\/p>)+$/, '');
				const hasList = /<li[\s>]/i.test(html);
				const next = !text && !hasList ? '' : html;
				lastEmitted = next;
				value = next;
			});
		})();
		return () => {
			destroyed = true;
			form?.removeEventListener('reset', onFormReset);
			quill = undefined;
		};
	});

	$effect(() => {
		const v = value;
		if (!mounted || !quill || v === lastEmitted) return;
		setEditorContent(v);
	});
</script>

<div class="quill-wrap bg-background rounded-md border border-input focus-within:ring-3 focus-within:ring-ring/50" style={`--quill-min-h: ${minHeight};`}>
	<div bind:this={host}></div>
	<input type="hidden" {id} {name} {value} {required} />
</div>
<div role="status">
	{#if size > maxlength}
		<p class="text-destructive pt-1 text-sm">{(size - maxlength).toLocaleString('en-US')} characters too long: shorten it, or it cannot be saved.</p>
	{:else if size > maxlength * 0.9}
		<p class="text-muted-foreground pt-1 text-sm">{size.toLocaleString('en-US')} of {maxlength.toLocaleString('en-US')} characters, formatting included.</p>
	{/if}
</div>

<style>
	.quill-wrap :global(.ql-toolbar.ql-snow) {
		border: 0;
		border-bottom: 1px solid var(--border);
		padding: 0.375rem 0.5rem;
		font-family: inherit;
	}
	.quill-wrap :global(.ql-container.ql-snow) {
		border: 0;
		font-family: inherit;
		font-size: 1rem;
		line-height: 1.5;
	}
	.quill-wrap :global(.ql-editor) {
		min-height: var(--quill-min-h, 6.5rem);
		padding: 0.625rem 0.75rem;
		color: var(--foreground);
	}
	.quill-wrap :global(.ql-editor.ql-blank::before) {
		color: var(--muted-foreground);
		font-style: normal;
		left: 0.75rem;
		right: 0.75rem;
	}
	.quill-wrap :global(.ql-editor blockquote) {
		border-left: 2px solid var(--border);
		padding-left: 0.75rem;
		color: var(--muted-foreground);
	}
	.quill-wrap :global(.ql-editor code),
	.quill-wrap :global(.ql-editor .ql-code-block-container) {
		background-color: var(--muted);
		color: var(--foreground);
		border-radius: 0.25rem;
	}
	.quill-wrap :global(.ql-editor .ql-code-block-container) {
		border: 1px solid var(--border);
		border-radius: 0.375rem;
		padding: 0.5rem 0.75rem;
		margin: 0.25rem 0;
		font-family: var(--font-mono, ui-monospace, monospace);
		font-size: 0.875rem;
		line-height: 1.5;
		tab-size: 4;
		overflow-x: auto;
	}
	.quill-wrap :global(.ql-editor .ql-code-block) {
		white-space: pre;
	}
	.quill-wrap :global(.ql-snow .ql-stroke) {
		stroke: var(--foreground);
	}
	.quill-wrap :global(.ql-snow .ql-fill) {
		fill: var(--foreground);
	}
	.quill-wrap :global(.ql-snow button:hover .ql-stroke),
	.quill-wrap :global(.ql-snow button.ql-active .ql-stroke) {
		stroke: var(--primary);
	}
	.quill-wrap :global(.ql-snow button:hover .ql-fill),
	.quill-wrap :global(.ql-snow button.ql-active .ql-fill) {
		fill: var(--primary);
	}
	.quill-wrap :global(.ql-snow button.ql-active) {
		background: var(--muted);
		border-radius: 0.25rem;
	}
</style>
