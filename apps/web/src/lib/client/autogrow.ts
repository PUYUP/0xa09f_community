/**
 * Every textarea grows with its text (no scrolling inside a small box).
 *
 * Its `rows` is the least height; past 60% of the screen it scrolls, so the
 * form's buttons stay in view. A textarea marked `data-no-autogrow` keeps its
 * own size. Sized when typed in, focused, shown (dialogs, editors opening)
 * and when its form is reset after posting.
 */
export function grow(el: HTMLTextAreaElement) {
	if (el.hasAttribute('data-no-autogrow') || !el.isConnected) return;
	const max = Math.round(window.innerHeight * 0.6);
	el.style.height = 'auto';
	const border = el.offsetHeight - el.clientHeight;
	const want = el.scrollHeight + border;
	el.style.height = `${Math.min(want, max)}px`;
	el.style.overflowY = want > max ? 'auto' : 'hidden';
}

const growAll = (root: Document | Element) => root.querySelectorAll('textarea').forEach(grow);

/** Starts it for the whole page; returns the function that stops it. */
export function autogrowTextareas(): () => void {
	const onInput = (e: Event) => {
		if (e.target instanceof HTMLTextAreaElement) grow(e.target);
	};
	// After a reset the browser puts the old values back only once the event is over.
	const onReset = (e: Event) => {
		const form = e.target;
		if (form instanceof HTMLFormElement) setTimeout(() => growAll(form), 0);
	};
	// Textareas that appear later: a dialog, an editor, a reply box.
	let queued = false;
	const observer = new MutationObserver((records) => {
		if (queued) return;
		if (!records.some((r) => [...r.addedNodes].some((n) => n instanceof Element && (n.tagName === 'TEXTAREA' || n.querySelector('textarea'))))) return;
		queued = true;
		requestAnimationFrame(() => {
			queued = false;
			growAll(document);
		});
	});
	document.addEventListener('input', onInput, true);
	document.addEventListener('focusin', onInput, true);
	document.addEventListener('reset', onReset, true);
	observer.observe(document.body, { childList: true, subtree: true });
	growAll(document);
	return () => {
		document.removeEventListener('input', onInput, true);
		document.removeEventListener('focusin', onInput, true);
		document.removeEventListener('reset', onReset, true);
		observer.disconnect();
	};
}
