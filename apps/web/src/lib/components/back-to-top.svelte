<!--
  "Top": a small button at the bottom right once the page has been scrolled
  about two screens down (long feeds, profiles, threads). It scrolls back up
  (at once when the reader prefers less motion) and puts the focus on the
  page's main content, so keyboard and screen reader users start there.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import * as Icon from '#lib/icons.js';

	let shown = $state(false);

	onMount(() => {
		let queued = false;
		const check = () => {
			queued = false;
			shown = window.scrollY > window.innerHeight * 2;
		};
		const onScroll = () => {
			if (!queued) {
				queued = true;
				requestAnimationFrame(check);
			}
		};
		check();
		window.addEventListener('scroll', onScroll, { passive: true });
		return () => window.removeEventListener('scroll', onScroll);
	});

	function top() {
		const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
		window.scrollTo({ top: 0, behavior: still ? 'auto' : 'smooth' });
		const main = document.querySelector('main');
		if (main) {
			if (!main.hasAttribute('tabindex')) main.setAttribute('tabindex', '-1');
			main.focus({ preventScroll: true });
		}
	}
</script>

{#if shown}
	<button
		type="button"
		onclick={top}
		class="bg-background/95 text-foreground hover:bg-muted fixed right-4 bottom-[calc(var(--bottom-nav-h)+1rem)] z-40 inline-flex h-11 items-center gap-1.5 rounded-full border px-4 text-sm font-medium shadow-lg backdrop-blur sm:right-6 sm:bottom-[calc(var(--bottom-nav-h)+1.5rem)] print:hidden"
		aria-label="Back to top"
	>
		<Icon.MoveUp class="size-4" aria-hidden="true" />Top
	</button>
{/if}
