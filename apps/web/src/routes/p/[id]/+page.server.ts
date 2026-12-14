import { error, fail, redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, tryApi, type Post } from '#lib/server/api.js';
import { commentActions } from '#lib/server/comment-actions.js';
import { flash } from '#lib/server/flash.js';
import type { Actions, PageServerLoad } from './$types';

// A post: everyone sees one on a profile; a workshop's, as the workshop is.
export const load: PageServerLoad = async ({ locals, params, url }) => {
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Post not found.');
	try {
		const sort = url.searchParams.get('sort') === 'new' ? '?sort=new' : '';
		const post = await api<Post>(locals, `/v1/posts/${params.id}${sort}`);
		return { post };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

export const actions: Actions = {
	...commentActions,

	editPost: async ({ request, locals, params, cookies }) => {
		const caption = String((await request.formData()).get('caption') ?? '').trim();
		const r = await tryApi(() => api(locals, `/v1/posts/${params.id}`, { method: 'PATCH', body: { caption } }));
		if (!r.ok) return fail(r.status, { postError: r.message, caption });
		flash(cookies, 'Post saved.');
	},

	deletePost: async ({ locals, params, cookies }) => {
		const post = await tryApi(() => api<Post>(locals, `/v1/posts/${params.id}`));
		const r = await tryApi(() => api(locals, `/v1/posts/${params.id}`, { method: 'DELETE' }));
		if (!r.ok) return fail(r.status, { postError: r.message });
		flash(cookies, 'Post deleted.');
		redirect(303, post.ok ? `/u/${post.value.author.handle}` : '/');
	},

	reportPost: async ({ request, locals, params, cookies }) => {
		const reason = String((await request.formData()).get('reason') ?? '').trim().slice(0, 500);
		const r = await tryApi(() => api(locals, `/v1/posts/${params.id}/report`, { method: 'POST', body: { reason } }));
		if (!r.ok) return fail(r.status, { postError: r.message });
		flash(cookies, 'Thank you. The a09f team will look at it.');
	}
};
