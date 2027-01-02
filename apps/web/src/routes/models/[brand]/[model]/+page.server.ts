import { commentActions } from '#lib/server/comment-actions.js';
import { loadModel } from '#lib/server/model-pages.js';
import type { Actions, PageServerLoad } from './$types';

// A device model across workshops: anyone may read it (what they may see).
export const load: PageServerLoad = ({ locals, params }) => loadModel(locals, 'electronics', params);

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
