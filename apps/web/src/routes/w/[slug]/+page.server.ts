import { api, workshopApi, type FeedPage } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { feedQuery } from '#lib/server/feed.js';
import type { Actions, PageServerLoad } from './$types';

// The Feed: what happened in the workshop, newest first (?show=, ?before=).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	const feed = await api<FeedPage>(locals, `${workshopApi(params.slug)}/feed?${feedQuery(url)}`);
	return { feed };
};

// Likes and comments on the entries shown, without leaving the Feed.
export const actions: Actions = { ...commentActions };
