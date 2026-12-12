/**
 * Keep the page where it is after a form is sent.
 *
 * A form posting to `?/name` (an action on this page) lands, like a native
 * form, on the action's address without `?/name`: the page's own query (the
 * open tab, a filter, a sort) would be lost, e.g. a comment posted in the
 * Discuss tab would show the Logbook tab. Just before such a form is sent,
 * its action gets the page's query too (`?tab=discussion&/comment`), so the
 * page stays on the same tab. Actions that should take the user elsewhere
 * (adding a part, a tool, a repair, a project) redirect on the server.
 *
 * Returns the function that stops it.
 */
export function keepQueryOnSubmit(): () => void {
	const onSubmit = (e: SubmitEvent) => {
		const form = e.target;
		if (!(form instanceof HTMLFormElement)) return;
		const submitter = e.submitter;
		const el: Element = submitter?.hasAttribute('formaction') ? submitter : form;
		const attr = el === form ? 'action' : 'formaction';
		const raw = el.getAttribute(attr);
		if (!raw?.startsWith('?/')) return;

		const query = new URLSearchParams(location.search);
		for (const key of [...query.keys()]) if (key.startsWith('/')) query.delete(key);
		const kept = query.toString();
		if (!kept) return;

		el.setAttribute(attr, `?${kept}&${raw.slice(1)}`);
		// SvelteKit's enhance and the browser read the address during this event.
		setTimeout(() => el.setAttribute(attr, raw), 0);
	};
	// Capture: before the form's own (enhance) listener reads its action.
	document.addEventListener('submit', onSubmit, true);
	return () => document.removeEventListener('submit', onSubmit, true);
}
