import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi, type HandoverOffer, type HandoverPage, type Moved } from '#lib/server/api.js';
import { loadAsset } from '#lib/server/asset-load.js';
import { flash } from '#lib/server/flash.js';
import { inSection } from '#lib/server/item-section.js';
import { itemHref } from '#lib/assets.js';
import type { Actions, PageServerLoad } from './$types';

// An item to another workshop, with its history: one's own, or someone else's.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const asset = await loadAsset(locals, params.slug, params.id, url);
	inSection(url, params.slug, params.section, asset.kind, asset.id);
	if (!asset.can_delete || asset.kind === 'part') redirect(303, itemHref(params.slug, asset.kind, asset.id));
	const page = await api<HandoverPage>(locals, `/v1/assets/${asset.id}/handover`);
	return { asset, page };
};

const ticked = (data: FormData, k: string) => data.get(k) === '1';

export const actions: Actions = {
	move: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const values = {
			workshop: String(data.get('workshop') ?? ''),
			documents: ticked(data, 'documents'),
			costs: ticked(data, 'costs'),
			owner: ticked(data, 'owner'),
			identity: ticked(data, 'identity'),
			people_only: ticked(data, 'people_only')
		};
		const r = await tryApi(() => api<Moved>(locals, `/v1/assets/${params.id}/move`, { method: 'POST', body: values }));
		if (!r.ok) return fail(r.status, { moveError: r.message, move: values });
		flash(cookies, `It is in ${r.value.workshop_name} now.`);
		redirect(303, itemHref(r.value.workshop_slug, r.value.kind, r.value.asset_id));
	},

	offer: async ({ request, locals, params, cookies, url }) => {
		const data = await request.formData();
		const values = { to: String(data.get('to') ?? '').trim(), note: String(data.get('note') ?? ''), documents: ticked(data, 'documents'), costs: ticked(data, 'costs'), identity: ticked(data, 'identity') };
		const r = await tryApi(() => api<HandoverOffer>(locals, `/v1/assets/${params.id}/handover`, { method: 'POST', body: values }));
		if (!r.ok) return fail(r.status, { offerError: r.message, offer: values });
		flash(cookies, `Offered to ${r.value.to}.`);
		redirect(303, url.pathname);
	},

	withdraw: async ({ locals, params, cookies, url }) => {
		const r = await tryApi(() => api(locals, `/v1/assets/${params.id}/handover`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { offerError: r.message });
		flash(cookies, 'The offer is taken back.');
		redirect(303, url.pathname);
	}
};
