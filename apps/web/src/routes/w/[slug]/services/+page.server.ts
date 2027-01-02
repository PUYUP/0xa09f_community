import { fail } from '@sveltejs/kit';
import { api, rethrowAsPageError, tryApi, workshopApi, type WorkshopService } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

// Seen by whoever may see the workshop; the API decides.
export const load: PageServerLoad = async ({ locals, params }) => {
	try {
		const r = await api<{ services: WorkshopService[] }>(locals, `${workshopApi(params.slug)}/services`);
		return { services: r.services };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

function serviceFields(data: FormData) {
	return {
		// what it is for; not asked in a workshop that does one of them
		field: field(data, 'field'),
		category: field(data, 'category'),
		name: field(data, 'name'),
		description: field(data, 'description'),
		price: field(data, 'price')
	};
}

export const actions: Actions = {
	create: async ({ request, locals, params, cookies }) => {
		const body = serviceFields(await request.formData());
		const r = await tryApi(() =>
			api<WorkshopService>(locals, `${workshopApi(params.slug)}/services`, { method: 'POST', body })
		);
		if (!r.ok) return fail(r.status, { action: 'create', ...body, for: body.field, error: r.message, field: r.field });
		flash(cookies, `Service "${r.value.name}" added.`);
		return { action: 'create', done: true };
	},

	update: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const id = Number(field(data, 'id'));
		const body = serviceFields(data);
		const r = await tryApi(() => api<WorkshopService>(locals, `/v1/services/${id}`, { method: 'PATCH', body }));
		if (!r.ok) return fail(r.status, { action: 'update', id, ...body, for: body.field, error: r.message, field: r.field });
		flash(cookies, `Service "${r.value.name}" saved.`);
		return { action: 'update', id, done: true };
	},

	// One place earlier or later in the list.
	move: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const id = Number(field(data, 'id'));
		const direction = field(data, 'direction') === 'up' ? 'up' : 'down';
		const r = await tryApi(() => api(locals, `/v1/services/${id}/move`, { method: 'POST', body: { direction } }));
		if (!r.ok) return fail(r.status, { action: 'move', id, error: r.message });
		flash(cookies, `"${field(data, 'name') || 'Service'}" moved ${direction}.`);
	},

	remove: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const id = Number(field(data, 'id'));
		const r = await tryApi(() => api(locals, `/v1/services/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { action: 'remove', id, error: r.message });
		flash(cookies, `Service "${field(data, 'name') || 'it'}" removed.`);
	}
};
