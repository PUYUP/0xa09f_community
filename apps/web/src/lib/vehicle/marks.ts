/** What can be marked on a vehicle's drawing: rust, filler, damage, and the words for it. The drawing itself is in body-map.ts. */

export type MarkKind = 'rust' | 'filler' | 'dent' | 'crack' | 'paint' | 'missing' | 'welded';
/** A letter and a color: told apart without seeing colors too. */
export const BODY_MARKS: { value: MarkKind; label: string; letter: string; color: string }[] = [
	{ value: 'rust', label: 'Rust', letter: 'R', color: '#c2410c' },
	{ value: 'filler', label: 'Filler', letter: 'F', color: '#7e22ce' },
	{ value: 'dent', label: 'Dent', letter: 'D', color: '#1d4ed8' },
	{ value: 'crack', label: 'Crack', letter: 'C', color: '#be123c' },
	{ value: 'paint', label: 'Paint damage', letter: 'P', color: '#a16207' },
	{ value: 'missing', label: 'Missing', letter: 'M', color: '#334155' },
	{ value: 'welded', label: 'Welded', letter: 'W', color: '#15803d' }
];

/** The kinds there are, and how many of each. */
export const marked = (kinds: readonly string[]) => BODY_MARKS.map((m) => ({ ...m, n: kinds.filter((k) => k === m.value).length })).filter((m) => m.n);

/** "Rust (R) 4, filler (F) 2": what is on the map, in words. */
export function marksText(kinds: readonly string[]): string {
	const s = marked(kinds).map((m) => `${m.label.toLowerCase()} (${m.letter}) ${m.n}`).join(', ');
	return s && s[0].toUpperCase() + s.slice(1);
}
const one = `(?:${BODY_MARKS.map((m) => `${m.label} \\(${m.letter}\\)`).join('|')}) \\d+`;
const MARKS_TEXT = new RegExp(`^${one}(?:, ${one})*$`, 'i');
/** The caption of a marked picture: one's own words stay, a list of marks follows the marks. */
export const captionFor = (caption: string, marks: string) => (!caption || MARKS_TEXT.test(caption) ? marks : caption);
