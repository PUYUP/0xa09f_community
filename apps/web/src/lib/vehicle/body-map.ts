/**
 * What the drawing editor offers for vehicles: a car and a motorcycle in
 * outline, seen from every side, to mark where rust, filler and damage are
 * (the body map), the marks themselves, and the symbols only a vehicle's
 * wiring has. Those of electronics are in lib/drawing/electronics.ts; each
 * symbol says which field it is for, and a drawing offers only its own.
 *
 * The outlines are written as paths (M, L, C, Q, Z with absolute numbers, as
 * in SVG) and turned into lines of points, which is what Excalidraw draws.
 */
import type { PartSymbol, Skeleton } from '#lib/drawing/electronics.js';
import { BODY_MARKS, marked, type MarkKind } from './marks.js';

type Pt = [number, number];

/** A path as the points along it. */
export function pointsOf(path: string): Pt[][] {
	const out: Pt[][] = [];
	let line: Pt[] = [];
	const round = (n: number) => Math.round(n * 10) / 10;
	for (const [, cmd, rest] of path.matchAll(/([MLCQZ])([^MLCQZ]*)/g)) {
		const n = (rest.match(/-?\d+(?:\.\d+)?/g) ?? []).map(Number);
		if (cmd === 'M') {
			if (line.length > 1) out.push(line);
			line = [[n[0], n[1]]];
		} else if (cmd === 'L') for (let i = 0; i + 1 < n.length; i += 2) line.push([n[i], n[i + 1]]);
		else if (cmd === 'Z') line.push([...line[0]] as Pt);
		else {
			const size = cmd === 'C' ? 6 : 4;
			for (let i = 0; i + size <= n.length; i += size) {
				const a = line[line.length - 1], e: Pt = [n[i + size - 2], n[i + size - 1]];
				const b: Pt = [n[i], n[i + 1]], c: Pt = cmd === 'C' ? [n[i + 2], n[i + 3]] : b;
				const steps = Math.max(3, Math.min(14, Math.round(Math.hypot(e[0] - a[0], e[1] - a[1]) / 8)));
				for (let k = 1; k <= steps; k++) {
					const t = k / steps, u = 1 - t;
					const at = (j: 0 | 1) => (cmd === 'C' ? u * u * u * a[j] + 3 * u * u * t * b[j] + 3 * u * t * t * c[j] + t * t * t * e[j] : u * u * a[j] + 2 * u * t * b[j] + t * t * e[j]);
					line.push([round(at(0)), round(at(1))]);
				}
			}
		}
	}
	if (line.length > 1) out.push(line);
	return out;
}

const INK = { strokeColor: '#495057', strokeWidth: 1, roughness: 0 } as const;
const path = (d: string): Skeleton[] =>
	pointsOf(d).map((pts) => ({ ...INK, type: 'line', x: pts[0][0], y: pts[0][1], points: pts.map(([x, y]) => [Math.round((x - pts[0][0]) * 10) / 10, Math.round((y - pts[0][1]) * 10) / 10]) }));
const ring = (cx: number, cy: number, r: number): Skeleton => ({ ...INK, type: 'ellipse', x: cx - r, y: cy - r, width: 2 * r, height: 2 * r });
const box = (x: number, y: number, width: number, height: number): Skeleton => ({ ...INK, type: 'rectangle', x, y, width, height });
const label = (x: number, y: number, text: string, fontSize = 13): Skeleton => ({ type: 'text', x, y, text, fontSize, fontFamily: 6, strokeColor: '#495057' });

const shift = (es: Skeleton[], dx: number, dy: number): Skeleton[] => es.map((e) => ({ ...e, x: e.x + dx, y: e.y + dy }));
/** Seen from the other side: mirrored in a width of w. */
const mirrored = (es: Skeleton[], w: number): Skeleton[] =>
	es.map((e) => (e.type === 'line' ? { ...e, x: w - e.x, points: (e.points as Pt[]).map(([x, y]) => [-x, y]) } : { ...e, x: w - e.x - Number(e.width ?? 0) }));

// ---- a car: 400 wide from the side, 180 from the front and from above ------------------------

