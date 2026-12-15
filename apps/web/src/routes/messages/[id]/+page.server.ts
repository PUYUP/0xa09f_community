import { fail, redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, tryApi, type Conversation, type Message } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

const when = (iso: string) =>
	new Date(iso).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC' }) + ' UTC';

export const load: PageServerLoad = async ({ locals, params, url }) => {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname)}`);
	const id = Number(params.id);
	if (!Number.isInteger(id) || id <= 0) redirect(303, '/messages');
	// ?before=<message id>: older messages.
	const before = Number(url.searchParams.get('before')) || 0;
	try {
		const c = await api<Conversation>(locals, `/v1/conversations/${id}${before ? `?before=${before}` : ''}`);
		// Oldest first on the page, with the time worked out on the server.
		const messages = c.messages
			.slice()
			.reverse()
			.map((m: Message) => ({ ...m, when: when(m.created_at) }));
		return { conversation: { ...c, messages }, paged: before > 0 };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

export const actions: Actions = {
	reply: async ({ request, locals, params }) => {
		const body = String((await request.formData()).get('body') ?? '').trim();
		if (!body) return fail(400, { body, error: 'Please write a message.' });
		const r = await tryApi(() =>
			api(locals, `/v1/conversations/${Number(params.id)}/messages`, { method: 'POST', body: { body } })
		);
		if (!r.ok) return fail(r.status, { body, error: r.message });
		return { sent: true };
	},

	block: async ({ request, locals, params, cookies }) => {
		const name = String((await request.formData()).get('name') ?? '') || 'They';
		const r = await tryApi(() => api(locals, `/v1/conversations/${Number(params.id)}/block`, { method: 'PUT' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, `${name} is blocked. Their messages are no longer delivered to you.`);
	},

	unblock: async ({ request, locals, params, cookies }) => {
		const name = String((await request.formData()).get('name') ?? '') || 'They';
		const r = await tryApi(() => api(locals, `/v1/conversations/${Number(params.id)}/block`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, `${name} is unblocked and can write to you again.`);
	}
};

