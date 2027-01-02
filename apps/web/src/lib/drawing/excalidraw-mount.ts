/**
 * The drawing editor itself: Excalidraw (React) mounted into an element of a
 * Svelte page. Loaded only in the browser, when a drawing is opened (it is
 * large): see drawing-editor.svelte. Nothing here runs on the server.
 */
import { createElement } from 'react';
import { createRoot } from 'react-dom/client';
import { CaptureUpdateAction, Excalidraw, convertToExcalidrawElements, exportToBlob, serializeAsJSON } from '@excalidraw/excalidraw';
import '@excalidraw/excalidraw/index.css';
import type { Field } from '#lib/fields.js';
import { legendElements, outlineMap, VEHICLE_SYMBOLS, type OutlineKind } from '#lib/vehicle/body-map.js';
import { marksText } from '#lib/vehicle/marks.js';
import { startMarking, type Armed } from '#lib/vehicle/marking.js';
import { ELECTRONICS, SYMBOL_STYLE, type Skeleton } from './electronics.js';

/** Skeletons as elements. Texts get some room: they may be measured before their font has come, and would be cut off. */
function made(elements: Skeleton[]) {
	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	return convertToExcalidrawElements(elements as any).map((e) => {
		if (e.type !== 'text') return e;
		const room = e.fontSize * (0.2 + 0.06 * e.text.length);
		return { ...e, width: e.width + room, x: e.textAlign === 'center' ? e.x - room / 2 : e.x };
	});
}

/** The symbols for this field of work, as Excalidraw library items (in the Library panel); each one a group, so it moves as one. */
function library(field: Field) {
	const fits = [...VEHICLE_SYMBOLS, ...ELECTRONICS].filter((s) => field === 'both' || s.field === 'both' || s.field === field);
	return fits.map((s) => ({
		id: `a09f-${s.id}`,
		status: 'published' as const,
		created: 0,
		name: s.name,
		elements: made(s.elements.map((e) => ({ ...SYMBOL_STYLE, ...e, groupIds: [`a09f-${s.id}`] })))
	}));
}

// One's own library items (Personal Library: anything selected and added to
// it) stay in this browser between drawings.
const MINE = 'a09f:drawing-library';
// eslint-disable-next-line @typescript-eslint/no-explicit-any
function myLibrary(): any[] {
	try {
		const items = JSON.parse(localStorage.getItem(MINE) ?? '[]');
		return Array.isArray(items) ? items : [];
	} catch {
		return [];
	}
}
// eslint-disable-next-line @typescript-eslint/no-explicit-any
function keepMyLibrary(items: readonly any[]) {
	try {
		localStorage.setItem(MINE, JSON.stringify(items.filter((it) => !String(it.id).startsWith('a09f-'))));
	} catch {
		// full or refused: they stay for this drawing only
	}
}

/** What a drawing starts from: its saved scene (editing it again), a picture to draw on, a vehicle's outline, or nothing. */
export type DrawingStart = { scene?: string; image?: { dataURL: string; mimeType: string; width: number; height: number }; outline?: OutlineKind };
/** `marks`: what was marked on a vehicle, in words ("Rust (R) 4, dent (D) 1"); empty when nothing was. */
export type DrawingResult = { png: Blob; scene: Blob; marks: string };
export type DrawingHandle = {
	result: () => Promise<DrawingResult | null>;
	changed: () => boolean;
	/** a mark to put where one taps, a note, or '' for the editor's own tools */
	arm: (what: Armed) => void;
	/** what the note says */
	write: (text: string) => void;
	undo: () => void;
	destroy: () => void;
};
export type DrawingOptions = {
	theme: 'light' | 'dark';
	/** whose symbols the library offers */
	field: Field;
	/** the marks on the drawing, when they change: their kinds, one each */
	onmarks?: (kinds: string[]) => void;
	/** another tool was chosen in the editor: the mark is put down */
	ondisarm?: () => void;
	/** a note was to be placed, but it says nothing yet */
	onwordless?: () => void;
};

// The editor's API (Excalidraw's own types are not exported in a stable way).
type El = { id: string; version: number; type: string; isDeleted?: boolean; locked?: boolean; x: number; y: number; width: number; height: number; points?: readonly (readonly [number, number])[]; customData?: Record<string, unknown> };
type AppState = Record<string, unknown> & { scrollX: number; scrollY: number; zoom: { value: number }; width: number; height: number; offsetLeft: number; offsetTop: number; activeTool: { type: string } };
type Api = {
	getSceneElements: () => readonly El[];
	getSceneElementsIncludingDeleted: () => readonly El[];
	getAppState: () => AppState;
	getFiles: () => Record<string, unknown>;
	updateScene: (d: { elements?: readonly unknown[]; appState?: Record<string, unknown>; captureUpdate?: unknown }) => void;
	setActiveTool: (t: { type: string }) => void;
};

