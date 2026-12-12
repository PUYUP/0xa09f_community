import { api, type FeedPage, type HelpPage } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { feedQuery } from '#lib/server/feed.js';
import type { Actions, PageServerLoad } from './$types';

// The home page: who needs help (the newest few) and the feed: what happens across a09f (public workshops, "a09f
// members" ones when signed in, and one's own).
export const load: PageServerLoad = async ({ locals, url }) => {
	const [feed, help] = await Promise.all([api<FeedPage>(locals, `/v1/feed?${feedQuery(url)}`), api<HelpPage>(locals, '/v1/help')]);
	return { feed, help: { items: help.items.slice(0, 3), total: help.total } };
};

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
