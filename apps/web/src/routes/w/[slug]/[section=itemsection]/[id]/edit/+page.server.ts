import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type Asset } from '#lib/server/api.js';
import { assetBody } from '#lib/server/asset-form.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { workshopServices } from '#lib/server/workshop-services.js';
import { flash } from '#lib/server/flash.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (!asset.can_edit) redirect(303, itemHref(params.slug, asset.kind, params.id));
	// Repairs: the services it may be done under.
	const services = asset.kind === 'device' ? await workshopServices(locals, params.slug) : [];
	return { asset, services };
};

const photoId = (data: FormData) => {
	const id = Number(data.get('photo_id'));
	return Number.isInteger(id) && id > 0 ? id : 0;
};

export const actions: Actions = {
	// The details, and the photo captions that changed (they belong to the same form).
	save: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const body = assetBody(data);
		const r = await tryApi(() => api<Asset>(locals, `/v1/assets/${params.id}`, { method: 'PATCH', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values: body });
		for (const [name, value] of data) {
			const m = /^caption:(\d{1,18})$/.exec(name);
			if (!m) continue;
			const caption = String(value).trim();
			if (caption === String(data.get(`caption_was:${m[1]}`) ?? '').trim()) continue;
			const c = await tryApi(() => api(locals, `/v1/assets/${params.id}/photos/${m[1]}`, { method: 'PATCH', body: { caption } }));
			if (!c.ok) return fail(c.status, { photoError: c.message, photoId: Number(m[1]) });
		}
		flash(cookies, 'Saved.');
		redirect(303, `/w/${params.slug}/${params.section}/${params.id}`);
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
