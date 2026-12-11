/**
 * Server-side client for the Go API. SvelteKit is just one client of /v1;
 * business rules belong in Go, not here.
 */
import { error } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';

/** The API's error body: {"error": "machine_code", "message": "Sentence."} */
/** `field` names the form field at fault, when there is one. */
export type ApiErrorBody = { error?: string; message?: string; field?: string };

export class ApiError extends Error {
	constructor(
		public status: number,
		public body: ApiErrorBody | null
	) {
		super(body?.message ?? `API ${status}`);
	}
}

/**
 * `/v1/workshops/{slug}` with the slug encoded: a slug taken from the URL can
 * never point the call at a different API path (e.g. one containing "../").
 */
export const workshopApi = (slug: string | undefined) => `/v1/workshops/${encodeURIComponent(slug ?? '')}`;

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
	if (!res.ok) throw new ApiError(res.status, body as ApiErrorBody | null);
	return body as T;
}

/**
 * For form actions: run an API call and report an API refusal (4xx) as a
 * value instead of an exception, so the action can `fail()` with the API's
 * own message. Server errors (5xx) still throw.
 */
export async function tryApi<T>(
	call: () => Promise<T>
): Promise<{ ok: true; value: T } | { ok: false; status: number; message: string; field?: string }> {
	try {
		return { ok: true, value: await call() };
	} catch (err) {
		if (err instanceof ApiError && err.status < 500) {
			return { ok: false, status: err.status, message: err.body?.message ?? 'That did not work. Please try again.', field: err.body?.field };
		}
		throw err;
	}
}

/** For load functions: API 400/403/404 become the matching error page. */
export function rethrowAsPageError(err: unknown): never {
	if (err instanceof ApiError && (err.status === 404 || err.status === 403 || err.status === 400)) {
		error(err.status, err.body?.message ?? 'Not found');
	}
	throw err;
}

export type Me = {
	user_id: number;
	email: string;
	handle: string;
	display_name: string;
	bio: string;
	staff: boolean;
	created_at: string;
};

export type Role = 'owner' | 'admin' | 'member' | 'viewer';
export type Visibility = 'private' | 'members' | 'public';
export type Permission =
	| 'view'
	| 'edit_content'
	| 'edit_settings'
	| 'manage_members'
	| 'transfer_ownership'
	| 'delete'
	| 'leave';

export type Workshop = {
	slug: string;
	name: string;
	description: string;
	visibility: Visibility;
	created_at: string;
	my_role: Role | null;
	permissions: Permission[];
	member_count?: number;
	/** null: show the initials badge */
	logo_url: string | null;
	/** only for people who manage members */
	pending_invitations?: number;
	/** Display name, @handle, or (for members) email; omitted if nothing may be shown. */
	owner_name?: string;
	/** set when the owner has a handle: link to /u/{handle} */
	owner_handle?: string;
};

export type WorkshopMember = {
	user_id: number;
	display_name: string;
	handle: string;
	role: Role;
	joined_at: string;
	is_me: boolean;
};

export type WorkshopInvitation = {
	id: number;
	email: string;
	role: Exclude<Role, 'owner'>;
	created_at: string;
	expires_at: string;
	invited_by_handle: string;
	invited_by_name: string;
};

export type MyInvitation = {
	id: number;
	role: Exclude<Role, 'owner'>;
	created_at: string;
	expires_at: string;
	workshop_slug: string;
	workshop_name: string;
	invited_by_handle: string;
	invited_by_name: string;
};

/** One line in the notification list; grouped lines carry several ids. */
export type NotificationItem = {
	ids: number[];
	kind: string;
	text: string;
	url: string;
	actor_name: string;
	count: number;
	created_at: string;
	read: boolean;
};

export type NotificationSetting = {
	kind: string;
	label: string;
	description: string;
	email_available: boolean;
	email_enabled: boolean;
	email_locked: boolean;
};

/** GET /v1/profiles/{handle}: what anyone may see about a person. */
export type PublicProfile = {
	handle: string;
	display_name: string;
	bio: string;
	joined_at: string;
	is_me: boolean;
	workshops: Workshop[];
};
