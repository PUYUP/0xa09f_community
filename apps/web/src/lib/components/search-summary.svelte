<!--
  Under the search box while searching: how many workshops match, and a way
  back to the full list. Shows nothing when there is no search.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';

	let { q, total, clearHref }: { q: string; total: number; clearHref: string } = $props();
</script>

{#if q}
	<div class="flex flex-wrap items-center justify-between gap-3" role="status">
		<p class="text-base sm:text-lg">
			{#if total === 0}
				No workshops match <strong>“{q}”</strong>. Try fewer or shorter words.
			{:else}
				{total} {total === 1 ? 'workshop matches' : 'workshops match'} <strong>“{q}”</strong>
			{/if}
		</p>
		<Button href={clearHref} variant="ghost" class="h-11 text-base">
			<Icon.ClearSearch data-icon="inline-start" class="size-5" aria-hidden="true" /> Clear search
		</Button>
	</div>
{/if}
