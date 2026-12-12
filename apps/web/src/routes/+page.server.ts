import { api, type FeedPage } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { feedQuery } from '#lib/server/feed.js';
import type { Actions, PageServerLoad } from './$types';

// The home page's feed: what happens across a09f (public workshops, "a09f
// members" ones when signed in, and one's own).
export const load: PageServerLoad = async ({ locals, url }) => {
	const feed = await api<FeedPage>(locals, `/v1/feed?${feedQuery(url)}`);
	return { feed };
};

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
