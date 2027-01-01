/**
 * Invoices and estimates: loading one, and their form (<InvoiceForm>) from
 * form strings into the API's JSON. `values` is what was typed, to show again
 * after a refusal.
 */
import { error } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Estimate, type Invoice } from '#lib/server/api.js';
import { parseAmount } from '#lib/money.js';
import { parseQuantity } from '#lib/units.js';

/** An invoice, for the workshop's people; anyone else: not found. */
export async function loadInvoice(locals: App.Locals, slug: string, iid: string): Promise<Invoice> {
	if (!/^\d{1,18}$/.test(iid)) error(404, 'Not found');
	const r = await tryApi(() => api<Invoice>(locals, `${workshopApi(slug)}/invoices/${iid}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return r.value;
}

/** An estimate, for the workshop's people; anyone else: not found. */
export async function loadEstimate(locals: App.Locals, slug: string, eid: string): Promise<Estimate> {
	if (!/^\d{1,18}$/.test(eid)) error(404, 'Not found');
	const r = await tryApi(() => api<Estimate>(locals, `${workshopApi(slug)}/estimates/${eid}`));
	if (!r.ok) error(r.status === 401 || r.status === 403 ? 404 : r.status, 'Not found');
	return r.value;
}

/** An id in the page's address (?repair=12); '': none. */
export const idIn = (url: URL, name: string) => {
	const id = url.searchParams.get(name) ?? '';
	return /^\d{1,18}$/.test(id) ? id : '';
};

export type TypedLine = { kind: 'work' | 'part'; text: string; qty: string; unit: string; price: string; /** what each cost the workshop, hundredths */ cost: string };

export function invoiceOf(data: FormData) {
	const text = (name: string) => String(data.get(name) ?? '').trim();
	const all = (name: string) => data.getAll(name).map((v) => String(v).trim());
	const [texts, qtys, units, prices, costs] = ['line_text', 'line_qty', 'line_unit', 'line_price', 'line_cost'].map(all);
	const lines: TypedLine[] = all('line_kind')
		.map((kind, i) => ({ kind: kind === 'part' ? ('part' as const) : ('work' as const), text: texts[i] ?? '', qty: qtys[i] ?? '', unit: units[i] ?? '', price: prices[i] ?? '', cost: costs[i] ?? '' }))
		.filter((l) => l.text || l.price); // a row left empty is no line
	const values = {
		name: text('customer_name'),
		contact: text('customer_contact'),
		address: text('customer_address'),
		item: text('item'),
		issued_on: text('issued_on'),
		currency: text('currency'),
		discount: text('discount'),
		note: text('note'),
		valid_until: text('valid_until'), // estimates
		warranty_until: text('warranty_until'), // invoices
		warranty_note: text('warranty_note'),
		lines
	};
	let bad = '';
	const parsed = lines.map((l) => {
		const quantity = parseQuantity(l.qty);
		const price = parseAmount(l.price);
		if (!bad) {
			if (!l.text) bad = 'Describe each line.';
			else if (!(quantity <= 10000)) bad = `${l.text}: enter how many, a number above 0 and at most 10000, like 2 or 1.5.`;
			else if (price === null) bad = `${l.text}: enter the price, 0 when it is free.`;
			else if (Number.isNaN(price)) bad = `${l.text}: enter the price as an amount, like 20000 or 2.50.`;
		}
		return { kind: l.kind, description: l.text, quantity, unit: l.unit, unit_price: price ?? 0 };
	});
	const discount = parseAmount(values.discount);
	if (!bad && Number.isNaN(discount)) bad = 'Enter the discount as an amount, like 20000 or 2.50.';
	const body = {
		customer: { name: values.name, contact: values.contact, address: values.address },
		item: values.item,
		issued_on: values.issued_on,
		currency: values.currency,
		discount: discount ?? 0,
		note: values.note,
		valid_until: values.valid_until,
		warranty_until: values.warranty_until,
		warranty_note: values.warranty_note,
		lines: parsed
	};
	return { error: bad, values, body };
}
export type InvoiceValues = ReturnType<typeof invoiceOf>['values'];
