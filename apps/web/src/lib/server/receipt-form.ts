/**
 * The receipt form (<ReceiptForm>), from form strings into the API's JSON.
 * `values` is what was typed, for showing it again after a refusal.
 */
import { pickedPart, type PickedPart } from '#lib/picked-parts.js';
import { parseQuantity } from '#lib/units.js';
import { parseAmount } from '#lib/money.js';

const text = (data: FormData, name: string) => String(data.get(name) ?? '').trim();
const all = (data: FormData, name: string) => data.getAll(name).map(String);

export function receiptOf(data: FormData) {
	const [names, stocks, was, units, qtys, prices] = ['part_name', 'part_stock', 'part_was', 'part_unit', 'part_qty', 'part_price'].map((n) => all(data, n));
	const lines: PickedPart[] = all(data, 'part_id')
		.map((id, i) => pickedPart({ id: Number(id), name: names[i] ?? '', stock: Number(stocks[i]) || 0, was: Number(was[i]) || 0, unit: units[i] || 'pcs', qty: Number(qtys[i]), price: prices[i] ?? '' }))
		.filter((l) => Number.isInteger(l.id) && l.id > 0);
	const fileNames = all(data, 'file_name');
	const files = all(data, 'file_key').map((key, i) => ({ key, name: fileNames[i] ?? '' }));
	const forId = text(data, 'for_id');
	const item: BoughtFor | null = /^\d{1,18}$/.test(forId) ? { id: Number(forId), name: text(data, 'for_name'), kind: text(data, 'for_kind'), vehicle_type: text(data, 'for_vehicle'), status: '' } : null;
	const values = { for: item, shop: text(data, 'shop'), bought_on: text(data, 'bought_on'), note: text(data, 'note'), shipping: text(data, 'shipping'), currency: text(data, 'currency'), lines, files };

	const shipping = parseAmount(values.shipping);
	const costs = lines.map((l) => parseAmount(l.price ?? ''));
	const badPrice = costs.findIndex((c) => Number.isNaN(c));
	const badQty = lines.find((l, i) => !(parseQuantity(qtys[i]) <= 10000) || !l.qty);
	let error = '';
	if (badQty) error = `${badQty.name}: enter how many, a number above 0 and at most 10000.`;
	else if (badPrice >= 0) error = `${lines[badPrice].name}: enter what you paid as an amount, like 20000 or 2.50.`;
	else if (Number.isNaN(shipping)) error = 'Enter shipping as an amount, like 20000 or 2.50.';

	const body = {
		asset_id: item?.id ?? 0,
		shop: values.shop,
		bought_on: values.bought_on,
		note: values.note,
		currency: values.currency,
		shipping,
		lines: lines.map((l, i) => ({ part_id: l.id, quantity: l.qty, cost: costs[i] })),
		files
	};
	return { error, values, body };
}
/** The repair or project a receipt was bought for, as <DevicePicker> shows it. */
export type BoughtFor = { id: number; name: string; kind?: string; vehicle_type?: string; status: string };
export type ReceiptValues = ReturnType<typeof receiptOf>['values'];
