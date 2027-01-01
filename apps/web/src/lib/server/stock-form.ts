/**
 * The stock forms (a part's page, the stock dialog, adding a part): how many,
 * and what they cost, from form strings into the API's JSON.
 */
import type { Cookies } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { parseAmount } from '#lib/money.js';
import { parseQuantity, quantityText } from '#lib/units.js';

export const BAD_QUANTITY = 'Enter how many: a number above 0, with at most three decimals.';
export const BAD_PRICE = 'Enter what you paid as an amount, like 20000 or 2.50.';

/** The price fields (see <PriceFields>); cost null: left empty; error: not an amount. */
export function priceOf(data: FormData) {
	const cost = parseAmount(String(data.get('price') ?? ''));
	return {
		error: cost !== null && Number.isNaN(cost) ? BAD_PRICE : '',
		body: { cost, shop: String(data.get('shop') ?? '').trim(), currency: String(data.get('currency') ?? '') }
	};
}

/** Add to (with an optional price) or take out of a part's stock, from a form. */
export async function moveStock(locals: App.Locals, part: number, data: FormData, deviceId?: number) {
	const bad = (message: string) => ({ ok: false as const, status: 400, message });
	const amount = parseQuantity(data.get('amount'));
	const adding = data.get('direction') !== 'out';
	if (!Number.isInteger(part) || part <= 0) return bad('Choose a part.');
	if (!amount) return bad(BAD_QUANTITY);
	// Only parts added have a price; one typed before "Take out" is left alone.
	const price = priceOf(data);
	if (adding && price.error) return bad(price.error);
	const r = await tryApi(() =>
		api<{ quantity: number }>(locals, `/v1/assets/${part}/stock`, {
			method: 'POST',
			body: {
				delta: adding ? amount : -amount,
				reason: String(data.get('reason') ?? '').trim().slice(0, 200),
				...(adding ? price.body : { device_id: deviceId })
			}
		})
	);
	if (!r.ok) return { ok: false as const, status: r.status, message: r.message };
	return { ok: true as const, adding, amount, quantity: r.value.quantity };
}

/** The stock dialog's action (a job's parts, the shopping list), with its toast. */
export async function dialogStock(locals: App.Locals, cookies: Cookies, data: FormData) {
	const r = await moveStock(locals, Number(data.get('part_id')), data);
	const unit = String(data.get('unit') ?? '');
	if (r.ok) flash(cookies, `${r.adding ? 'Added' : 'Took out'} ${quantityText(r.amount, unit)}. ${quantityText(r.quantity, unit)} in stock now.`);
	return r;
}
