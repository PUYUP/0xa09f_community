/**
 * Quantities of parts: pieces, or an amount in a unit (3.5 L, 1.5 m), with at
 * most three decimals. The API checks them (internal/qty); the units and
 * where a part comes from are the same lists as there.
 */
export type Unit = { value: string; label: string; name: string; /** counted one by one: − and + start at 1, no decimals needed */ whole?: boolean };

export const UNIT_GROUPS: { title: string; units: Unit[] }[] = [
	{
		title: 'Counted',
		units: [
			{ value: 'pcs', label: 'pcs', name: 'Pieces', whole: true },
			{ value: 'set', label: 'set', name: 'Sets', whole: true },
			{ value: 'pair', label: 'pair', name: 'Pairs', whole: true },
			{ value: 'box', label: 'box', name: 'Boxes', whole: true },
			{ value: 'roll', label: 'roll', name: 'Rolls' },
			{ value: 'sheet', label: 'sheet', name: 'Sheets' },
			{ value: 'tube', label: 'tube', name: 'Tubes' },
			{ value: 'can', label: 'can', name: 'Cans' }
		]
	},
	{
		title: 'Length',
		units: [
			{ value: 'mm', label: 'mm', name: 'Millimetres' },
			{ value: 'cm', label: 'cm', name: 'Centimetres' },
			{ value: 'm', label: 'm', name: 'Metres' },
			{ value: 'in', label: 'in', name: 'Inches' },
			{ value: 'ft', label: 'ft', name: 'Feet' }
		]
	},
	{
		title: 'Area',
		units: [
			{ value: 'm2', label: 'm²', name: 'Square metres' },
			{ value: 'ft2', label: 'ft²', name: 'Square feet' }
		]
	},
	{
		title: 'Volume',
		units: [
			{ value: 'mL', label: 'mL', name: 'Millilitres' },
			{ value: 'L', label: 'L', name: 'Litres' },
			{ value: 'floz', label: 'fl oz', name: 'Fluid ounces' },
			{ value: 'qt', label: 'qt', name: 'Quarts' },
			{ value: 'gal', label: 'gal', name: 'Gallons' }
		]
	},
	{
		title: 'Weight',
		units: [
			{ value: 'g', label: 'g', name: 'Grams' },
			{ value: 'kg', label: 'kg', name: 'Kilograms' },
			{ value: 'oz', label: 'oz', name: 'Ounces' },
			{ value: 'lb', label: 'lb', name: 'Pounds' }
		]
	}
];
const byValue = new Map(UNIT_GROUPS.flatMap((g) => g.units).map((u) => [u.value, u]));

const unitOf = (unit?: string) => byValue.get(unit || 'pcs');
const isPieces = (unit?: string) => !unit || unit === 'pcs';
export const unitLabel = (unit?: string) => (unit === 'h' ? 'h' : (unitOf(unit)?.label ?? unit ?? ''));
/** Counted one by one: a number box of it steps by 1. */
export const isWhole = (unit?: string) => !!unitOf(unit)?.whole;
/** The least a number box of this unit takes, and its step. */
export const numberBox = (unit?: string) => (isWhole(unit) ? { min: 1, step: 1, inputmode: 'numeric' as const } : { min: 0.001, step: 0.001, inputmode: 'decimal' as const });

/** To thousandths: sums of decimals stay as people write them (0.1 + 0.2 is 0.3). */
export const round3 = (n: number) => Math.round(n * 1000) / 1000;

/** So much at a price for one, rounded as the API does. */
export const timesPrice = (each: number, n: number) => Math.round((each * Math.round(n * 1000)) / 1000);

/** "3.5 L", "2 pairs"... pieces are just the number: "4". */
export function quantityText(n: number, unit?: string): string {
	const number = String(round3(n));
	if (isPieces(unit)) return number;
	return `${number} ${unitLabel(unit)}`;
}
/** In front of a part's name: "4×", "3.5 L". */
export const countText = (n: number, unit?: string) => (isPieces(unit) ? `${quantityText(n)}×` : quantityText(n, unit));
/** After a price for one: "each", "per L". */
export const perUnit = (unit?: string) => (isPieces(unit) ? 'each' : `per ${unitLabel(unit)}`);

/** Next number on a − or + button: whole steps, never below the least the unit takes. */
export function stepped(n: number, by: 1 | -1, unit: string | undefined, max: number) {
	const next = round3((Number(n) || 0) + by);
	const min = numberBox(unit).min;
	return Math.min(max, next < min ? (Number(n) > 0 && by < 0 ? Number(n) : min) : next);
}

/** A quantity as typed or sent by a form; NaN: not one (at most three decimals, above 0). */
export function parseQuantity(typed: unknown): number {
	const t = String(typed ?? '').trim().replace(',', '.');
	return /^\d{1,9}(\.\d{1,3})?$/.test(t) && Number(t) > 0 ? Number(t) : NaN;
}

/** How a part's stock stands: gone, below what the workshop keeps, or fine. */
export function stockState(p: { quantity?: number; unit?: string; min_stock?: number }): { text: string; tone: 'gone' | 'low' | 'fine' } {
	const n = p.quantity ?? 0;
	if (n === 0) return { text: 'Out of stock', tone: 'gone' };
	if (n < 0) return { text: `${quantityText(n, p.unit)} in stock: recount`, tone: 'gone' };
	if (p.min_stock !== undefined && n < p.min_stock) return { text: `${quantityText(n, p.unit)} in stock: low`, tone: 'low' };
	return { text: `${quantityText(n, p.unit)} in stock`, tone: 'fine' };
}

/** Where a part comes from. */
export const ORIGINS: { value: string; label: string }[] = [
	{ value: 'new', label: 'New' },
	{ value: 'nos', label: 'New old stock' },
	{ value: 'reproduction', label: 'Reproduction' },
	{ value: 'used', label: 'Used' },
	{ value: 'donor', label: 'From a donor' },
	{ value: 'refurbished', label: 'Refurbished' }
];
export const originLabel = (o?: string) => ORIGINS.find((x) => x.value === o)?.label ?? '';
