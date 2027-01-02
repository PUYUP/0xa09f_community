/**
 * What an item's pages tell search engines: a title that says what it is and
 * what was done ("Grundig 5040 repair: Hum on all bands"), and schema.org
 * nodes: the page is an article, about the thing. Nothing is said there that
 * the page does not show.
 */
import { assetSubtitle } from '#lib/assets.js';
import { absolute, summarize } from '#lib/seo.js';
import type { Asset } from '#lib/server/api.js';

type Item = Pick<Asset, 'kind' | 'field' | 'name' | 'brand' | 'model' | 'generation' | 'year' | 'vehicle_type' | 'service' | 'originality' | 'symptom' | 'cause' | 'fix' | 'notes' | 'engine_code' | 'odometer' | 'photos' | 'log_photos' | 'created_at' | 'updated_at'> &
	Partial<Pick<Asset, 'log_total' | 'readings_total' | 'fitted' | 'photo_count' | 'log_photo_total'>>;

const key = (s: string) => s.toLowerCase().replace(/[^\p{L}\p{N}]/gu, '');

/** Its name with what people search for, where the name leaves it out: "Honda CB750 Four (1973)", "Philips CD610: Dad's player". */
export function fullName(a: Pick<Item, 'name' | 'brand' | 'model' | 'generation' | 'year' | 'field'>): string {
	const has = (s?: string) => !s || key(a.name).includes(key(s));
	const make = [a.brand, a.model].filter((s) => !has(s)).join(' ');
	const whole = [a.brand, a.model].filter(Boolean).join(' ');
	const name = !make ? a.name : key(whole).includes(key(a.name)) ? whole : has(a.model) ? `${make} ${a.name}` : `${whole}: ${a.name}`;
	return `${name}${a.field === 'vehicle' && a.year && !a.name.includes(String(a.year)) ? ` (${a.year})` : ''}`;
}

/** What the work on it is called. */
export function workWord(a: Pick<Item, 'kind' | 'field' | 'service' | 'originality'>): '' | 'repair' | 'restoration' | 'build' {
	if (a.kind === 'project') return 'build';
	if (a.kind !== 'device') return '';
	return a.service?.category === 'restoration' || a.originality?.length ? 'restoration' : 'repair';
}

/** "Grundig 5040 repair: Hum on all bands, FM weak"; a vehicle's restoration is more than its first fault: "Honda CB750 Four (1973) restoration log". */
export function itemTitle(a: Item): string {
	const work = workWord(a);
	const fault = a.symptom && !(work === 'restoration' && a.field === 'vehicle') ? summarize(a.symptom.split(/[.;]\s|\n/)[0].replace(/\.$/, ''), 60) : '';
	return [fullName(a), work && ` ${work}${fault ? `: ${fault}` : ' log'}`].join('');
}

/** A finished repair says what was wrong and what fixed it; any other, what there is to read. */
export function itemDescription(a: Item, workshop: string): string {
	const told = [a.symptom && `Symptom: ${a.symptom}`, a.cause && `Cause: ${a.cause}`, a.fix && `Fix: ${a.fix}`, a.notes].filter(Boolean).join(' ');
	if (told) return summarize(told);
	const count = (n: number | undefined, one: string, many: string) => (n ? `${n} ${n === 1 ? one : many}` : '');
	const held = [
		count(a.log_total, 'logbook entry', 'logbook entries'),
		count((a.photo_count ?? 0) + (a.log_photo_total ?? 0), 'photo', 'photos'),
		count(a.readings_total, 'sheet of readings', 'sheets of readings'),
		count(a.fitted?.length, 'part', 'parts')
	].filter(Boolean);
	const sub = assetSubtitle(a);
	return summarize(`${a.name}${sub ? ` (${sub})` : ''}, at ${workshop} on a09f${held.length ? `: ${held.join(', ')}` : ''}.`);
}

/** The thing itself. Not a schema.org Product: search engines take that for something on sale, and ask for its price. */
function thing(origin: string, self: string, a: Item): Record<string, unknown> {
	const about = { '@id': `${origin}${self}#item`, name: fullName(a), url: `${origin}${self}` };
	if (a.field !== 'vehicle' || !a.vehicle_type) return { '@type': 'Thing', ...about, ...(assetSubtitle(a) ? { description: assetSubtitle(a) } : {}) };
	return {
		'@type': { car: 'Car', motorcycle: 'Motorcycle', other: 'Vehicle' }[a.vehicle_type],
		...about,
		...(a.brand ? { brand: { '@type': 'Brand', name: a.brand } } : {}),
		...(a.model ? { model: a.model } : {}),
		...(a.generation ? { vehicleConfiguration: a.generation } : {}),
		...(a.year ? { vehicleModelDate: String(a.year) } : {}),
		...(a.engine_code ? { vehicleEngine: { '@type': 'EngineSpecification', name: a.engine_code } } : {}),
		...(a.odometer ? { mileageFromOdometer: { '@type': 'QuantitativeValue', value: a.odometer.value, unitCode: a.odometer.unit === 'mi' ? 'SMI' : 'KMT' } } : {})
	};
}

/** The page as an article by the workshop, about the thing. `part`: one of a story in parts. */
export function itemArticle(origin: string, self: string, a: Item, w: { slug: string; name: string }, page: { path: string; headline: string; description: string; images?: string[]; part?: number }) {
	const images = [...new Set(page.images ?? [...(a.photos ?? []), ...(a.log_photos ?? [])].map((p) => p.url))].slice(0, 10);
	const url = absolute(origin, page.path);
	return {
		'@type': 'Article',
		'@id': `${url}#article`,
		mainEntityOfPage: url,
		headline: page.headline,
		description: page.description,
		...(images.length ? { image: images.map((i) => absolute(origin, i)) } : {}),
		datePublished: a.created_at,
		dateModified: a.updated_at,
		author: { '@type': 'Organization', name: w.name, url: `${origin}/w/${w.slug}` },
		publisher: { '@id': `${origin}/#organization` },
		...(page.part ? { isPartOf: { '@id': `${origin}${self}#article` }, position: page.part } : {}),
		about: thing(origin, self, a)
	};
}
