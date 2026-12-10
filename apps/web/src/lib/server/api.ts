/**
 * Server-side client for the Go API. SvelteKit is just one client of /v1;
 * business rules belong in Go, not here.
 */
import { API_URL } from '$app/env/private';

export class ApiError extends Error {
	constructor(
		public status: number,
		public body: unknown
	) {
		super(`API ${status}`);
	}
}

export async function api<T>(
	locals: App.Locals,
	path: string,
	init: { method?: string; body?: unknown } = {}
): Promise<T> {
	const headers: Record<string, string> = { Accept: 'application/json' };
	if (locals.accessToken) headers['Authorization'] = `Bearer ${locals.accessToken}`;
	if (init.body !== undefined) headers['Content-Type'] = 'application/json';

	const res = await fetch(`${API_URL}${path}`, {
		method: init.method ?? 'GET',
		headers,
		body: init.body === undefined ? undefined : JSON.stringify(init.body)
	});
	const body = res.headers.get('content-type')?.includes('application/json') ? await res.json() : null;
	if (!res.ok) throw new ApiError(res.status, body);
	return body as T;
}

export type Me = {
	user_id: number;
	email: string;
	handle: string | null;
	display_name: string;
	bio: string;
	staff: boolean;
	created_at: string;
};
