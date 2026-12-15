import { error, fail, redirect } from '@sveltejs/kit';
import {
	api,
	ApiError,
	tryApi,
	type PublicProfile,
	type Workshop,
	type WorkshopService
} from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

// /messages/new?service=<id>: ask a workshop (its owner and admins) about a service.
// /messages/new?to=<handle>: write to a person.
export const load: PageServerLoad = async ({ locals, url }) => {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	const serviceId = Number(url.searchParams.get('service')) || 0;
	const to = (url.searchParams.get('to') ?? '').replace(/^@/, '').trim().toLowerCase();
	try {
		if (serviceId) {
			const r = await api<{ service: WorkshopService; workshop: Workshop }>(locals, `/v1/services/${serviceId}`);
			if (r.workshop.permissions.includes('edit_settings'))
				error(400, 'You answer for this workshop: this is one of its own services.');
			return { service: r.service, workshop: r.workshop, person: null };
		}
		if (to) {
			const p = await api<PublicProfile>(locals, `/v1/profiles/${encodeURIComponent(to)}`);
			if (p.is_me) error(400, 'You cannot send a message to yourself.');
			return { service: null, workshop: null, person: { handle: p.handle, display_name: p.display_name } };
		}
	} catch (err) {
		if (err instanceof ApiError && err.status === 404) error(404, err.body?.message ?? 'Not found');
		throw err;
	}
	redirect(303, '/messages');
};

export const actions: Actions = {
	default: async ({ request, locals, url, cookies }) => {
		const data = await request.formData();
		const body = String(data.get('body') ?? '').trim();
		const serviceId = Number(url.searchParams.get('service')) || 0;
		const to = (url.searchParams.get('to') ?? '').trim();
		if (!body) return fail(400, { body, error: 'Please write a message.' });
		const r = await tryApi(() =>
			api<{ id: number }>(locals, '/v1/conversations', {
				method: 'POST',
				body: serviceId ? { service_id: serviceId, body } : { to, body }
			})
		);
		if (!r.ok) return fail(r.status, { body, error: r.message });
		flash(cookies, 'Message sent.');
		redirect(303, `/messages/${r.value.id}`);
	}
};
