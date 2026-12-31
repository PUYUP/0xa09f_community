/**
 * Prices of parts. Amounts are whole hundredths of the currency's unit, for
 * every currency (IDR 20,000 is 2000000), as the API sends and takes them.
 */
import type { CostSum, Money } from '#lib/server/api.js';

const formats = new Map<string, Intl.NumberFormat>();
function format(currency: string, digits: number, max = digits) {
	const key = `${currency}:${digits}:${max}`;
	let f = formats.get(key);
	if (!f) formats.set(key, (f = new Intl.NumberFormat('en-US', { style: 'currency', currency, minimumFractionDigits: digits, maximumFractionDigits: max })));
	return f;
}

/** "IDR 20,000", "$2.50" */
export const money = (m: Money) => format(m.currency, m.amount % 100 === 0 ? 0 : 2).format(m.amount / 100);

/** What one costs, when so many cost `amount`: "$0.025" keeps the digits a small part needs. */
export function each(amount: number, quantity: number, currency: string) {
	const unit = amount / 100 / quantity;
	const whole = Math.abs(unit - Math.round(unit)) < 0.00005;
	return format(currency, whole ? 0 : 2, whole ? 0 : unit < 1 ? 4 : 2).format(unit);
}

/** Totals, one per currency: "IDR 45,000 + $3" ("" when there are none). */
export const sum = (s: CostSum | undefined) => (s?.totals ?? []).map(money).join(' + ');

/** "2 parts without a price", so a total never looks complete when it is not. */
export const unpriced = (s: CostSum | undefined) => (s?.unpriced ? `${s.unpriced} ${s.unpriced === 1 ? 'part' : 'parts'} without a price` : '');

/**
 * An amount as typed, in hundredths; null: nothing typed; NaN: not an amount.
 * People write 20000, 20,000, 20.000 or 2,50: the last separator is the
 * decimal one only when one or two digits follow it, so 20.000 is twenty
 * thousand everywhere (nobody pays a thousandth).
 */
export function parseAmount(typed: string): number | null {
	const t = typed.replace(/[\s\u00a0']/g, '');
	if (!t) return null;
	const m = /^(\d+|[1-9]\d{0,2}(?:([.,])\d{3})(?:\2\d{3})*)(?:([.,])(\d{1,2}))?$/.exec(t);
	if (!m || (m[2] && m[2] === m[3])) return NaN;
	const n = Number(m[1].replace(/[.,]/g, '')) * 100 + Number((m[4] ?? '').padEnd(2, '0'));
	return n <= 1e14 ? n : NaN;
}

/** The currencies to choose from, by code: "IDR · Indonesian Rupiah". */
export function currencies(): { code: string; label: string }[] {
	const names = new Intl.DisplayNames('en', { type: 'currency' });
	return CODES.map((code) => ({ code, label: `${code} · ${names.of(code)}` }));
}
const CODES =
	'AED ARS AUD BDT BGN BRL CAD CHF CLP CNY COP CZK DKK EGP EUR GBP HKD HUF IDR ILS INR ISK JPY KES KRW KZT LKR MAD MXN MYR NGN NOK NPR NZD PEN PHP PKR PLN QAR RON RSD SAR SEK SGD THB TRY TWD UAH USD UYU VND ZAR'.split(' ');
