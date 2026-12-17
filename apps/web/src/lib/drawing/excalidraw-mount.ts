/**
 * The drawing editor itself: Excalidraw (React) mounted into an element of a
 * Svelte page. Loaded only in the browser, when a drawing is opened (it is
 * large): see drawing-editor.svelte. Nothing here runs on the server.
 */
import { createElement } from 'react';
import { createRoot } from 'react-dom/client';
import { Excalidraw, convertToExcalidrawElements, exportToBlob, serializeAsJSON } from '@excalidraw/excalidraw';
import '@excalidraw/excalidraw/index.css';
import { ELECTRONICS, SYMBOL_STYLE } from './electronics.js';

/** The electronics symbols, as Excalidraw library items (in the Library panel); each one a group, so it moves as one. */
function electronicsLibrary() {
	return ELECTRONICS.map((s) => ({
		id: `a09f-${s.id}`,
		status: 'published' as const,
		created: 0,
		name: s.name,
		// eslint-disable-next-line @typescript-eslint/no-explicit-any
		elements: convertToExcalidrawElements(s.elements.map((e) => ({ ...SYMBOL_STYLE, ...e, groupIds: [`a09f-${s.id}`] })) as any)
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

/** What a drawing starts from: its saved scene (editing it again), a picture to draw on, or nothing. */
export type DrawingStart = { scene?: string; image?: { dataURL: string; mimeType: string; width: number; height: number } };
export type DrawingResult = { png: Blob; scene: Blob };
export type DrawingHandle = { result: () => Promise<DrawingResult | null>; changed: () => boolean; destroy: () => void };

// The editor's API (Excalidraw's own types are not exported in a stable way).
type Api = {
	getSceneElements: () => readonly { isDeleted?: boolean; x: number; y: number; width: number; height: number }[];
	getAppState: () => Record<string, unknown>;
	getFiles: () => Record<string, unknown>;
};

/** Largest side of the exported picture, in pixels: sharp on any screen, a sensible upload. */
const MAX_SIDE = 2400;
/** Shortest side: a photo must be at least 64 px each way, so a lone word or line gets more margin. */
const MIN_SIDE = 96;
const PADDING = 16;

/** Margin around the drawing so that its shorter side is at least MIN_SIDE. */
function paddingFor(elements: readonly { x: number; y: number; width: number; height: number }[]) {
	let x1 = Infinity, y1 = Infinity, x2 = -Infinity, y2 = -Infinity;
	for (const e of elements) {
		const ax = Math.min(e.x, e.x + e.width), bx = Math.max(e.x, e.x + e.width);
		const ay = Math.min(e.y, e.y + e.height), by = Math.max(e.y, e.y + e.height);
		x1 = Math.min(x1, ax); x2 = Math.max(x2, bx); y1 = Math.min(y1, ay); y2 = Math.max(y2, by);
	}
	const short = Math.min(x2 - x1, y2 - y1) + 2 * PADDING;
	return short >= MIN_SIDE || !Number.isFinite(short) ? PADDING : PADDING + Math.ceil((MIN_SIDE - short) / 2);
}

export function mountDrawing(el: HTMLElement, start: DrawingStart, opts: { theme: 'light' | 'dark' }): DrawingHandle {
	let api: Api | null = null;
	let edits = 0;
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
	initialData.libraryItems = [...myLibrary(), ...electronicsLibrary()];
	// A new drawing on a wide screen opens with the symbols at hand (docked).
	if (!start.scene && !start.image && window.innerWidth >= 1024) {
		initialData.appState = { ...initialData.appState, openSidebar: { name: 'default', tab: 'library' } };
	}
	const root = createRoot(el);
	root.render(
		createElement(Excalidraw, {
			initialData,
			theme: opts.theme,
			// Full screen and modal: its shortcuts (R rectangle, P pen…) work from the start.
			autoFocus: true,
			handleKeyboardGlobally: true,
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			excalidrawAPI: (a: any) => (api = a),
			onChange: () => {
				edits += 1;
			},
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			onLibraryChange: (items: readonly any[]) => keepMyLibrary(items),
			UIOptions: { canvasActions: { loadScene: false, saveToActiveFile: false, export: false, saveAsImage: false, toggleTheme: false } }
		})
	);
	const baseline = { edits: -1 };
	// The first onChange calls come from loading the start: count changes after them.
	setTimeout(() => (baseline.edits = edits), 600);

	return {
		changed: () => baseline.edits >= 0 && edits > baseline.edits,
		async result() {
			if (!api) return null;
			const elements = api.getSceneElements().filter((e) => !e.isDeleted);
			if (!elements.length) return null;
			const appState = api.getAppState();
			const files = api.getFiles();
			const png = await exportToBlob({
				// eslint-disable-next-line @typescript-eslint/no-explicit-any
				elements: elements as any,
				// eslint-disable-next-line @typescript-eslint/no-explicit-any
				appState: { ...appState, exportBackground: true, viewBackgroundColor: '#ffffff', exportWithDarkMode: false } as any,
				// eslint-disable-next-line @typescript-eslint/no-explicit-any
				files: files as any,
				mimeType: 'image/png',
				exportPadding: paddingFor(elements),
				maxWidthOrHeight: MAX_SIDE
			});
			// eslint-disable-next-line @typescript-eslint/no-explicit-any
			const json = serializeAsJSON(elements as any, appState as any, files as any, 'local');
			return { png, scene: new Blob([json], { type: 'application/json' }) };
		},
		destroy: () => root.unmount()
	};
}
