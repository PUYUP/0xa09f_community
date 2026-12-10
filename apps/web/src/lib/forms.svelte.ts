/**
 * A `use:enhance` callback that tracks whether the form is submitting, so
 * buttons can say "Sending…" and refuse double clicks.
 */
export function pendingSubmit() {
	let pending = $state(false);
	return {
		get pending() {
			return pending;
		},
		submit: () => {
			pending = true;
			return async ({ update }: { update: () => Promise<void> }) => {
				await update();
				pending = false;
			};
		}
	};
}
