import { redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, type WorkshopInvitation, workshopApi } from '#lib/server/api.js';
import { inviteToWorkshop, revokeInvitation } from '#lib/server/workshop-actions.js';
import type { Actions, PageServerLoad } from './$types';

// Pending invitations: only for people who manage members. Its own URL so the
// list can take ?page=N later without touching the People tab.
export const load: PageServerLoad = async ({ locals, params, parent }) => {
	const { workshop } = await parent();
	if (!workshop.permissions.includes('manage_members')) redirect(303, `/workshops/${params.slug}/members`);
	try {
		const r = await api<{ invitations: WorkshopInvitation[] }>(locals, `${workshopApi(params.slug)}/invitations`);
		return { invitations: r.invitations };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

export const actions: Actions = { invite: inviteToWorkshop, revoke: revokeInvitation };
