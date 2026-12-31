import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';

/** A PDF the API makes, handed on for download with its name. Whoever may not see it: not found. */
export async function pdfResponse(locals: App.Locals, path: string): Promise<Response> {
	if (!locals.accessToken) error(404, 'Not found');
	const res = await fetch(`${API_URL}${path}`, { headers: { Authorization: `Bearer ${locals.accessToken}` } });
	if (!res.ok) error(res.status === 401 || res.status === 403 ? 404 : res.status, res.status >= 500 ? 'The PDF could not be made. Please try again.' : 'Not found');
	return new Response(res.body, {
		headers: {
			'content-type': 'application/pdf',
			'content-disposition': res.headers.get('content-disposition') ?? 'attachment',
			'cache-control': 'private, no-store'
		}
	});
}
