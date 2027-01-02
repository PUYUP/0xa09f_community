/**
 * Brands and models: a model belongs to electronics or to vehicles, each with
 * its own pages. A vehicle's has one per generation, and one that lists them.
 */
export const modelsHref = (field = 'electronics') => (field === 'vehicle' ? '/models/vehicles' : '/models');
export const brandHref = (field: string, brandKey: string) => `${modelsHref(field)}/${brandKey}`;
export const modelHref = (m: { field?: string; brand_key: string; model_key: string; generation_key?: string }) =>
	`${brandHref(m.field ?? 'electronics', m.brand_key)}/${m.model_key}${m.generation_key ? `/${m.generation_key}` : ''}`;
/** "Philips CD610", "BMW 325i E30" */
export const modelName = (m: { brand: string; model: string; generation?: string }) => [m.brand, m.model, m.generation].filter(Boolean).join(' ');

const count = (n: number, one: string, more: string) => `${n} ${n === 1 ? one : more}`;
export const repairsText = (n: number) => count(n, 'repair', 'repairs');
export const modelsText = (n: number) => count(n, 'model', 'models');
export const generationsText = (n: number) => count(n, 'generation', 'generations');
/** "1985 to 1990", "1988"; '' when no one said. */
export const yearsText = (m: { year_from?: number; year_to?: number }) => (!m.year_from ? '' : m.year_from === m.year_to ? String(m.year_from) : `${m.year_from} to ${m.year_to}`);

/** "3 repairs, 2 fixed", "1 repair", "used as a tool": what there is of a model. */
export function modelFacts(m: { repairs: number; projects?: number; fixed: number; tools?: number; generations?: number }): string {
	const out = [];
	if (m.repairs) out.push(repairsText(m.repairs));
	if (m.fixed) out.push(`${m.fixed} fixed`);
	if (m.projects) out.push(count(m.projects, 'project', 'projects'));
	if (m.generations) out.push(generationsText(m.generations));
	if (m.tools) out.push(m.repairs || m.projects ? count(m.tools, 'as a tool', 'as tools') : count(m.tools, 'workshop has it as a tool', 'workshops have it as a tool'));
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
