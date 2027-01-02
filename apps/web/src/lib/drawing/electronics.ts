/**
 * The drawing editor's library of electronics symbols: drag one onto the
 * drawing (a schematic sketch, or marks on a photo of a board). Drawn here
 * from lines, boxes, circles and text, with leads ending on a 20 px grid so
 * they join with lines; clean strokes (roughness 0), not sketchy ones.
 * Excalidraw elements are made from these when the editor opens
 * (convertToExcalidrawElements), so only the shapes live here.
 *
 * Shapes are Excalidraw "skeletons": { type, x, y, … }; a line's points are
 * relative to its first point (line() takes absolute ones).
 */
import type { Field } from '#lib/fields.js';

type Pt = [number, number];
export type Skeleton = Record<string, unknown> & { type: string; x: number; y: number };
/** `field`: whose drawings offer it; a wiring sketch of a car takes those for both. */
export type PartSymbol = { id: string; field: Field; name: string; elements: Skeleton[] };

const line = (...pts: Pt[]): Skeleton => ({
	type: 'line',
	x: pts[0][0],
	y: pts[0][1],
	points: pts.map(([x, y]) => [x - pts[0][0], y - pts[0][1]])
});
const arrow = (from: Pt, to: Pt): Skeleton => ({
	type: 'arrow',
	x: from[0],
	y: from[1],
	points: [
		[0, 0],
		[to[0] - from[0], to[1] - from[1]]
	],
	startArrowhead: null,
	endArrowhead: 'triangle'
});
const box = (x: number, y: number, width: number, height: number): Skeleton => ({ type: 'rectangle', x, y, width, height });
const circle = (cx: number, cy: number, r: number, filled = false): Skeleton => ({
	type: 'ellipse',
	x: cx - r,
	y: cy - r,
	width: 2 * r,
	height: 2 * r,
	...(filled ? { backgroundColor: '#1e1e1e', fillStyle: 'solid' } : {})
});
/** Labels in Nunito (6, served from this site with the editor's other fonts): plain, not handwritten. */
const text = (x: number, y: number, t: string, fontSize = 16): Skeleton => ({ type: 'text', x, y, text: t, fontSize, fontFamily: 6 });

/** Points along an arc (degrees, screen y down: 180→360 is the upper half). */
function arc(cx: number, cy: number, r: number, from: number, to: number, steps = 8): Pt[] {
	return Array.from({ length: steps + 1 }, (_, i) => {
		const a = ((from + ((to - from) * i) / steps) * Math.PI) / 180;
		return [Math.round((cx + r * Math.cos(a)) * 10) / 10, Math.round((cy + r * Math.sin(a)) * 10) / 10] as Pt;
	});
}
/** A coil of n turns from (x, y) to the right, bumps upward. */
function coil(x: number, y: number, n: number, d = 10): Pt[] {
	const pts: Pt[] = [];
	for (let i = 0; i < n; i++) pts.push(...arc(x + i * d + d / 2, y, d / 2, 180, 360).slice(i ? 1 : 0));
	return pts;
}
/** A coil of n turns from (x, y) downward, bumps to the side (+1 right, -1 left). */
function coilDown(x: number, y: number, n: number, side: 1 | -1, d = 10): Pt[] {
	const pts: Pt[] = [];
	for (let i = 0; i < n; i++) pts.push(...arc(x, y + i * d + d / 2, d / 2, 270, side > 0 ? 450 : 90).slice(i ? 1 : 0));
	return pts;
}

// Two-lead parts lie left to right, leads at y = 20, from x = 0 to x = 80.
const leads = (a: number, b: number): Skeleton[] => [line([0, 20], [a, 20]), line([b, 20], [80, 20])];