const carSide: Skeleton[] = [
	// The body, over the wheel arches.
	...path(
		'M 14 88 C 7 84 7 66 15 62 C 50 51 92 47 126 46 C 146 30 160 17 177 13 C 200 8 238 8 257 12 C 274 17 290 31 305 45 C 336 45 368 47 385 52 C 393 58 394 80 388 88 L 337 90 C 336 72 325 63 310 63 C 295 63 284 72 283 90 L 105 90 C 104 72 93 63 78 63 C 63 63 52 72 51 90 L 14 88 Z'
	),
	...path('M 138 46 L 165 22 C 175 17 190 15 206 15 L 208 45 Z'), // the windows
	...path('M 214 45 L 212 15 C 230 14 246 16 256 19 L 284 45 Z'),
	...path('M 134 47 C 130 60 130 76 133 90 M 211 46 L 210 90 M 288 46 C 292 52 290 58 286 64'), // door seams
	...path('M 20 62 C 56 55 94 51 134 50'), // the fender's edge
	...path('M 106 83 L 282 83'), // the sill
	...path('M 196 56 L 206 56 M 268 56 L 278 56'), // handles
	box(5, 70, 18, 9),
	box(379, 70, 18, 9),
	...[78, 310].flatMap((x) => [ring(x, 92, 22), ring(x, 92, 12)])
];

const carBody = 'M 30 20 C 44 5 136 5 150 20 C 158 42 160 82 160 120 L 160 290 C 160 340 156 368 150 382 C 136 395 44 395 30 382 C 24 368 20 340 20 290 L 20 120 C 20 82 22 42 30 20 Z';
const carTop: Skeleton[] = [
	...path(carBody),
	...path('M 37 21 L 32 112 C 60 101 120 101 148 112 L 143 21'), // the hood
	...path('M 32 117 C 60 105 120 105 148 117 L 138 152 C 110 145 70 145 42 152 Z'), // the windshield
	...path('M 42 157 C 70 150 110 150 138 157 L 138 256 C 110 262 70 262 42 256 Z'), // the roof
	...path('M 42 261 C 70 267 110 267 138 261 L 147 292 C 120 301 60 301 33 292 Z'), // the rear window
	...path('M 33 298 C 60 307 120 307 147 298 L 143 384 M 33 298 L 37 384'), // the trunk
	...path('M 20 132 L 37 152 M 160 132 L 143 152 M 20 207 L 42 207 M 160 207 L 138 207 M 20 272 L 38 262 M 160 272 L 142 262')
];
// As if the body above were glass: left stays left.
const carFloor: Skeleton[] = [
	...path(carBody),
	...[24, 138].flatMap((x) => [box(x, 62, 18, 46), box(x, 294, 18, 46)]), // the wheels
	...path('M 52 24 L 52 128 M 58 24 L 58 128 M 122 24 L 122 128 M 128 24 L 128 128 M 42 82 L 138 82 M 42 88 L 138 88'), // front rails and crossmember
	box(24, 126, 10, 156), // sills
	box(146, 126, 10, 156),
	...path('M 78 110 C 80 122 80 140 80 160 L 80 284 M 102 110 C 100 122 100 140 100 160 L 100 284'), // the tunnel
	box(40, 132, 36, 68), // the floor, in four
	box(104, 132, 36, 68),
	box(40, 206, 36, 74),
	box(104, 206, 36, 74),
	...path('M 42 315 L 138 315 M 42 320 L 138 320'), // the rear axle
	ring(90, 317, 9),
	box(56, 336, 68, 40) // the trunk floor
];
const carFront: Skeleton[] = [
	...path('M 20 106 C 12 90 12 68 24 59 L 42 54 L 57 19 C 72 13 108 13 123 19 L 138 54 L 156 59 C 168 68 168 90 160 106 Z'),
	...path('M 51 51 L 63 24 C 80 20 100 20 117 24 L 129 51 C 104 47 76 47 51 51 Z'),
	...path('M 30 61 C 60 55 120 55 150 61'),
	ring(39, 76, 9),
	ring(141, 76, 9),
	box(58, 67, 64, 19),
	box(15, 90, 150, 9),
	box(23, 106, 20, 17),
	box(137, 106, 20, 17)
];
const carRear: Skeleton[] = [
	...path('M 20 106 C 12 90 12 68 24 59 L 42 54 L 57 19 C 72 13 108 13 123 19 L 138 54 L 156 59 C 168 68 168 90 160 106 Z'),
	...path('M 52 51 L 64 25 C 80 21 100 21 116 25 L 128 51 C 104 48 76 48 52 51 Z'),
	...path('M 46 57 C 74 53 106 53 134 57 L 131 86 L 49 86 Z'),
	box(22, 66, 20, 15),
	box(138, 66, 20, 15),
	box(70, 68, 40, 12),
	box(15, 90, 150, 9),
	box(23, 106, 20, 17),
	box(137, 106, 20, 17)
];

