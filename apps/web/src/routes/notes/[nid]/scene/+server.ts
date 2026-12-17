/** A drawing's scene, to change it (who drew it): GET -> the Excalidraw JSON. */
import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params }) => {
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(params.nid)) error(404, 'Not found');
	const res = await fetch(`${API_URL}/v1/notes/${params.nid}/scene`, { headers: { Authorization: `Bearer ${locals.accessToken}` } });
	if (!res.ok) error(res.status === 403 ? 404 : res.status, 'Not found');
	return new Response(res.body, { headers: { 'content-type': 'application/json', 'cache-control': 'private, no-store' } });
};
