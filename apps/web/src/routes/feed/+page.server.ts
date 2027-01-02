import { api, type FeedPage } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { withField } from '#lib/server/field.js';
import { feedQuery } from '#lib/server/feed.js';
import type { Actions, PageServerLoad } from './$types';

// The whole feed as a page ("See all activity" from the home page): what happens across a09f, newest first,
// ?show= and ?before= as on the home page. Fetches from "Show older" get JSON from +server.ts instead.
export const load: PageServerLoad = async ({ locals, url }) => {
	return { feed: await api<FeedPage>(locals, `/v1/feed?${withField(locals, feedQuery(url))}`) };
};

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
