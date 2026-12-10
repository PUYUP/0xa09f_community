<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import WorkshopCard from '#lib/components/workshop-card.svelte';
	import WorkshopsHeader from '#lib/components/workshops-header.svelte';
	import SearchSummary from '#lib/components/search-summary.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	// Page links keep the search.
	const href = (n: number) => {
		const p = new URLSearchParams();
		if (data.q) p.set('q', data.q);
		if (n > 1) p.set('page', String(n));
		const s = p.toString();
		return s ? `/workshops/discover?${s}` : '/workshops/discover';
	};
</script>

<svelte:head><title>Discover workshops{data.page > 1 ? ` · page ${data.page}` : ''} · a09f</title></svelte:head>

<div class="space-y-8">
	<WorkshopsHeader signedIn={data.signedIn} />

	{#if data.q}
		<SearchSummary q={data.q} total={data.total} clearHref="/workshops/discover" />
	{:else}
		<p class="text-muted-foreground text-base sm:text-lg">
			Look around other people's workshops. To work in one, ask its owner to invite you.
		</p>
	{/if}

	{#if data.workshops.length === 0 && data.q && data.page === 1}
		<!-- SearchSummary already says nothing matched. -->
	{:else if data.workshops.length === 0}
		<p class="text-muted-foreground rounded-lg border border-dashed p-6 text-center text-base">
			{#if data.page > 1}
				There is nothing on this page. <a class="underline" href={href(1)}>Go to the first page</a>.
			{:else}
				No other workshops to show yet.
			{/if}
		</p>
	{:else}
		<section class="grid gap-4 sm:grid-cols-2" aria-label="Workshops to discover">
			{#each data.workshops as w (w.slug)}
				<WorkshopCard workshop={w} />
			{/each}
		</section>

		{#if data.pages > 1}
			<nav class="flex items-center justify-between gap-3" aria-label="Pages">
				{#if data.page > 1}
					<Button href={href(data.page - 1)} variant="outline" class="h-11 text-base" rel="prev">
						<Icon.Previous data-icon="inline-start" class="size-5" aria-hidden="true" /> Previous
					</Button>
				{:else}
					<span></span>
				{/if}
				<span class="text-muted-foreground text-base">Page {data.page} of {data.pages}</span>
				{#if data.page < data.pages}
					<Button href={href(data.page + 1)} variant="outline" class="h-11 text-base" rel="next">
						Next <Icon.Next data-icon="inline-end" class="size-5" aria-hidden="true" />
					</Button>
				{:else}
					<span></span>
				{/if}
			</nav>
		{/if}
	{/if}
</div>
