/** The generations people wrote for a vehicle's ?brand= and ?model=, to choose from while adding one. */
import { json } from '@sveltejs/kit';
import { api, tryApi, type DeviceModel } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, url }) => {
	const [brand, model] = ['brand', 'model'].map((k) => (url.searchParams.get(k) ?? '').trim().slice(0, 80));
	const r = brand && model ? await tryApi(() => api<DeviceModel>(locals, `/v1/models/${encodeURIComponent(brand)}/${encodeURIComponent(model)}?field=vehicle`)) : undefined;
	const generations = r?.ok ? (r.value.generations ?? []).map(({ generation, year_from, year_to }) => ({ generation, year_from, year_to })) : [];
	return json({ generations }, { headers: { 'cache-control': 'private, no-store' } });
};
