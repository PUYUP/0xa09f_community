/** Brands and models: a model belongs to electronics or to vehicles, each with its own pages. */
export const modelsHref = (field = 'electronics') => (field === 'vehicle' ? '/models/vehicles' : '/models');
export const brandHref = (field: string, brandKey: string) => `${modelsHref(field)}/${brandKey}`;
export const modelHref = (m: { field?: string; brand_key: string; model_key: string }) => `${brandHref(m.field ?? 'electronics', m.brand_key)}/${m.model_key}`;

const count = (n: number, one: string, more: string) => `${n} ${n === 1 ? one : more}`;
export const repairsText = (n: number) => count(n, 'repair', 'repairs');
export const modelsText = (n: number) => count(n, 'model', 'models');

/** "3 repairs, 2 fixed", "1 repair", "used as a tool": what there is of a model. */
export function modelFacts(m: { repairs: number; fixed: number; tools: number }): string {
	const out = [];
	if (m.repairs) out.push(repairsText(m.repairs));
	if (m.fixed) out.push(`${m.fixed} fixed`);
	if (m.tools) out.push(m.repairs ? count(m.tools, 'as a tool', 'as tools') : count(m.tools, 'workshop has it as a tool', 'workshops have it as a tool'));
	return out.join(', ');
}

/** Brands under their first letter; those that start with something else come first, under 0–9. */
export function byLetter<T extends { brand: string; brand_key: string }>(brands: T[]): { letter: string; brands: T[] }[] {
	const groups = new Map<string, T[]>();
	for (const b of brands) {
		const first = b.brand_key.charAt(0).normalize('NFD').charAt(0).toUpperCase();
		const letter = /[A-Z]/.test(first) ? first : /\d/.test(first) ? '0–9' : first;
		groups.set(letter, [...(groups.get(letter) ?? []), b]);
	}
	return [...groups].map(([letter, list]) => ({ letter, brands: list })).sort((a, b) => (a.letter === '0–9' ? -1 : b.letter === '0–9' ? 1 : a.letter.localeCompare(b.letter)));
}

/** "218 V", "218 V (215 to 221)": what was measured on them. */
export function measuredText(m: { low: number; middle: number; high: number }, unit = ''): string {
	const u = unit ? ` ${unit}` : '';
	return `${m.middle}${u}${m.low === m.high ? '' : ` (${m.low} to ${m.high})`}`;
}
