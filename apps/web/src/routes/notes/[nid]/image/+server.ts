/** A note's photo itself, to draw on it (who added it): GET -> the JPEG. Same site, so the editor may read it. */
import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.nid)) error(404, 'Not found');
	const res = await fetch(`${API_URL}/v1/notes/${params.nid}/image`, { headers: { Authorization: `Bearer ${locals.accessToken}` } });
	if (!res.ok) error(res.status === 403 ? 404 : res.status, 'Not found');
	return new Response(res.body, { headers: { 'content-type': 'image/jpeg', 'cache-control': 'private, no-store' } });
};
