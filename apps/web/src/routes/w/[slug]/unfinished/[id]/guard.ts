import { error } from '@sveltejs/kit';

/** Calls from the quick log's page only (a header a form cannot send), signed in, a numeric id. */
export function guard(request: Request, locals: App.Locals, id: string) {
	if (request.headers.get('x-a09f-draft') !== '1') error(403, 'Forbidden');
	if (!locals.accessToken) error(401, 'Please log in again.');
	if (!/^\d{1,18}$/.test(id)) error(404, 'Not found');
}
