import { qrSvg } from '#lib/server/qr.js';
import { siteOrigin } from '#lib/seo.js';
import { loadBags, loadVehicle } from '#lib/server/vehicle-load.js';
import { itemHref } from '#lib/assets.js';
import { whereOn } from '#lib/vehicle/bags.js';
import type { PageServerLoad } from './$types';

const MOST = 210; // ten sheets
const LAST = 99_999;

// Labels for bags: those asked for (?bags= ids), or numbered ones to stick on
// before there is anything in the bags (?from= and ?count=), or else every
// bag that is off the vehicle.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadVehicle(locals, params, url, true);
	const list = await loadBags(locals, asset.id);
	const self = itemHref(params.slug, asset.kind, asset.id);
	const ids = (url.searchParams.get('bags') ?? '').split(',').map(Number).filter((n) => n > 0);
	const whole = (k: string, most: number) => {
		const n = Number(url.searchParams.get(k));
		return Number.isInteger(n) && n > 0 ? Math.min(n, most) : 0;
	};
	const from = whole('from', LAST), count = Math.min(whole('count', MOST) || (from ? 21 : 0), LAST - from + 1);
	const known = new Map(list.bags.map((b) => [b.number, b]));
	const wanted = from
		? Array.from({ length: count }, (_, i) => from + i)
		: list.bags.filter((b) => (ids.length ? ids.includes(b.id) : b.state === 'off')).map((b) => b.number);
	const origin = siteOrigin(url.origin);
	return {
		asset,
		back: `${self}?tab=bags`,
		mode: from ? ('ahead' as const) : ids.length ? ('chosen' as const) : ('off' as const),
		from: from || list.next_number,
		count: count || 21,
		off: list.bags.filter((b) => b.state === 'off').length,
		left: Math.max(0, wanted.length - MOST),
		labels: wanted.slice(0, MOST).map((number) => {
			const b = known.get(number);
			return { number, name: b?.name ?? '', where: b ? whereOn(b) : '', qr: qrSvg(`${origin}${self}/bags/${number}`) };
		})
	};
};
