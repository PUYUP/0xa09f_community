/**
 * How a person is shown to others: the name they chose, else @handle.
 * Never their email (every member has a handle, a random one to start).
 */
export function personName(p: { display_name?: string; handle?: string }): string {
	return p.display_name || (p.handle ? '@' + p.handle : 'Someone');
}
