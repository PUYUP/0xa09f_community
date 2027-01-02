/**
 * The brand and model pages, for electronics (/models/…) and for vehicles
 * (/models/vehicles/…, with a page per generation): the same pages, never the
 * same models. One address each: /models/Hewlett-Packard is /models/hewlettpackard.
 */
import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, type Brand, type BrandList, type DeviceModel } from '#lib/server/api.js';
import { brandHref, modelHref } from '#lib/models.js';
import type { WorkField } from '#lib/fields.js';

export async function loadBrands(locals: App.Locals, field: WorkField) {
	try {
		return { list: await api<BrandList>(locals, `/v1/models?field=${field}`) };
	} catch (err) {
		rethrowAsPageError(err);
	}
}

export async function loadBrand(locals: App.Locals, field: WorkField, params: { brand: string }) {
	let brand: Brand;
	try {
		brand = await api<Brand>(locals, `/v1/models/${encodeURIComponent(params.brand)}?field=${field}`);
	} catch (err) {
		rethrowAsPageError(err);
	}
	if (brand.brand_key !== params.brand) redirect(301, encodeURI(brandHref(field, brand.brand_key)));
	return { brand };
}

export async function loadModel(locals: App.Locals, field: WorkField, params: { brand: string; model: string; generation?: string }) {
	const qs = new URLSearchParams({ field });
	if (params.generation) qs.set('generation', params.generation);
	let model: DeviceModel;
	try {
		model = await api<DeviceModel>(locals, `/v1/models/${encodeURIComponent(params.brand)}/${encodeURIComponent(params.model)}?${qs}`);
	} catch (err) {
		rethrowAsPageError(err);
	}
	if (model.brand_key !== params.brand || model.model_key !== params.model || (model.generation_key ?? '') !== (params.generation ?? '')) redirect(301, encodeURI(modelHref(model)));
	return { model };
}
