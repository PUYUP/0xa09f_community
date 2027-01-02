import { commentActions } from '#lib/server/comment-actions.js';
import { loadModel } from '#lib/server/model-pages.js';
import type { Actions, PageServerLoad } from './$types';

// A vehicle's model: its generations, and the vehicles that do not say theirs.
export const load: PageServerLoad = ({ locals, params }) => loadModel(locals, 'vehicle', params);

// Likes and comments on the entries shown, without leaving the page.
export const actions: Actions = { ...commentActions };
