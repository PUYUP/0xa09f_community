<!-- A part's stock as a badge: red when it is gone, amber below the minimum the workshop keeps. -->
<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { stockState } from '#lib/units.js';
	import type { Asset } from '#lib/server/api.js';

	let { part }: { part: Asset } = $props();
	const state = $derived(stockState(part));
</script>

{#if state.tone === 'low'}
	<Badge variant="outline" class="border-amber-500/60 text-amber-900 dark:text-amber-200"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>{state.text}</Badge>
{:else}
	<Badge variant={state.tone === 'gone' ? 'destructive' : 'secondary'}>{state.text}</Badge>
{/if}