// ---- a motorcycle: 400 wide from the side ----------------------------------------------------

const bikeWheels: Skeleton[] = [80, 318].flatMap((x) => [ring(x, 176, 50), ring(x, 176, 40), ring(x, 176, 9)]);
const bikeFrame: Skeleton[] = [
	...path('M 127 62 L 139 92 M 133 60 L 145 90 M 127 62 L 133 60 M 139 92 L 145 90'), // the steering head
	...path('M 141 76 C 170 74 206 82 236 104 M 142 83 C 170 81 204 90 232 110'), // the backbone
	...path('M 142 90 L 168 188 C 170 194 174 196 180 196 L 246 196 C 254 196 258 190 256 184 L 236 104 M 149 90 L 173 184 C 175 189 178 190 182 190 L 246 190 C 250 190 251 188 250 184 L 231 110'), // the cradle
	...path('M 236 104 L 322 98 M 234 110 L 322 104 M 322 98 L 322 104 M 248 156 L 306 104 M 252 160 L 313 104') // the seat rails
];
const bikeArm: Skeleton[] = [...path('M 250 172 L 318 172 M 250 180 L 318 180 M 250 172 L 250 180')];
const bikeSide: Skeleton[] = [
	...bikeWheels,
	...bikeArm,
	...path('M 76 176 L 128 62 M 84 176 L 135 64'), // the fork
	...path('M 30 150 C 42 124 66 116 92 122 C 106 126 118 134 124 144'), // the front fender
	...path('M 262 140 C 284 112 330 108 356 128 C 366 136 372 146 374 156'), // the rear one
	ring(110, 72, 16), // the headlight
	...path('M 110 56 C 114 46 124 44 132 48 C 142 50 154 46 166 42'), // the handlebar
	...path('M 140 92 C 138 78 150 66 176 62 C 200 60 220 66 230 80 C 236 92 230 102 220 104 L 152 104 C 144 102 140 98 140 92 Z'), // the tank
	...path('M 232 88 C 258 80 300 80 334 86 C 342 90 340 98 332 99 L 236 104 C 230 100 230 92 232 88 Z'), // the seat
	...path('M 236 112 L 288 108 L 266 156 L 244 156 Z'), // the side cover
	...path('M 168 156 C 172 146 240 146 246 156 L 250 186 C 240 198 182 198 172 188 Z'), // the crankcase
	ring(224, 172, 15),
	box(180, 110, 40, 38), // the cylinder and its fins
	...path('M 176 117 L 224 117 M 176 124 L 224 124 M 176 131 L 224 131 M 176 138 L 224 138'),
	...path('M 180 126 C 158 130 156 176 170 198 C 174 206 180 208 190 208 L 360 204 C 370 202 370 192 360 190 L 262 192'), // the exhaust
	...path('M 296 108 L 310 164 M 304 106 L 318 162'), // the shock
	box(352, 92, 14, 9), // the tail light
	...path('M 334 92 L 352 94')
];
const tankTop: Skeleton[] = [
	...path('M 90 8 C 52 10 30 30 30 62 C 30 96 58 118 74 128 L 106 128 C 122 118 150 96 150 62 C 150 30 128 10 90 8 Z'),
	...path('M 90 8 L 90 46 M 90 78 L 90 128'),
	ring(90, 62, 14)
];

