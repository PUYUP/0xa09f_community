<!--
  Shows that something is happening after every submit and while a page
  loads, for every form on the site (no form has to opt in):
  - the pressed button gets a spinner instead of its icon and cannot be
    pressed again (data-loading, styled in layout.css), its form aria-busy;
  - a thin bar runs along the top of the window while a form is being sent
    (also the ones that save by themselves, without a button) or a page loads.
  A form's request is known by SvelteKit's x-sveltekit-action header, so the
  spinner stops exactly when the answer is in (or, after a redirect, when the
  next page is shown). Forms sent without JavaScript reload the page anyway.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { afterNavigate, invalidateAll } from '$app/navigation';
	import { navigating } from '$app/state';

	let sending = $state(0); // form requests on their way
	let marked: Element[] = [];
	let safety: ReturnType<typeof setTimeout> | undefined;
	// The bar appears after a short moment, so instant answers do not flicker.
	let shown = $state(false);
	let showTimer: ReturnType<typeof setTimeout> | undefined;
	const active = $derived(sending > 0 || navigating.to !== null);

	function unmark() {
		for (const el of marked) {
			el.removeAttribute('data-loading');
			el.removeAttribute('aria-busy');
		}
		marked = [];
		clearTimeout(safety);
	}

	onMount(() => {
		const onSubmit = (e: SubmitEvent) => {
			const form = e.target;
			if (!(form instanceof HTMLFormElement) || form.method === 'dialog' || 'noBusy' in form.dataset) return;
			unmark();
			form.setAttribute('aria-busy', 'true');
			marked.push(form);
			const button = e.submitter;
			if (button instanceof HTMLElement) {
				button.setAttribute('data-loading', '');
				marked.push(button);
			}
			safety = setTimeout(unmark, 60_000); // never stuck
		};
		document.addEventListener('submit', onSubmit);

		// Back to a page the browser kept as it was (back/forward cache) after a
		// form that went elsewhere without JavaScript (e.g. opening a
		// notification): no spinner left on it, and its data fresh again
		// (what was opened is read now).
		const onPageShow = (e: PageTransitionEvent) => {
			if (!e.persisted) return;
			unmark();
			invalidateAll();
		};
		window.addEventListener('pageshow', onPageShow);

		// Count SvelteKit's form requests (use:enhance) while they are out.
		const realFetch = window.fetch;
		window.fetch = async (input, init) => {
			const isAction = new Headers(init?.headers).get('x-sveltekit-action') === 'true';
			if (!isAction) return realFetch(input, init);
			sending++;
			try {
				return await realFetch(input, init);
			} finally {
				sending--;
				// A redirect starts a navigation right after: keep the spinner until it lands.
				setTimeout(() => {
					if (sending === 0 && navigating.to === null) unmark();
				}, 60);
			}
		};
		return () => {
			document.removeEventListener('submit', onSubmit);
			window.removeEventListener('pageshow', onPageShow);
			window.fetch = realFetch;
			unmark();
		};
	});

	afterNavigate(() => {
		if (sending === 0) unmark();
	});

	$effect(() => {
		clearTimeout(showTimer);
		if (active) showTimer = setTimeout(() => (shown = true), 120);
		else shown = false;
	});
</script>

{#if shown}
	<div class="busy-bar fixed inset-x-0 top-0 z-[100] h-1 overflow-hidden" role="progressbar" aria-label="Loading" aria-busy="true">
		<div class="bg-primary h-full w-1/3"></div>
	</div>
{/if}
<p class="sr-only" aria-live="polite">{shown ? 'Working, please wait…' : ''}</p>
