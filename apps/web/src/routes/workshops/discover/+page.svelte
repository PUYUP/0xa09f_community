<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import WorkshopCard from '#lib/components/workshop-card.svelte';
	import WorkshopsHeader from '#lib/components/workshops-header.svelte';
	import SearchSummary from '#lib/components/search-summary.svelte';
	import { serviceCategoriesFor, serviceCategoryLabel } from '#lib/services.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	// Page links keep the search and the kind of service.
	const href = (n: number, service = data.service) => {
		const p = new URLSearchParams();
		if (data.q) p.set('q', data.q);
		if (service) p.set('service', service);
		if (n > 1) p.set('page', String(n));
		const s = p.toString();
		return s ? `/workshops/discover?${s}` : '/workshops/discover';
	};
	const origin = $derived(siteOrigin(page.url.origin));
</script>

<!-- A search is a thin, endless variation of this page: kept out of results. -->
<Seo
	title={data.page > 1 ? `Discover workshops · page ${data.page}` : 'Discover workshops'}
	description="Look around the workshops people have opened to everyone: electronics benches and garages, with their projects and repair logbooks."
	path={data.page > 1 ? `/workshops/discover?page=${data.page}` : '/workshops/discover'}
	noindex={Boolean(data.q || data.service)}
	schema={[
		{
			'@type': 'CollectionPage',
			name: 'Discover workshops',
			url: `${origin}/workshops/discover`,
			isPartOf: { '@id': `${origin}/#website` },
			mainEntity: {
				'@type': 'ItemList',
				numberOfItems: data.total,
				itemListElement: data.workshops.map((w, i) => ({
					'@type': 'ListItem',
					position: (data.page - 1) * data.per_page + i + 1,
					url: `${origin}/w/${w.slug}`,
					name: w.name
				}))
			}
		},
		breadcrumbs(origin, [{ name: 'a09f', path: '/' }, { name: 'Discover workshops', path: '/workshops/discover' }])
	]}
/>

<div class="space-y-8">
	<WorkshopsHeader signedIn={data.signedIn} />

	{#if data.q}
		<SearchSummary q={data.q} total={data.total} clearHref="/workshops/discover" />
	{:else}
		<p class="text-muted-foreground text-base sm:text-lg">
			Look around other people's workshops. To work in one, ask its owner to invite you.
		</p>
	{/if}

	<FieldFilter nothing={!data.total} />

	<!-- Plain links (?service=), so the filter works without JavaScript. -->
	<nav aria-label="Filter by service" class="flex flex-wrap items-center gap-2">
		<span class="text-muted-foreground inline-flex items-center gap-1.5 text-base"><Icon.Filter class="size-5" aria-hidden="true" /> Offers</span>
		{#each [{ value: '', label: 'Anything' }, ...serviceCategoriesFor(page.data.showField ?? '')] as c (c.value)}
			{@const active = data.service === c.value}
			<a
				href={href(1, c.value)}
				aria-current={active ? 'true' : undefined}
				class="inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium {active
					? 'border-primary bg-primary/10 text-foreground'
					: 'text-muted-foreground hover:bg-muted hover:text-foreground'}"
			>
				{#if c.value}<Icon.Service class="size-4" aria-hidden="true" />{/if}{c.label}
			</a>
		{/each}
	</nav>

	{#if data.workshops.length === 0 && data.service && data.page === 1}
		<EmptyState
			icon={Icon.Service}
			title={`No workshops offer ${serviceCategoryLabel(data.service).toLowerCase()} yet`}
			text={data.q ? 'Not with these words, at least. Try fewer words, or another kind of service.' : 'Try another kind of service, or look at every workshop.'}
		>
			<Button href={href(1, '')} variant="outline" class="h-11 text-base"><Icon.ClearSearch data-icon="inline-start" class="size-5" aria-hidden="true" /> Any service</Button>
		</EmptyState>
	{:else if data.workshops.length === 0 && data.q && data.page === 1}
		<!-- SearchSummary already says nothing matched. -->
	{:else if data.workshops.length === 0}
		<EmptyState icon={Icon.Discover} title={data.page > 1 ? 'Nothing on this page' : 'No other workshops to show yet'} text={data.page > 1 ? '' : 'Be one of the first: open your workshop to everyone in its settings, and it shows up here.'}>
			{#if data.page > 1}<Button href={href(1)} variant="outline" class="h-11 text-base"><Icon.Back data-icon="inline-start" class="size-5" aria-hidden="true" /> First page</Button>{/if}
		</EmptyState>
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
