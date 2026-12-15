import { redirect } from '@sveltejs/kit';
import { api, type ConversationSummary } from '#lib/server/api.js';
import { timeAgo } from '#lib/format.js';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ locals, url }) => {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	// A page at a time: ?before=<id> shows the ones older than it.
	const before = Number(url.searchParams.get('before')) || 0;
	const r = await api<{ conversations: ConversationSummary[]; has_more: boolean }>(
		locals,
		`/v1/conversations${before ? `?before=${before}` : ''}`
	);
	// "5 minutes ago" on the server, so the page renders the same everywhere.
	return {
		conversations: r.conversations.map((c) => ({ ...c, ago: timeAgo(c.last_message_at) })),
		hasMore: r.has_more,
		paged: before > 0
	};
};