/** Largest side of the exported picture, in pixels: sharp on any screen, a sensible upload. */
const MAX_SIDE = 2400;
/** Shortest side: a photo must be at least 64 px each way, so a lone word or line gets more margin. */
const MIN_SIDE = 96;
const PADDING = 16;

type Shape = { x: number; y: number; width: number; height: number; points?: readonly (readonly [number, number])[] };
/** The smallest box around all of it. A line starts at its x and y, and may go left or up from there. */
function boundsOf(elements: readonly Shape[]) {
	let x1 = Infinity, y1 = Infinity, x2 = -Infinity, y2 = -Infinity;
	for (const e of elements)
		for (const [dx, dy] of e.points?.length ? e.points : [[0, 0], [e.width, e.height]]) {
			x1 = Math.min(x1, e.x + dx); x2 = Math.max(x2, e.x + dx);
			y1 = Math.min(y1, e.y + dy); y2 = Math.max(y2, e.y + dy);
		}
	return { x1, y1, x2, y2 };
}

/** Margin around the drawing so that its shorter side is at least MIN_SIDE. */
function paddingFor(elements: readonly Shape[]) {
	const { x1, y1, x2, y2 } = boundsOf(elements);
	const short = Math.min(x2 - x1, y2 - y1) + 2 * PADDING;
	return short >= MIN_SIDE || !Number.isFinite(short) ? PADDING : PADDING + Math.ceil((MIN_SIDE - short) / 2);
}

const markOf = (e: El) => String(e.customData?.a09f ?? '');
/** The marks on a vehicle: the kind of each. */
const marksOf = (elements: readonly El[]) => elements.filter((e) => !e.isDeleted && markOf(e).startsWith('mark-')).map((e) => markOf(e).slice(5));

