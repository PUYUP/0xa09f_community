import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, workshopApi, type Asset } from '#lib/server/api.js';
import { assetBody } from '#lib/server/asset-form.js';
import { flash } from '#lib/server/flash.js';
import type { AssetKind } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url, params }) => {
	const { workshop } = await parent();
	if (!workshop.permissions.includes('edit_content')) redirect(303, `/workshops/${params.slug}/inventory`);
	const k = url.searchParams.get('kind');
	const kind: AssetKind = k === 'tool' || k === 'part' ? k : 'device';
	return { kind };
};

export const actions: Actions = {
	save: async ({ request, locals, params, cookies }) => {
		const body = assetBody(await request.formData());
		const r = await tryApi(() => api<Asset>(locals, `${workshopApi(params.slug)}/assets`, { method: 'POST', body }));
		if (!r.ok) return fail(r.status, { error: r.message, values: body });
		flash(cookies, `${r.value.name} added. Add photos to show it.`);
		redirect(303, `/workshops/${params.slug}/inventory/${r.value.id}/edit`);
	}
};
