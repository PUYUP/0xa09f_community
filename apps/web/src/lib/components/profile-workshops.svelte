<!--
  The workshops on someone's profile, compact (logo, name, who sees it): the
  first 5, then "Show N more" for the rest (works without JavaScript).
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import type { Workshop } from '#lib/server/api.js';

	let { workshops }: { workshops: Workshop[] } = $props();
	const FIRST = 5;
	const VIS: Record<string, string> = { public: 'Public', members: 'a09f members', private: 'Private' };
</script>

{#snippet row(w: Workshop)}
	<li>
		<a href={`/w/${w.slug}`} class="hover:bg-muted flex items-center gap-3 rounded-lg p-2 no-underline">
			<WorkshopLogo workshop={w} size="sm" />
			<span class="min-w-0 flex-1">
				<span class="text-foreground block truncate text-base font-medium">{w.name}</span>
				<span class="text-muted-foreground block text-sm">{VIS[w.visibility] ?? w.visibility}{w.member_count ? ` · ${w.member_count} ${w.member_count === 1 ? 'member' : 'members'}` : ''}</span>
			</span>
		</a>
	</li>
{/snippet}

<ul class="space-y-0.5">
	{#each workshops.slice(0, FIRST) as w (w.slug)}{@render row(w)}{/each}
</ul>
{#if workshops.length > FIRST}
	<details class="group">
		<summary class="text-muted-foreground hover:text-foreground mt-1 inline-flex h-10 cursor-pointer list-none items-center gap-1.5 px-2 text-sm font-medium group-open:hidden [&::-webkit-details-marker]:hidden">
			<Icon.Expand class="size-4" aria-hidden="true" />Show {workshops.length - FIRST} more
		</summary>
		<ul class="space-y-0.5">
			{#each workshops.slice(FIRST) as w (w.slug)}{@render row(w)}{/each}
		</ul>
	</details>
{/if}
