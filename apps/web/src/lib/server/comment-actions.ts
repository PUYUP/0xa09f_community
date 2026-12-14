/**
 * Form actions for comments, the same on every page that shows them (an
 * entry's page, an item's Discussion tab, logbook lists): each form names its
 * item, entry and comment in hidden fields (asset_id, entry_id, comment_id;
 * post_id for a post's comments),
 * so one set of actions serves them all. Spread into a page's actions:
 *   export const actions = { ...commentActions, ... };
 */
import { fail, type Action } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';

const id = (data: FormData, key: string) => {
	const v = Number(data.get(key));
	return Number.isInteger(v) && v > 0 ? v : 0;
};
const on = (data: FormData) => data.get('on') !== '0'; // toggles: on=1 sets, on=0 clears
/** the API path of what the comments are on: a post, or an item */
const thread = (data: FormData) => (id(data, 'post_id') ? `/v1/posts/${id(data, 'post_id')}` : `/v1/assets/${id(data, 'asset_id')}`);

export type CommentFormState = { commentError?: string; commentFor?: number; body?: string };

/** a POST or DELETE on /v1/comments/:id/<what>, by the form's "on" */
const toggle =
	(what: string): Action =>
	async ({ request, locals }) => {
		const data = await request.formData();
		const cid = id(data, 'comment_id');
		const r = await tryApi(() => api(locals, `/v1/comments/${cid}/${what}`, { method: on(data) ? 'POST' : 'DELETE' }));
		if (!r.ok) return fail(r.status, { commentError: r.message, commentFor: cid } satisfies CommentFormState);
	};

export const commentActions: Record<string, Action> = {
	// A new comment (entry_id 0: the item's discussion), or a reply (parent_id).
	comment: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const body = String(data.get('body') ?? '').trim();
		const parent = id(data, 'parent_id');
		const photoKeys = data.getAll('photo_key').map(String).filter(Boolean);
		if (!body && !photoKeys.length) return fail(400, { commentError: 'Write something first.', commentFor: parent, body } satisfies CommentFormState);
		const r = await tryApi(() =>
			api(locals, `${thread(data)}/comments`, {
				method: 'POST',
				body: { entry_id: id(data, 'entry_id'), parent_id: parent, body, photo_keys: photoKeys }
			})
		);
		if (!r.ok) return fail(r.status, { commentError: r.message, commentFor: parent, body } satisfies CommentFormState);
		flash(cookies, parent ? 'Reply posted.' : 'Comment posted.');
	},

	editComment: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const cid = id(data, 'comment_id');
		const body = String(data.get('body') ?? '').trim();
		const r = await tryApi(() => api(locals, `/v1/comments/${cid}`, { method: 'PATCH', body: { body } }));
		if (!r.ok) return fail(r.status, { commentError: r.message, commentFor: cid, body } satisfies CommentFormState);
		flash(cookies, 'Comment saved.');
	},

	deleteComment: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const cid = id(data, 'comment_id');
		const r = await tryApi(() => api(locals, `/v1/comments/${cid}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { commentError: r.message, commentFor: cid } satisfies CommentFormState);
		flash(cookies, 'Comment deleted.');
	},

	likeComment: toggle('like'),
	// Marking what helped also solves the item's Help wanted (the API says so).
	helpedComment: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const cid = id(data, 'comment_id');
		const r = await tryApi(() => api<{ help_solved?: boolean } | null>(locals, `/v1/comments/${cid}/helped`, { method: on(data) ? 'POST' : 'DELETE' }));
		if (!r.ok) return fail(r.status, { commentError: r.message, commentFor: cid } satisfies CommentFormState);
		if (r.value?.help_solved) flash(cookies, 'Marked as helped. The help request is solved, well done!');
	},
	pinComment: toggle('pin'),

	hideComment: async (event) => {
		const result = await toggle('hide')(event);
		if (result) return result;
		flash(event.cookies, 'Done. Hidden comments show only to the workshop admins.');
	},

	reportComment: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const cid = id(data, 'comment_id');
		const reason = String(data.get('reason') ?? '').trim().slice(0, 500);
		const r = await tryApi(() => api(locals, `/v1/comments/${cid}/report`, { method: 'POST', body: { reason } }));
		if (!r.ok) return fail(r.status, { commentError: r.message, commentFor: cid } satisfies CommentFormState);
		flash(cookies, 'Thank you. The a09f team will look at it.');
	},

	// Mute a conversation (an entry's comments, or the discussion: entry_id 0).
	muteThread: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const mute = on(data);
		const r = await tryApi(() =>
			api(locals, `${thread(data)}/mute${id(data, 'post_id') ? '' : `?entry=${id(data, 'entry_id')}`}`, { method: mute ? 'PUT' : 'DELETE' })
		);
		if (!r.ok) return fail(r.status, { commentError: r.message } satisfies CommentFormState);
		flash(cookies, mute ? 'Muted. You will not get notifications from this conversation (unless someone @mentions you).' : 'Unmuted. You will get notifications from this conversation again.');
	},

	likePost: async ({ request, locals }) => {
		const data = await request.formData();
		const r = await tryApi(() => api(locals, `/v1/posts/${id(data, 'post_id')}/like`, { method: on(data) ? 'POST' : 'DELETE' }));
		if (!r.ok) return fail(r.status, { commentError: r.message } satisfies CommentFormState);
	},

	likeEntry: async ({ request, locals }) => {
		const data = await request.formData();
		const r = await tryApi(() =>
			api(locals, `/v1/assets/${id(data, 'asset_id')}/log/${id(data, 'entry_id')}/like`, { method: on(data) ? 'POST' : 'DELETE' })
		);
		if (!r.ok) return fail(r.status, { commentError: r.message } satisfies CommentFormState);
	}
};
