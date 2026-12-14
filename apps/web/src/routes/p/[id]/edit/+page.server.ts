import { error, fail, redirect } from '@sveltejs/kit';
import { api, rethrowAsPageError, tryApi, type Post } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { postPhotos } from '#lib/server/post-form.js';
import type { Actions, PageServerLoad } from './$types';

// Editing a post: its author only (the caption, and its photos: add, remove, order, captions).
export const load: PageServerLoad = async ({ locals, params, url }) => {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname)}`);
	if (!/^\d{1,18}$/.test(params.id)) error(404, 'Post not found.');
	try {
		const post = await api<Post>(locals, `/v1/posts/${params.id}`);
		if (!post.can_edit) error(403, 'Only its author can change a post.');
		return { post };
	} catch (err) {
		rethrowAsPageError(err);
	}
};

export const actions: Actions = {
	default: async ({ request, locals, params, cookies }) => {
		const data = await request.formData();
		const caption = String(data.get('caption') ?? '').trim();
		const photos = postPhotos(data);
		if (!photos.length) return fail(400, { error: 'A post needs at least one photo.', caption });
		const r = await tryApi(() => api(locals, `/v1/posts/${params.id}`, { method: 'PATCH', body: { caption, photos } }));
		if (!r.ok) return fail(r.status, { error: r.message, caption });
		flash(cookies, 'Post saved.');
		redirect(303, `/p/${params.id}`);
	}
};
