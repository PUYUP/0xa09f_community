import { fail } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { inviteToWorkshop, leaveWorkshop } from '#lib/server/workshop-actions.js';
import { roleLabel, type Role } from '#lib/workshop-roles.js';
import type { Actions } from './$types';

// The member list and counts are loaded by +layout.server.ts.

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

export const actions: Actions = {
	invite: inviteToWorkshop,

	role: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const userId = Number(field(data, 'user_id'));
		const role = field(data, 'role');
		const r = await tryApi(() =>
			api(locals, `/v1/workshops/${params.slug}/members/${userId}`, { method: 'PATCH', body: { role } })
		);
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, `${field(data, 'name') || 'Their'} role is now ${roleLabel(role as Role)}.`);
	},

	remove: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const userId = Number(field(data, 'user_id'));
		const r = await tryApi(() => api(locals, `/v1/workshops/${params.slug}/members/${userId}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, `${field(data, 'name') || 'They'} can no longer access this workshop.`);
	},

	leave: leaveWorkshop,

	transfer: async ({ request, locals, params, cookies }) => {
		const userId = Number(field(await request.formData(), 'user_id'));
		if (!userId) return fail(400, { error: 'Choose who will become the owner.' });
		const r = await tryApi(() =>
			api(locals, `/v1/workshops/${params.slug}/transfer`, { method: 'POST', body: { user_id: userId } })
		);
		if (!r.ok) return fail(r.status, { error: r.message });
		flash(cookies, 'Ownership transferred. You are now an admin of this workshop.');
	}
};
