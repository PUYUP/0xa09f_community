import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Asset } from '#lib/server/api.js';
import { assetBody } from '#lib/server/asset-form.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { flash } from '#lib/server/flash.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (!asset.can_edit) redirect(303, itemHref(params.slug, asset.kind, params.id));
	return { asset };
};

const photoId = (data: FormData) => {
	const id = Number(data.get('photo_id'));
	return Number.isInteger(id) && id > 0 ? id : 0;
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const body = assetBody(await request.formData());
		const r = await tryApi(() => api<Asset>(locals, `/v1/assets/${params.id}`, { method: 'PATCH', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values: body });
		flash(cookies, 'Saved.');
		redirect(303, `/workshops/${params.slug}/${params.section}/${params.id}`);
	},

	caption: async ({ request, locals, params }) => {
		const data = await request.formData();
		const id = photoId(data);
		const r = await tryApi(() =>
			api(locals, `/v1/assets/${params.id}/photos/${id}`, { method: 'PATCH', body: { caption: String(data.get('caption') ?? '') } })
		);
		if (!r.ok) return fail(r.status, { photoError: r.message, photoId: id });
		return { captionSaved: id };
	},

	cover: async ({ request, locals, params, cookies }) => {
		const id = photoId(await request.formData());
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/photos/${id}/cover`, { method: 'POST' }));
		if (!r.ok) return fail(r.status, { photoError: r.message, photoId: id });
		flash(cookies, 'Cover photo changed.');
	},

	deletePhoto: async ({ request, locals, params }) => {
		const id = photoId(await request.formData());
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/photos/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { photoError: r.message, photoId: id });
	}
};
