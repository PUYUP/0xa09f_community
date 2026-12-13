<!--
  An empty list that invites to begin: an icon, a short title, one line on
  why it is worth it, and (when the reader can) the action that fills it.
  Filters and searches that find nothing say so, with the way back.
-->
<script lang="ts">
	import type { Component, Snippet } from 'svelte';

	let {
		icon: I,
		title,
		text = '',
		children,
		compact = false
	}: {
		icon: Component<{ class?: string; 'aria-hidden'?: boolean | 'true' }>;
		title: string;
		text?: string;
		/** the actions: buttons or links */
		children?: Snippet;
		/** less padding (inside a tab) */
		compact?: boolean;
	} = $props();
</script>

<div class="flex flex-col items-center gap-3 rounded-xl border border-dashed text-center {compact ? 'p-6' : 'p-8 sm:p-10'}">
	<span class="bg-primary/10 text-primary grid size-14 place-items-center rounded-full" aria-hidden="true"><I class="size-7" aria-hidden="true" /></span>
	<p class="text-lg font-semibold">{title}</p>
	{#if text}<p class="text-muted-foreground max-w-md text-base">{text}</p>{/if}
	{#if children}<div class="flex flex-wrap justify-center gap-2 pt-1">{@render children()}</div>{/if}
</div>
