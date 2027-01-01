import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';
import type { ApiErrorBody } from '#lib/server/api.js';

/**
 * A file the API makes (a PDF, a ZIP), handed on for download with its name
 * as it comes in. Whoever may not see it: not found. `failed` can answer a
 * refusal in another way (it throws).
 */
export async function download(locals: App.Locals, path: string, failed?: (message: string) => never): Promise<Response> {
	if (!locals.accessToken) error(404, 'Not found');
	const res = await fetch(`${API_URL}${path}`, { headers: { Authorization: `Bearer ${locals.accessToken}` } });
	if (!res.ok) {
		const body = failed ? ((await res.json().catch(() => null)) as ApiErrorBody | null) : null;
		if (res.status === 401 || res.status === 403 || res.status === 404) error(404, 'Not found');
		failed?.((res.status !== 500 && body?.message) || 'The file could not be made. Please try again.');
		error(res.status, res.status >= 500 ? 'The file could not be made. Please try again.' : 'Not found');
	}
	return new Response(res.body, {
		headers: {
			'content-type': res.headers.get('content-type') ?? 'application/octet-stream',
			'content-disposition': res.headers.get('content-disposition') ?? 'attachment',
			'x-content-type-options': 'nosniff',
			'cache-control': 'private, no-store'
		}
	});
}