export type OutlineKind = 'car' | 'motorcycle';
type View = Omit<PartSymbol, 'field'> & { /** where it is on an upright map */ at: Pt; /** …and on a wide one */ wide: Pt };

/** The views of each, and where they are on the map: upright for a phone, wide for a computer's screen. */
const VIEWS: Record<OutlineKind, View[]> = {
	car: [
		{ id: 'car-left', name: 'Left side', at: [0, 20], wide: [0, 20], elements: carSide },
		{ id: 'car-right', name: 'Right side', at: [0, 160], wide: [0, 160], elements: mirrored(carSide, 400) },
		{ id: 'car-top', name: 'Top, front up', at: [10, 300], wide: [425, 20], elements: carTop },
		{ id: 'car-floor', name: 'Floor and frame, from above', at: [210, 300], wide: [635, 20], elements: carFloor },
		{ id: 'car-front', name: 'Front', at: [10, 715], wide: [10, 295], elements: carFront },
		{ id: 'car-rear', name: 'Rear', at: [210, 715], wide: [210, 295], elements: carRear }
	],
	motorcycle: [
		{ id: 'bike-left', name: 'Left side', at: [0, 0], wide: [0, 0], elements: bikeSide },
		{ id: 'bike-right', name: 'Right side', at: [0, 255], wide: [400, 0], elements: mirrored(bikeSide, 400) },
		{ id: 'bike-frame', name: 'Frame, left side', at: [-60, 500], wide: [0, 245], elements: [...bikeFrame, ...bikeArm] },
		{ id: 'bike-tank', name: 'Tank, from above', at: [240, 560], wide: [510, 305], elements: tankTop }
	]
};
export const OUTLINES: { value: OutlineKind; label: string }[] = [
	{ value: 'car', label: 'Outline of a car' },
	{ value: 'motorcycle', label: 'Outline of a motorcycle' }
];

/** The label sits above the view, at its left edge. */
const left = (v: View) => Math.min(...v.elements.map((e) => (e.type === 'line' ? e.x + Math.min(...(e.points as Pt[]).map(([x]) => x)) : e.x)));
const top = (v: View) => Math.min(...v.elements.map((e) => (e.type === 'line' ? e.y + Math.min(...(e.points as Pt[]).map(([, y]) => y)) : e.y)));

/** A whole map: every view in its place, with its name; locked, so that only the marks move. */
export function outlineMap(kind: OutlineKind, wide: boolean): Skeleton[] {
	return VIEWS[kind].flatMap((v) =>
		[...v.elements, label(left(v), top(v) - 21, v.name)].map((e) => ({ ...shift([e], ...(wide ? v.wide : v.at))[0], groupIds: [`a09f-${v.id}`], locked: true, customData: { a09f: `outline-${kind}` } }))
	);
}

/** The left side alone, as a small picture of the map (one SVG path). */
export function outlineIcon(kind: OutlineKind): string {
	const n = (x: number) => Math.round(x * 10) / 10;
	return VIEWS[kind][0].elements
		.map((e) => {
			const w = Number(e.width ?? 0), h = Number(e.height ?? 0);
			if (e.type === 'line') return `M${(e.points as Pt[]).map(([x, y]) => `${n(e.x + x)} ${n(e.y + y)}`).join('L')}`;
			if (e.type === 'ellipse') return `M${n(e.x)} ${n(e.y + h / 2)}a${w / 2} ${h / 2} 0 1 0 ${w} 0a${w / 2} ${h / 2} 0 1 0 ${-w} 0`;
			return `M${n(e.x)} ${n(e.y)}h${w}v${h}h${-w}z`;
		})
		.join('');
}

// ---- symbols for the editor's library: the single views, and what only a vehicle's wiring has -----

