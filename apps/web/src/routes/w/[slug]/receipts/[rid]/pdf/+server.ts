/** A receipt as a PDF, for the workshop's people: GET -> the file, named after the day and the shop. */
import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';
import { workshopApi } from '#lib/server/api.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ locals, params }) => {
	if (!locals.accessToken || !/^\d{1,18}$/.test(params.rid)) error(404, 'Not found');
	const res = await fetch(`${API_URL}${workshopApi(params.slug)}/receipts/${params.rid}/pdf`, { headers: { Authorization: `Bearer ${locals.accessToken}` } });
	if (!res.ok) error(res.status === 401 || res.status === 403 ? 404 : res.status, res.status >= 500 ? 'The PDF could not be made. Please try again.' : 'Not found');
	return new Response(res.body, {
		headers: {
			'content-type': 'application/pdf',
			'content-disposition': res.headers.get('content-disposition') ?? 'attachment; filename="receipt.pdf"',
			'cache-control': 'private, no-store'
		}
	});
};
