/**
 * Shared by the People tabs (/members and /members/invitations): the counts
 * in the tab labels need both lists. When lists get paginated, each tab will
 * load its own page (?page=N) and only the totals stay here.
 */
import { redirect } from '@sveltejs/kit';
import {
	api,
	rethrowAsPageError,
	type WorkshopInvitation,
	type WorkshopMember
} from '#lib/server/api.js';
import type { LayoutServerLoad } from './$types';

export const load: LayoutServerLoad = async ({ locals, params, parent }) => {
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
