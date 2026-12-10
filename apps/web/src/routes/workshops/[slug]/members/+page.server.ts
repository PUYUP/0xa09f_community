import { fail, redirect } from '@sveltejs/kit';
import {
	api,
	rethrowAsPageError,
	tryApi,
	type WorkshopInvitation,
	type WorkshopMember
} from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { roleLabel, type Role } from '#lib/workshop-roles.js';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, params, parent }) => {
	const { workshop } = await parent();
	if (!workshop.my_role) redirect(303, `/workshops/${params.slug}`);
	const base = `/v1/workshops/${params.slug}`;
	try {
		const [members, invitations] = await Promise.all([
			api<{ members: WorkshopMember[] }>(locals, `${base}/members`),
			workshop.permissions.includes('manage_members')
				? api<{ invitations: WorkshopInvitation[] }>(locals, `${base}/invitations`)
				: Promise.resolve({ invitations: [] as WorkshopInvitation[] })
		]);
		return { members: members.members, invitations: invitations.invitations };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

type Result = { error?: string; invite?: boolean; email?: string; invited?: string };

export const actions: Actions = {
	invite: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const email = field(data, 'email');
		const role = field(data, 'role');
		if (!email) return fail(400, { invite: true, email, error: 'Enter the email address to invite.' } satisfies Result);
		const r = await tryApi(() =>
			api(locals, `/v1/workshops/${params.slug}/invitations`, { method: 'POST', body: { email, role } })
		);
		if (!r.ok) return fail(r.status, { invite: true, email, error: r.message } satisfies Result);
		flash(cookies, `Invitation sent to ${email}.`);
		return { invite: true, invited: email } satisfies Result;
	},

	revoke: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const id = Number(field(data, 'id'));
		const r = await tryApi(() => api(locals, `/v1/workshops/${params.slug}/invitations/${id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message } satisfies Result);
		flash(cookies, `Invitation for ${field(data, 'email') || 'that email'} cancelled.`);
	},

	role: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const userId = Number(field(data, 'user_id'));
		const role = field(data, 'role');
		const r = await tryApi(() =>
			api(locals, `/v1/workshops/${params.slug}/members/${userId}`, { method: 'PATCH', body: { role } })
		);
		if (!r.ok) return fail(r.status, { error: r.message } satisfies Result);
		flash(cookies, `${field(data, 'name') || 'Their'} role is now ${roleLabel(role as Role)}.`);
	},

	remove: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const userId = Number(field(data, 'user_id'));
		const r = await tryApi(() => api(locals, `/v1/workshops/${params.slug}/members/${userId}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message } satisfies Result);
		flash(cookies, `${field(data, 'name') || 'They'} can no longer access this workshop.`);
	},

	leave: async ({ request, locals, params, cookies }) => {
		const name = field(await request.formData(), 'workshop_name') || 'the workshop';
		const me = await api<{ user_id: number }>(locals, '/v1/me');
		const r = await tryApi(() =>
			api(locals, `/v1/workshops/${params.slug}/members/${me.user_id}`, { method: 'DELETE' })
		);
		if (!r.ok) return fail(r.status, { error: r.message } satisfies Result);
		flash(cookies, `You left ${name}.`);
		redirect(303, '/workshops');
	},

	transfer: async ({ request, locals, params, cookies }) => {
		const userId = Number(field(await request.formData(), 'user_id'));
		if (!userId) return fail(400, { error: 'Choose who will become the owner.' } satisfies Result);
		const r = await tryApi(() =>
			api(locals, `/v1/workshops/${params.slug}/transfer`, { method: 'POST', body: { user_id: userId } })
		);
		if (!r.ok) return fail(r.status, { error: r.message } satisfies Result);
		flash(cookies, 'Ownership transferred. You are now an admin of this workshop.');
	}
};
