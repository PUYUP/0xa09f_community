/**
 * Role names and descriptions for the UI, plus the ranking used to decide
 * which controls to show. The Go API (internal/workshop/policy.go) enforces
 * the real rules; this only avoids showing buttons that would be refused.
 */
export type Role = 'owner' | 'admin' | 'member' | 'viewer';

const RANK: Record<Role, number> = { owner: 4, admin: 3, member: 2, viewer: 1 };

export const ROLES: { value: Role; label: string; description: string }[] = [
	{ value: 'owner', label: 'Owner', description: 'Full control, including deleting the workshop.' },
	{ value: 'admin', label: 'Admin', description: 'Edits settings and manages people.' },
	{ value: 'member', label: 'Member', description: 'Adds and edits assets and log books.' },
	{ value: 'viewer', label: 'Viewer', description: 'Can look, but cannot change anything.' }
];

export const roleLabel = (r: Role) => ROLES.find((x) => x.value === r)?.label ?? r;

/** Roles `actor` may hand out (invite or assign): strictly below its own. */
export function assignableRoles(actor: Role | null) {
	if (!actor || RANK[actor] < RANK.admin) return [];
	return ROLES.filter((r) => r.value !== 'owner' && RANK[r.value] < RANK[actor]);
}

/** Whether `actor` may change or remove someone with role `target`. */
export function canManage(actor: Role | null, target: Role) {
	return !!actor && RANK[actor] >= RANK.admin && RANK[actor] > RANK[target];
}

export const VISIBILITY = [
	{ value: 'private', label: 'Private', description: 'Only members of this workshop can see it.' },
	{ value: 'members', label: 'a09f members', description: 'Anyone signed in to a09f can see it.' },
	{ value: 'public', label: 'Public', description: 'Anyone with the link can see it, even signed out.' }
] as const;

export const visibilityLabel = (v: string) => VISIBILITY.find((x) => x.value === v)?.label ?? v;
