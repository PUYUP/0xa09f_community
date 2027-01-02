import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, type Brand } from '#lib/server/api.js';
import { brandHref } from '#lib/models.js';
import type { PageServerLoad } from './$types';

// A brand's models. One address each: /models/Hewlett-Packard is /models/hewlettpackard.
export const load: PageServerLoad = async ({ locals, params }) => {
	let brand: Brand;
	try {
		brand = await api<Brand>(locals, `/v1/models/${encodeURIComponent(params.brand)}`);
	} catch (err) {
		rethrowAsPageError(err);
	}
	if (brand.brand_key !== params.brand) redirect(301, encodeURI(brandHref(brand.field, brand.brand_key)));
	return { brand };
};