const sym = (d: string): Skeleton[] => pointsOf(d).map((pts) => ({ type: 'line', x: pts[0][0], y: pts[0][1], points: pts.map(([x, y]) => [x - pts[0][0], y - pts[0][1]]) }));
const round = (cx: number, cy: number, r: number): Skeleton => ({ type: 'ellipse', x: cx - r, y: cy - r, width: 2 * r, height: 2 * r });
const letter = (x: number, y: number, text: string): Skeleton => ({ type: 'text', x, y, text, fontSize: 20, fontFamily: 6 });
export const VEHICLE_SYMBOLS: PartSymbol[] = [
	...(Object.keys(VIEWS) as OutlineKind[]).flatMap((k) => VIEWS[k].map((v): PartSymbol => ({ id: v.id, field: 'vehicle', name: `${k === 'car' ? 'Car' : 'Motorcycle'}: ${v.name}`, elements: v.elements }))),
	{ id: 'generator', field: 'vehicle', name: 'Generator or alternator', elements: [...sym('M 0 20 L 24 20 M 56 20 L 80 20'), round(40, 20, 16), letter(33, 9, 'G')] },
	{ id: 'ignition-coil', field: 'vehicle', name: 'Ignition coil', elements: sym('M 20 0 L 20 10 C 32 10 32 20 20 20 C 32 20 32 30 20 30 C 32 30 32 40 20 40 L 20 50 M 60 0 L 60 10 C 48 10 48 20 60 20 C 48 20 48 30 60 30 C 48 30 48 40 60 40 L 60 50 M 37 6 L 37 44 M 43 6 L 43 44') },
	{ id: 'spark-plug', field: 'vehicle', name: 'Spark plug', elements: [...sym('M 20 0 L 20 22 M 14 16 L 20 22 L 26 16 M 20 54 L 20 32 M 14 38 L 20 32 L 26 38 M 8 54 L 32 54 M 13 59 L 27 59 M 17 64 L 23 64')] },
	{ id: 'breaker', field: 'vehicle', name: 'Contact breaker', elements: [...sym('M 0 20 L 24 20 M 24 20 L 52 8 M 56 20 L 80 20'), round(26, 20, 2), round(54, 20, 2), round(40, 34, 8)] },
	{ id: 'horn', field: 'vehicle', name: 'Horn', elements: sym('M 0 14 L 16 14 M 0 26 L 16 26 M 16 8 L 28 8 L 28 32 L 16 32 L 16 8 M 28 14 L 52 2 L 52 38 L 28 26') }
];

// ---- the marks -------------------------------------------------------------------------------

/** What the letters mean, under the picture when it is saved: as wide as the picture. */
export function legendElements(kinds: readonly string[], x: number, y: number, width: number): Skeleton[] {
	const unit = Math.max(width, 200) / 400;
	let at = 0, row = 0;
	return marked(kinds).flatMap((m) => {
		const words = `${m.label} ${m.n}`, wide = (26 + words.length * 7) * unit;
		if (at && at + wide > width) [at, row] = [0, row + 1];
		const [cx, cy] = [x + at + 9 * unit, y + row * 24 * unit + 9 * unit];
		at += wide;
		return [...badge(m.letter, m.color, [cx, cy], unit, {}), { type: 'text', x: cx + 12 * unit, y: cy, verticalAlign: 'middle', text: words, fontSize: 12 * unit, fontFamily: 6, strokeColor: '#1e1e1e' }];
	});
}

/** Is a point inside an area? For the letter: in the middle if that is inside, else on its edge. */
function inside([x, y]: Pt, pts: Pt[]): boolean {
	let is = false;
	for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
		const [xi, yi] = pts[i], [xj, yj] = pts[j];
		if (yi > y !== yj > y && x < ((xj - xi) * (y - yi)) / (yj - yi) + xi) is = !is;
	}
	return is;
}

const badge = (letter: string, color: string, [x, y]: Pt, unit: number, own: Record<string, unknown>): Skeleton[] => [
	{ ...own, type: 'ellipse', x: x - 8 * unit, y: y - 8 * unit, width: 16 * unit, height: 16 * unit, roughness: 0, strokeColor: color, strokeWidth: 1 * unit, backgroundColor: color, fillStyle: 'solid' },
	{ ...own, customData: undefined, type: 'text', x, y, textAlign: 'center', verticalAlign: 'middle', text: letter, fontSize: 11 * unit, fontFamily: 6, strokeColor: '#ffffff' }
];