export function mountDrawing(el: HTMLElement, start: DrawingStart, opts: DrawingOptions): DrawingHandle {
	let api: Api | null = null;
	// What was on it when it opened: a Cancel asks only if that changed.
	let opened = '';
	const content = () => (api?.getSceneElements() ?? []).map((e) => `${e.id}:${e.version}`).join();
	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	let initialData: any = { appState: { viewBackgroundColor: '#ffffff', currentItemStrokeColor: '#e03131', currentItemStrokeWidth: 2 }, scrollToContent: true };
	if (start.scene) {
		const saved = JSON.parse(start.scene);
		initialData = { elements: saved.elements ?? [], appState: { ...(saved.appState ?? {}), collaborators: undefined }, files: saved.files ?? {}, scrollToContent: true };
	} else if (start.image) {
		// The photo as a locked picture to draw on, red pen ready.
		const id = `photo-${Date.now().toString(36)}`;
		const scale = Math.min(1, 1600 / Math.max(start.image.width, start.image.height));
		const elements = convertToExcalidrawElements([
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			{ type: 'image', fileId: id as any, x: 0, y: 0, width: start.image.width * scale, height: start.image.height * scale, locked: true } as any
		]);
		initialData = {
			...initialData,
			elements,
			files: { [id]: { id, dataURL: start.image.dataURL, mimeType: start.image.mimeType, created: Date.now() } },
			appState: { ...initialData.appState, activeTool: { type: 'freedraw', customType: null, locked: false, lastActiveTool: null } }
		};
	}
	if (start.outline) initialData = { ...initialData, elements: made(outlineMap(start.outline, el.clientWidth > el.clientHeight * 1.1)) };
	initialData.libraryItems = [...myLibrary(), ...library(opts.field)];
	// A new drawing on a wide screen opens with the symbols at hand (docked).
	if (!start.scene && !start.image && !start.outline && window.innerWidth >= 1024) {
		initialData.appState = { ...initialData.appState, openSidebar: { name: 'default', tab: 'library' } };
	}
	// Marking listens on `el`, in front of the editor inside it.
	const inner = document.createElement('div');
	inner.style.cssText = 'position:absolute;inset:0';
	el.appendChild(inner);
	let armed: Armed = '';
	let handSeen = false; // the editor has taken the hand tool a mark goes with
	let fitted = !start.scene && !start.image && !start.outline;
	let marks = '';
	/** All of it in view, clear of the editor's buttons at the top and bottom. */
	function fit(most: number) {
		const s = api?.getAppState();
		const all = api?.getSceneElements() ?? [];
		if (!api || !s || !all.length) return;
		const b = boundsOf(all);
		const [above, below, side] = el.hasAttribute('data-marking') && s.width < 1024 ? [10, 10, 10] : [72, 72, 14];
		const w = b.x2 - b.x1, h = b.y2 - b.y1;
		const zoom = Math.max(0.1, Math.min(most, (s.width - 2 * side) / w, (s.height - above - below) / h));
		api.updateScene({
			appState: { zoom: { value: zoom }, scrollX: s.width / 2 / zoom - (b.x1 + w / 2), scrollY: (above + (s.height - above - below) / 2) / zoom - (b.y1 + h / 2) },
			captureUpdate: CaptureUpdateAction.NEVER
		});
	}
	const marking = startMarking(el, {
		view: () => {
			const s = api?.getAppState();
			return s ? { scrollX: s.scrollX, scrollY: s.scrollY, zoom: s.zoom.value, left: s.offsetLeft, top: s.offsetTop } : { scrollX: 0, scrollY: 0, zoom: 1, left: 0, top: 0 };
		},
		look: (v) => api?.updateScene({ appState: { scrollX: v.scrollX, scrollY: v.scrollY, zoom: { value: v.zoom } }, captureUpdate: CaptureUpdateAction.NEVER }),
		add: (elements) => api?.updateScene({ elements: [...api.getSceneElementsIncludingDeleted(), ...made(elements)], captureUpdate: CaptureUpdateAction.IMMEDIATELY }),
		// Marks are as large as on the outline: on a photo by its size, on an empty page as a fingertip.
		unit: () => {
			const all = api?.getSceneElements() ?? [];
			if (all.some((e) => markOf(e).startsWith('outline-'))) return 1;
			const photo = all.find((e) => e.type === 'image' && e.locked);
			return photo ? Math.min(photo.width, photo.height) / 300 : 1.6 / (api?.getAppState().zoom.value ?? 1);
		},
		wordless: () => opts.onwordless?.()
	});
	const root = createRoot(inner);
	root.render(
		createElement(Excalidraw, {
			initialData,
			theme: opts.theme,
			// Full screen and modal: its shortcuts (R rectangle, P pen…) work from the start.
			autoFocus: true,
			handleKeyboardGlobally: true,
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			excalidrawAPI: (a: any) => (api = a),
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			onChange: (elements: readonly El[], state: any) => {
				// All of it in view at first, whatever the screen.
				if (!fitted && api && elements.length && state.width) {
					fitted = true;
					setTimeout(() => {
						// A mark chosen as it opened: its tool could not be set before.
						if (armed) api?.setActiveTool({ type: 'hand' });
						fit(start.outline ? 1.6 : 1);
						opened = content();
					});
				}
				if (armed) {
					if (state.activeTool.type === 'hand') handSeen = true;
					else if (handSeen) {
						armed = '';
						marking.arm('');
						opts.ondisarm?.();
					}
				}
				const now = marksOf(elements);
				if (now.join() !== marks) {
					marks = now.join();
					opts.onmarks?.(now);
				}
			},
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			onLibraryChange: (items: readonly any[]) => keepMyLibrary(items),
			UIOptions: { canvasActions: { loadScene: false, saveToActiveFile: false, export: false, saveAsImage: false, toggleTheme: false } }
		})
	);
	return {
		changed: () => content() !== opened,
		arm(what) {
			const before = armed;
			armed = what;
			marking.arm(what);
			if (what && !before) {
				handSeen = false;
				api?.setActiveTool({ type: 'hand' });
			} else if (!what && before) api?.setActiveTool({ type: 'selection' });
		},
		write: marking.write,
		undo: () => inner.querySelector<HTMLElement>('[data-testid="button-undo"]')?.click(),
		async result() {
			if (!api) return null;
			const elements = api.getSceneElements().filter((e) => !e.isDeleted);
			if (!elements.length) return null;
			const appState = api.getAppState();
			const files = api.getFiles();
			// The picture says what the letters mean; the scene does not need it.
			const kinds = marksOf(elements);
			const b = boundsOf(elements);
			const shown = kinds.length ? [...elements, ...made(legendElements(kinds, b.x1, b.y2 + (b.x2 - b.x1) * 0.05, b.x2 - b.x1))] : elements;
			const png = await exportToBlob({
				// eslint-disable-next-line @typescript-eslint/no-explicit-any
				elements: shown as any,
				// eslint-disable-next-line @typescript-eslint/no-explicit-any
				appState: { ...appState, exportBackground: true, viewBackgroundColor: '#ffffff', exportWithDarkMode: false } as any,
				// eslint-disable-next-line @typescript-eslint/no-explicit-any
				files: files as any,
				mimeType: 'image/png',
				exportPadding: paddingFor(shown),
				// Lines twice as fine as on the page, so that they stay sharp when looked at closely; a photo as it is.
				getDimensions: (width: number, height: number) => {
					const scale = Math.min(shown.some((e) => e.type === 'image') ? 1 : 2, MAX_SIDE / Math.max(width, height));
					return { width: width * scale, height: height * scale, scale };
				}
			});
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			const json = serializeAsJSON(elements as any, appState as any, files as any, 'local');
			return { png, scene: new Blob([json], { type: 'application/json' }), marks: marksText(kinds) };
		},
		destroy() {
			marking.destroy();
			root.unmount();
			inner.remove();
		}
	};
}