export const ELECTRONICS: PartSymbol[] = [
	{ id: 'resistor', field: 'both', name: 'Resistor', elements: [...leads(20, 60), box(20, 12, 40, 16)] },
	{
		id: 'resistor-us', field: 'electronics',
		name: 'Resistor (zigzag)',
		elements: [line([0, 20], [20, 20], [24, 12], [32, 28], [40, 12], [48, 28], [56, 12], [60, 20], [80, 20])]
	},
	{ id: 'potentiometer', field: 'electronics', name: 'Potentiometer', elements: [...leads(20, 60), box(20, 12, 40, 16), arrow([40, 48], [40, 30]), line([40, 48], [40, 56])] },
	{ id: 'capacitor', field: 'both', name: 'Capacitor', elements: [...leads(36, 44), line([36, 6], [36, 34]), line([44, 6], [44, 34])] },
	{
		id: 'capacitor-polarised', field: 'electronics',
		name: 'Electrolytic capacitor',
		elements: [...leads(36, 44), line([36, 6], [36, 34]), line(...arc(56, 20, 14, 135, 225)), text(22, -6, '+', 18)]
	},
	{ id: 'inductor', field: 'electronics', name: 'Inductor', elements: [line([0, 20], [20, 20]), line(...coil(20, 20, 4)), line([60, 20], [80, 20])] },
	{ id: 'diode', field: 'both', name: 'Diode', elements: [...leads(30, 50), line([30, 8], [30, 32], [50, 20], [30, 8]), line([50, 8], [50, 32])] },
	{ id: 'zener', field: 'electronics', name: 'Zener diode', elements: [...leads(30, 50), line([30, 8], [30, 32], [50, 20], [30, 8]), line([46, 6], [50, 8], [50, 32], [54, 34])] },
	{
		id: 'led', field: 'both',
		name: 'LED',
		elements: [...leads(30, 50), line([30, 8], [30, 32], [50, 20], [30, 8]), line([50, 8], [50, 32]), arrow([40, 4], [50, -8]), arrow([48, 8], [58, -4])]
	},
	{
		id: 'npn', field: 'electronics',
		name: 'NPN transistor',
		elements: [line([0, 30], [20, 30]), line([20, 14], [20, 46]), line([20, 22], [40, 10], [40, 0]), arrow([20, 38], [40, 50]), line([40, 50], [40, 60]), circle(28, 30, 22)]
	},
	{
		id: 'pnp', field: 'electronics',
		name: 'PNP transistor',
		elements: [line([0, 30], [20, 30]), line([20, 14], [20, 46]), line([20, 22], [40, 10], [40, 0]), arrow([40, 50], [21, 39]), line([40, 50], [40, 60]), circle(28, 30, 22)]
	},
	{
		id: 'nmos', field: 'electronics',
		name: 'N-channel MOSFET',
		elements: [
			line([0, 44], [14, 44], [14, 16]),
			line([20, 12], [20, 22]),
			line([20, 25], [20, 35]),
			line([20, 38], [20, 48]),
			line([20, 17], [40, 17], [40, 0]),
			line([20, 43], [40, 43], [40, 60]),
			arrow([40, 30], [21, 30]),
			line([40, 30], [40, 43])
		]
	},
	{
		id: 'opamp', field: 'electronics',
		name: 'Op-amp',
		elements: [line([20, 0], [20, 60], [70, 30], [20, 0]), line([0, 15], [20, 15]), line([0, 45], [20, 45]), line([70, 30], [90, 30]), text(24, 4, '−', 18), text(24, 34, '+', 18)]
	},
	{ id: 'ground', field: 'both', name: 'Ground', elements: [line([20, 0], [20, 16]), line([4, 16], [36, 16]), line([10, 22], [30, 22]), line([16, 28], [24, 28])] },
	{ id: 'vcc', field: 'electronics', name: 'Supply (+V)', elements: [line([20, 24], [20, 8]), line([8, 8], [32, 8]), text(10, -16, '+V', 16)] },
	{
		id: 'battery', field: 'both',
		name: 'Battery',
		elements: [...leads(32, 42), line([32, 4], [32, 36]), { ...line([42, 12], [42, 28]), strokeWidth: 4 }, text(18, -10, '+', 18)]
	},
	{
		id: 'switch', field: 'both',
		name: 'Switch',
		elements: [line([0, 20], [22, 20]), circle(25, 20, 3), line([27, 18], [54, 4]), circle(55, 20, 3), line([58, 20], [80, 20])]
	},
	{ id: 'push-button', field: 'both', name: 'Push button', elements: [line([0, 24], [22, 24]), circle(25, 24, 3), circle(55, 24, 3), line([58, 24], [80, 24]), line([20, 14], [60, 14]), line([40, 14], [40, 0])] },
	{ id: 'fuse', field: 'both', name: 'Fuse', elements: [line([0, 20], [80, 20]), box(20, 13, 40, 14)] },
	{
		id: 'transformer', field: 'electronics',
		name: 'Transformer',
		elements: [
			line([0, 10], [20, 10]),
			line(...coilDown(20, 10, 4, 1)),
			line([20, 50], [0, 50]),
			line([34, 6], [34, 54]),
			line([40, 6], [40, 54]),
			line([80, 10], [54, 10]),
			line(...coilDown(54, 10, 4, -1)),
			line([54, 50], [80, 50])
		]
	},
	{ id: 'crystal', field: 'electronics', name: 'Crystal', elements: [...leads(30, 50), line([30, 8], [30, 32]), box(34, 6, 12, 28), line([50, 8], [50, 32])] },
	{ id: 'lamp', field: 'both', name: 'Lamp', elements: [...leads(24, 56), circle(40, 20, 16), line([29, 9], [51, 31]), line([51, 9], [29, 31])] },
	{ id: 'speaker', field: 'electronics', name: 'Speaker', elements: [line([0, 14], [20, 14]), line([0, 34], [20, 34]), box(20, 8, 12, 32), line([32, 8], [48, -6], [48, 54], [32, 40])] },
	{ id: 'voltmeter', field: 'both', name: 'Voltmeter', elements: [...leads(24, 56), circle(40, 20, 16), text(34, 9, 'V', 20)] },
	{ id: 'ammeter', field: 'both', name: 'Ammeter', elements: [...leads(24, 56), circle(40, 20, 16), text(34, 9, 'A', 20)] },
	{ id: 'test-point', field: 'both', name: 'Test point', elements: [line([20, 40], [20, 16]), circle(20, 10, 6), text(30, 0, 'TP', 16)] },
	{ id: 'terminal', field: 'both', name: 'Terminal', elements: [line([0, 20], [34, 20]), circle(40, 20, 6)] },
	{ id: 'junction', field: 'both', name: 'Junction', elements: [line([0, 20], [40, 20]), line([20, 0], [20, 40]), circle(20, 20, 4, true)] },
	{
		id: 'ic-dip8', field: 'electronics',
		name: 'IC (DIP-8)',
		elements: [
			box(20, 0, 60, 90),
			line(...arc(50, 0, 7, 0, 180)),
			...[15, 35, 55, 75].flatMap((y) => [line([0, y], [20, y]), line([80, y], [100, y])]),
			text(38, 36, 'IC', 18)
		]
	},
	{ id: 'probe', field: 'both', name: 'Probe tip (measure here)', elements: [arrow([0, 0], [36, 36]), text(-6, -26, 'measure', 16)] },
	{ id: 'motor', field: 'both', name: 'Motor', elements: [...leads(24, 56), circle(40, 20, 16), text(33, 9, 'M', 20)] },
	{
		id: 'relay',
		field: 'both',
		name: 'Relay',
		elements: [box(0, 10, 24, 40), line([0, 50], [24, 10]), line([12, 10], [12, 0]), line([12, 50], [12, 60]), line([50, 60], [50, 42], [62, 20]), line([50, 18], [50, 0]), circle(50, 18, 2, true), circle(50, 42, 2, true)]
	}
];

/** The strokes every symbol shares: black, 2 px, clean (not sketchy). */
export const SYMBOL_STYLE = { strokeColor: '#1e1e1e', strokeWidth: 2, roughness: 0 } as const;