/** Drawn along something (a seam, a crack), or around it? By how far the ends are apart. */
export function isAlong(pts: Pt[]): boolean {
	const far = (a: Pt, b: Pt) => Math.hypot(b[0] - a[0], b[1] - a[1]);
	const long = pts.slice(1).reduce((s, p, i) => s + far(pts[i], p), 0);
	return pts.length > 1 && far(pts[0], pts[pts.length - 1]) > long * 0.5;
}

/**
 * One mark: a spot (one point), a line along something, or an area drawn
 * around (hatched), with the letter of what it is. `unit`: how big one pixel
 * of the outline is here.
 */
export function markElements(kind: MarkKind, pts: Pt[], unit: number, group: string): Skeleton[] {
	const m = BODY_MARKS.find((x) => x.value === kind) ?? BODY_MARKS[0];
	const own = { groupIds: [group], roughness: 0, strokeColor: m.color };
	const along = isAlong(pts);
	const mid: Pt = [pts.reduce((s, p) => s + p[0], 0) / pts.length, pts.reduce((s, p) => s + p[1], 0) / pts.length];
	const at = pts.length < 2 ? pts[0] : along ? halfway(pts) : inside(mid, pts) ? mid : pts[0];
	const shape: Skeleton[] =
		pts.length < 2
			? []
			: [
					{
						...own,
						type: 'line',
						x: pts[0][0],
						y: pts[0][1],
						points: (along ? pts : [...pts, pts[0]]).map(([x, y]) => [x - pts[0][0], y - pts[0][1]]),
						strokeWidth: (along ? 4 : 1.5) * unit,
						opacity: 70,
						...(along ? {} : { backgroundColor: m.color, fillStyle: 'hachure' }),
						customData: { a09f: `area-${kind}` }
					}
				];
	return [...shape, ...badge(m.letter, m.color, at, unit, { groupIds: [group], customData: { a09f: `mark-${kind}` } })];
}

/** The point halfway along a line. */
function halfway(pts: Pt[]): Pt {
	const step = pts.slice(1).map((p, i) => Math.hypot(p[0] - pts[i][0], p[1] - pts[i][1]));
	let left = step.reduce((a, b) => a + b, 0) / 2;
	for (let i = 0; i < step.length; i++) {
		if (left <= step[i]) {
			const t = step[i] ? left / step[i] : 0;
			return [pts[i][0] + (pts[i + 1][0] - pts[i][0]) * t, pts[i][1] + (pts[i + 1][1] - pts[i][1]) * t];
		}
		left -= step[i];
	}
	return pts[0];
}

/** Words at a place ("310 µm"), on white so that they read on a photo too. */
export function noteElements(text: string, [x, y]: Pt, unit: number, group: string): Skeleton[] {
	const size = 11 * unit, lines = text.split('\n');
	const width = Math.max(...lines.map((l) => [...l].length)) * size * 0.58 + 8 * unit, height = lines.length * size * 1.35 + 5 * unit;
	return [
		{ type: 'rectangle', x, y, width, height, strokeColor: '#1e1e1e', strokeWidth: 1 * unit, backgroundColor: '#ffffff', fillStyle: 'solid', roughness: 0, groupIds: [group], customData: { a09f: 'note' } },
		{ type: 'text', x: x + 4 * unit, y: y + 2.5 * unit, text, fontSize: size, fontFamily: 6, strokeColor: '#1e1e1e', groupIds: [group] }
	];
}

/** Fewer points for the same shape: a finger sends hundreds. */
export function simpler(pts: Pt[], far: number): Pt[] {
	if (pts.length < 3) return pts;
	const [a, b] = [pts[0], pts[pts.length - 1]];
	const len = Math.hypot(b[0] - a[0], b[1] - a[1]);
	let most = 0, at = 0;
	for (let i = 1; i < pts.length - 1; i++) {
		const [x, y] = pts[i];
		const d = len ? Math.abs((b[1] - a[1]) * x - (b[0] - a[0]) * y + b[0] * a[1] - b[1] * a[0]) / len : Math.hypot(x - a[0], y - a[1]);
		if (d > most) [most, at] = [d, i];
	}
	return most <= far ? [a, b] : [...simpler(pts.slice(0, at + 1), far).slice(0, -1), ...simpler(pts.slice(at), far)];
}
