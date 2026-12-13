/**
 * Suggestions while writing a #tag: in every textarea (the word after "#"
 * before the caret) and in inputs marked `data-tags` (the word being typed,
 * no "#" needed). The tags people already use come first, so one spelling
 * wins. Arrow keys move, Enter or Tab picks, Escape closes; picking puts
 * "#label " in place and fires `input`, so bound values and drafts follow.
 * A textarea marked `data-no-tags` gets none.
 */
type Use = { name: string; label: string; uses: number };
type Field = HTMLTextAreaElement | HTMLInputElement;

const IN_TEXT = /(?:^|[^\p{L}\p{N}_&/#])#([\p{L}\p{N}][\p{L}\p{N}_-]{0,39})$/u;
const IN_LIST = /(?:^|[\s,])#?([\p{L}\p{N}][\p{L}\p{N}_-]{0,39})$/u;

const isField = (t: EventTarget | null): t is Field =>
	(t instanceof HTMLTextAreaElement && !t.hasAttribute('data-no-tags')) || (t instanceof HTMLInputElement && t.hasAttribute('data-tags'));

/** The word being written at the caret: where it starts and what it is. */
function wordAt(el: Field): { start: number; word: string } | null {
	const caret = el.selectionStart;
	if (caret === null || caret !== el.selectionEnd) return null;
	const m = (el instanceof HTMLTextAreaElement ? IN_TEXT : IN_LIST).exec(el.value.slice(0, caret));
	if (!m) return null;
	return { start: caret - m[1].length, word: m[1] };
}

/** Where the caret is on screen (a hidden copy of the textarea measures it). */
function caretPoint(el: Field, at: number): { x: number; y: number } {
	const r = el.getBoundingClientRect();
	if (el instanceof HTMLInputElement) return { x: r.left + 8, y: r.bottom };
	const cs = getComputedStyle(el);
	const mirror = document.createElement('div');
	for (const p of ['boxSizing', 'width', 'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft', 'borderTopWidth', 'borderRightWidth', 'borderBottomWidth', 'borderLeftWidth', 'fontFamily', 'fontSize', 'fontWeight', 'lineHeight', 'letterSpacing', 'wordSpacing', 'tabSize'] as const) {
		mirror.style[p] = cs[p];
	}
	Object.assign(mirror.style, { position: 'absolute', visibility: 'hidden', top: '0', left: '-9999px', whiteSpace: 'pre-wrap', overflowWrap: 'break-word' });
	mirror.textContent = el.value.slice(0, at);
	const mark = document.createElement('span');
	mark.textContent = '​';
	mirror.appendChild(mark);
	document.body.appendChild(mirror);
	const lineHeight = parseFloat(cs.lineHeight) || parseFloat(cs.fontSize) * 1.4;
	const point = { x: r.left + mark.offsetLeft - el.scrollLeft, y: r.top + mark.offsetTop - el.scrollTop + lineHeight };
	mirror.remove();
	return { x: point.x, y: Math.min(point.y, r.bottom) };
}

/** Starts it for the whole page; returns the function that stops it. */
export function tagSuggestions(): () => void {
	let field: Field | null = null;
	let word: { start: number; word: string } | null = null;
	let tags: Use[] = [];
	let active = 0;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let asked = 0;
	const cache = new Map<string, Use[]>();

	const box = document.createElement('ul');
	box.id = 'tag-suggestions';
	box.setAttribute('role', 'listbox');
	box.setAttribute('aria-label', 'Tags');
	box.className = 'bg-popover text-popover-foreground absolute z-[100] max-h-64 min-w-48 max-w-72 overflow-y-auto rounded-md border p-1 text-base shadow-lg';
	box.hidden = true;

	function close() {
		clearTimeout(timer);
		box.hidden = true;
		tags = [];
		word = null;
		if (field) {
			field.removeAttribute('aria-activedescendant');
			field.setAttribute('aria-expanded', 'false');
		}
	}

	function render() {
		if (!field || !word || !tags.length) return close();
		box.replaceChildren(
			...tags.map((t, i) => {
				const li = document.createElement('li');
				li.id = `tag-suggestion-${i}`;
				li.setAttribute('role', 'option');
				li.setAttribute('aria-selected', String(i === active));
				li.className = `flex cursor-pointer items-center justify-between gap-4 rounded-sm px-2 py-1.5 ${i === active ? 'bg-accent text-accent-foreground' : ''}`;
				const name = document.createElement('span');
				name.className = 'truncate font-medium';
				name.textContent = `#${t.label}`;
				const uses = document.createElement('span');
				uses.className = 'text-muted-foreground text-sm tabular-nums';
				uses.textContent = String(t.uses);
				li.appendChild(name);
				li.appendChild(uses);
				// mousedown, not click: the field keeps the focus (and its dialog stays open)
				li.addEventListener('mousedown', (e) => {
					e.preventDefault();
					pick(i);
				});
				return li;
			})
		);
		// Inside a dialog it goes in the dialog, so clicking it is not "outside".
		const home = field.closest('[role="dialog"]') ?? document.body;
		if (box.parentElement !== home) home.appendChild(box);
		box.hidden = false;
		const p = caretPoint(field, word.start);
		const parent = box.offsetParent;
		const base = parent && parent !== document.body ? parent.getBoundingClientRect() : { left: -window.scrollX, top: -window.scrollY };
		const scroll = parent && parent !== document.body ? { x: parent.scrollLeft, y: parent.scrollTop } : { x: 0, y: 0 };
		const x = Math.max(8, Math.min(p.x, window.innerWidth - box.offsetWidth - 8));
		box.style.left = `${x - base.left + scroll.x}px`;
		box.style.top = `${p.y + 4 - base.top + scroll.y}px`;
		field.setAttribute('aria-controls', box.id);
		field.setAttribute('aria-expanded', 'true');
		field.setAttribute('aria-activedescendant', `tag-suggestion-${active}`);
	}

	function pick(i: number) {
		const t = tags[i];
		if (!field || !word || !t) return;
		const el = field;
		const caret = el.selectionStart ?? word.start + word.word.length;
		const after = el.value.slice(caret);
		const insert = t.label + (/^\s/.test(after) ? '' : ' ');
		el.setRangeText(insert, word.start, caret, 'end');
		close();
		el.dispatchEvent(new Event('input', { bubbles: true }));
	}

	async function suggest(el: Field, w: { start: number; word: string }) {
		const q = w.word.toLowerCase();
		const n = ++asked;
		let found = cache.get(q);
		if (!found) {
			try {
				const res = await fetch(`/tag-suggestions?${new URLSearchParams({ q })}`);
				found = res.ok ? ((await res.json()) as { tags: Use[] }).tags : [];
			} catch {
				found = [];
			}
			cache.set(q, found);
		}
		if (n !== asked || field !== el) return; // typed on meanwhile
		// What is already written in full needs no suggestion.
		tags = found.filter((t) => t.name !== q || found.length > 1);
		active = 0;
		render();
	}

	const onInput = (e: Event) => {
		const el = e.target;
		if (!isField(el)) return;
		field = el;
		el.setAttribute('aria-autocomplete', 'list');
		const w = wordAt(el);
		clearTimeout(timer);
		if (!w) return close();
		word = w;
		timer = setTimeout(() => suggest(el, w), 150);
	};

	const onKey = (e: KeyboardEvent) => {
		if (box.hidden || e.target !== field || !tags.length || e.isComposing) return;
		if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
			e.preventDefault();
			active = (active + (e.key === 'ArrowDown' ? 1 : tags.length - 1)) % tags.length;
			render();
		} else if (e.key === 'Enter' || e.key === 'Tab') {
			e.preventDefault();
			e.stopPropagation();
			pick(active);
		} else if (e.key === 'Escape') {
			// closes the list only (not the dialog around it)
			e.preventDefault();
			e.stopPropagation();
			close();
		}
	};

	const onBlur = (e: FocusEvent) => {
		if (e.target === field) close();
	};
	const onMove = () => {
		if (!box.hidden) close();
	};

	document.addEventListener('input', onInput, true);
	document.addEventListener('keydown', onKey, true);
	document.addEventListener('focusout', onBlur, true);
	window.addEventListener('resize', onMove);
	return () => {
		close();
		box.remove();
		document.removeEventListener('input', onInput, true);
		document.removeEventListener('keydown', onKey, true);
		document.removeEventListener('focusout', onBlur, true);
		window.removeEventListener('resize', onMove);
	};
}
