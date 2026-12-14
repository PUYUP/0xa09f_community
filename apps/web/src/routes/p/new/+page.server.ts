import { fail, redirect } from '@sveltejs/kit';
import { api, tryApi } from '#lib/server/api.js';
import { flash } from '#lib/server/flash.js';
import { postPhotos } from '#lib/server/post-form.js';
import type { Actions, PageServerLoad } from './$types';

type Target = { slug: string; name: string; visibility: string };

// Sharing photos: on one's profile, or in a workshop one adds to.
export const load: PageServerLoad = async ({ locals, url }) => {
	if (!locals.accessToken) redirect(303, `/login?next=${encodeURIComponent(url.pathname + url.search)}`);
	const { workshops } = await api<{ workshops: Target[] }>(locals, '/v1/me/post-targets');
	const asked = url.searchParams.get('workshop') ?? '';
	return { workshops, workshop: workshops.some((w) => w.slug === asked) ? asked : '' };
};

export const actions: Actions = {
	default: async ({ request, locals, cookies }) => {
		const data = await request.formData();
		const caption = String(data.get('caption') ?? '').trim();
		const workshop = String(data.get('workshop') ?? '');
		const photos = postPhotos(data).filter((p) => p.key);
		if (!photos.length) return fail(400, { error: 'Add at least one photo.', caption, workshop });
		const r = await tryApi(() =>
			api<{ id: number }>(locals, '/v1/posts', {
				method: 'POST',
				body: { caption, workshop, photo_keys: photos.map((p) => p.key), photo_captions: photos.map((p) => p.caption) }
			})
		);
		if (!r.ok) return fail(r.status, { error: r.message, caption, workshop });
		flash(cookies, 'Shared.');
		redirect(303, `/p/${r.value.id}`);
	}
};
