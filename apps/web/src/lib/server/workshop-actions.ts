import { workshopApi } from '#lib/server/api.js';
/** Workshop form actions used on more than one page. */
import { fail, redirect, type Action } from '@sveltejs/kit';
import { api, tryApi } from './api.js';
import { flash } from './flash.js';

function field(data: FormData, key: string) {
	const v = data.get(key);
	return typeof v === 'string' ? v.trim() : '';
}

/** What the invite card reads back (error, the typed email, success). */
export type InviteResult = { invite: true; email?: string; invited?: string; error?: string };

/** Leave the workshop (any role except owner). Content you made stays. */
export const leaveWorkshop: Action = async ({ request, locals, params, cookies }) => {
	const name = String((await request.formData()).get('workshop_name') ?? '').trim() || 'the workshop';
	const me = await api<{ user_id: number }>(locals, '/v1/me');
	const r = await tryApi(() =>
		api(locals, `${workshopApi(params.slug)}/members/${me.user_id}`, { method: 'DELETE' })
	);
	if (!r.ok) return fail(r.status, { error: r.message });
	flash(cookies, `You left ${name}. What you made there stays, credited to you.`);
	redirect(303, '/workshops');
};

/** Invite by email (the dialog sits on both People tabs). */
export const inviteToWorkshop: Action = async ({ request, locals, params, cookies }) => {
	const data = await request.formData();
	const email = field(data, 'email');
	const role = field(data, 'role');
	if (!email) return fail(400, { invite: true, email, error: 'Enter the email address to invite.' } satisfies InviteResult);
	const r = await tryApi(() =>
		api(locals, `${workshopApi(params.slug)}/invitations`, { method: 'POST', body: { email, role } })
	);
	if (!r.ok) return fail(r.status, { invite: true, email, error: r.message } satisfies InviteResult);
	flash(cookies, `Invitation sent to ${email}.`);
	return { invite: true, invited: email } satisfies InviteResult;
};

/** Cancel a pending invitation. */
export const revokeInvitation: Action = async ({ request, locals, params, cookies }) => {
	const data = await request.formData();
	const id = Number(field(data, 'id'));
	const r = await tryApi(() => api(locals, `${workshopApi(params.slug)}/invitations/${id}`, { method: 'DELETE' }));
	if (!r.ok) return fail(r.status, { error: r.message });
	flash(cookies, `Invitation for ${field(data, 'email') || 'that email'} cancelled.`);
};
