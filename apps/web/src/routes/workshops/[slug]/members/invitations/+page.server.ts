import { redirect } from '@sveltejs/kit';
import { inviteToWorkshop, revokeInvitation } from '#lib/server/workshop-actions.js';
import type { Actions, PageServerLoad } from './$types';

// Only people who manage members see pending invitations.
export const load: PageServerLoad = async ({ parent, params }) => {
	const { workshop } = await parent();
	if (!workshop.permissions.includes('manage_members')) redirect(303, `/workshops/${params.slug}/members`);
};

export const actions: Actions = { invite: inviteToWorkshop, revoke: revokeInvitation };
