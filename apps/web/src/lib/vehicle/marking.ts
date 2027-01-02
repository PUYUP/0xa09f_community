/**
 * Marking on the drawing with a finger or the mouse: while a mark is chosen,
 * a tap puts its letter there, a stroke goes along a seam or around an area.
 * Two fingers move and zoom the picture. Listens in front of Excalidraw (on
 * the element around it), so that its own tools stay as they are; with no
 * mark chosen, everything goes to them.
 */
import type { Skeleton } from '#lib/drawing/electronics.js';
import { markElements, noteElements, simpler } from './body-map.js';
import { BODY_MARKS, type MarkKind } from './marks.js';

type Pt = [number, number];
export type Armed = MarkKind | 'note' | '';
export type View = { scrollX: number; scrollY: number; zoom: number; left: number; top: number };
export type Marking = { arm: (what: Armed) => void; write: (text: string) => void; destroy: () => void };

/** Less far than this (in pixels of the screen) is a tap. */
const TAP = 9;
const clamp = (n: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, n));

export function startMarking(
	el: HTMLElement,
	on: {
		view: () => View;
		/** move and zoom the picture */
		look: (v: Omit<View, 'left' | 'top'>) => void;
		add: (elements: Skeleton[]) => void;
		/** how big one pixel of the outline is here */
		unit: () => number;
		/** a note was to be placed, but nothing is written yet */
		wordless: () => void;
	}
): Marking {
	let armed: Armed = '';
	let words = '';
	const fingers = new Map<number, Pt>();
	let stroke: Pt[] | null = null; // in pixels of the screen
	let pinch: { far: number; zoom: number; x: number; y: number } | null = null;

	const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
	svg.setAttribute('style', 'position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:5');
	svg.setAttribute('aria-hidden', 'true');
	const trail = document.createElementNS('http://www.w3.org/2000/svg', 'polyline');
	trail.setAttribute('fill', 'none');
	trail.setAttribute('stroke-width', '3');
	trail.setAttribute('stroke-linejoin', 'round');
	svg.appendChild(trail);
	el.appendChild(svg);
	const show = () => {
		const box = el.getBoundingClientRect();
		trail.setAttribute('points', (stroke ?? []).map(([x, y]) => `${x - box.left},${y - box.top}`).join(' '));
	};
	const scene = ([x, y]: Pt): Pt => {
		const v = on.view();
		return [(x - v.left) / v.zoom - v.scrollX, (y - v.top) / v.zoom - v.scrollY];
	};
	const two = () => {
		const [a, b] = [...fingers.values()];
		return { far: Math.max(1, Math.hypot(a[0] - b[0], a[1] - b[1])), mid: [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2] as Pt };
	};
	const ours = (e: Event) => armed !== '' && e.target instanceof HTMLCanvasElement;
	const take = (e: Event) => {
		e.stopPropagation();
		if (e.cancelable) e.preventDefault();
	};

	function down(e: PointerEvent) {
		if (!ours(e) || (e.pointerType === 'mouse' && e.button !== 0)) return;
		take(e);
		// What had the keys (the note's box) lets go of them, and the phone's keyboard closes.
		if (document.activeElement instanceof HTMLElement && document.activeElement !== document.body) document.activeElement.blur();
		fingers.set(e.pointerId, [e.clientX, e.clientY]);
		try {
			el.setPointerCapture(e.pointerId);
		} catch {
			// gone already
		}
		if (fingers.size === 1) stroke = [[e.clientX, e.clientY]];
		else if (fingers.size === 2) {
			stroke = null;
			const t = two();
			const [x, y] = scene(t.mid);
			pinch = { far: t.far, zoom: on.view().zoom, x, y };
		}
		show();
	}
	function move(e: PointerEvent) {
		if (!fingers.has(e.pointerId)) return;
		take(e);
		fingers.set(e.pointerId, [e.clientX, e.clientY]);
		if (pinch && fingers.size === 2) {
			const t = two(), v = on.view();
			const zoom = clamp((pinch.zoom * t.far) / pinch.far, 0.1, 10);
			on.look({ zoom, scrollX: (t.mid[0] - v.left) / zoom - pinch.x, scrollY: (t.mid[1] - v.top) / zoom - pinch.y });
		} else if (stroke) {
			for (const p of e.getCoalescedEvents?.() ?? []) stroke.push([p.clientX, p.clientY]);
			stroke.push([e.clientX, e.clientY]);
			show();
		}
	}
	function up(e: PointerEvent) {
		if (!fingers.delete(e.pointerId)) return;
		take(e);
		const done = stroke;
		stroke = null;
		show();
		// The finger left after two does not draw.
		if (!fingers.size) pinch = null;
		if (!done || e.type !== 'pointerup' || !armed) return;
		const group = `mark-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
		if (armed === 'note') {
			if (words) on.add(noteElements(words, scene(done[0]), on.unit(), group));
			else on.wordless();
			return;
		}
		const spot = done.every(([x, y]) => Math.hypot(x - done[0][0], y - done[0][1]) < TAP);
		on.add(markElements(armed, (spot ? [done[0]] : simpler(done, 2)).map(scene), on.unit(), group));
	}
	// A touch also comes as these: a double tap would write text, a long one opens a menu.
	const quiet = (e: Event) => ours(e) && take(e);
	const listen: [string, (e: never) => void][] = [
		['pointerdown', down],
		['pointermove', move],
		['pointerup', up],
		['pointercancel', up],
		...['touchstart', 'touchmove', 'touchend', 'mousedown', 'click', 'dblclick', 'contextmenu'].map((t): [string, (e: never) => void] => [t, quiet])
	];
	for (const [type, f] of listen) el.addEventListener(type, f as EventListener, { capture: true, passive: false });

	return {
		arm(what) {
			armed = what;
			trail.setAttribute('stroke', BODY_MARKS.find((m) => m.value === what)?.color ?? '#1e1e1e');
			el.toggleAttribute('data-marking', what !== '');
		},
		write: (text) => (words = text.trim()),
		destroy() {
			for (const [type, f] of listen) el.removeEventListener(type, f as EventListener, { capture: true });
			svg.remove();
		}
	};
}
