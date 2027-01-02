/**
 * A form sent without a connection would end on an error page, with what was
 * typed gone. It is not sent then: a message says so, and everything stays.
 */
import { toast } from 'svelte-sonner';

/** Starts it for the whole page; returns the function that stops it. */
export function holdFormsOffline(): () => void {
	const onSubmit = (e: SubmitEvent) => {
		const form = e.target;
		if (navigator.onLine || !(form instanceof HTMLFormElement) || form.method !== 'post') return;
		e.preventDefault();
		e.stopImmediatePropagation();
		toast.error('No connection. Nothing was sent: what you wrote is still here. Try again when you are connected.');
	};
	document.addEventListener('submit', onSubmit, true);
	return () => document.removeEventListener('submit', onSubmit, true);
}
