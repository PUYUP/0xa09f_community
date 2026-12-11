<!--
  A description cut to a few lines with "Show more" (like a video's
  description), its web addresses as links and its code blocks in monospace. The whole text is always in the
  page (search engines read it); without JavaScript it shows in full.
-->
<script lang="ts">
	import { onMount, tick } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import RichText from '#lib/components/rich-text.svelte';

	let { text, lines = 3, class: className = '' }: { text: string; lines?: number; class?: string } = $props();
	let box: HTMLElement | undefined = $state();
	let ready = $state(false); // clamped only once JavaScript can unclamp it
	let open = $state(false);
	let long = $state(false);

	async function measure() {
		if (!box) return;
		ready = true;
		await tick();
		long = box.scrollHeight > box.clientHeight + 1;
	}
	onMount(() => {
		measure();
		const ro = new ResizeObserver(() => !open && measure());
		if (box) ro.observe(box);
		return () => ro.disconnect();
	});
</script>

<div class={className}>
	<div
		bind:this={box}
		class="text-base break-words"
		style:display={ready && !open ? '-webkit-box' : undefined}
		style:-webkit-line-clamp={ready && !open ? lines : undefined}
		style:-webkit-box-orient={ready && !open ? 'vertical' : undefined}
		style:overflow={ready && !open ? 'hidden' : undefined}
	>
		<RichText {text} />
	</div>
	{#if long || open}
		<button type="button" class="text-foreground mt-1 inline-flex items-center gap-1 text-sm font-semibold hover:underline" aria-expanded={open} onclick={() => (open = !open)}>
			{#if open}<Icon.ExpandUp class="size-4" aria-hidden="true" />Show less{:else}<Icon.Expand class="size-4" aria-hidden="true" />Show more{/if}
		</button>
	{/if}
</div>
