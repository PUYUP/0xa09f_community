/**
 * How a person is shown to others: the name they chose, else @handle.
 * Never their email (every member has a handle, a random one to start).
 */
export function personName(p: { display_name?: string; handle?: string }): string {
	return p.display_name || (p.handle ? '@' + p.handle : 'Someone');
}

/** The random handle every member starts with (services/api randomHandle). */
export const isStarterHandle = (handle: string) => /^user_[a-z0-9]{8}$/.test(handle);

/**
 * "Marco Reps · @marcoreps" under a workshop's name. Names can repeat, a
 * handle cannot, so the handle is added whenever a name is shown.
 */
export function ownerLabel(w: { owner_name?: string; owner_handle?: string }): string {
	const name = w.owner_name ?? '';
	if (!w.owner_handle || name === '@' + w.owner_handle) return name;
	return `${name} · @${w.owner_handle}`;
}
