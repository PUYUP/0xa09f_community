<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import { workshopKind } from '#lib/fields.js';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, findableWorkshop, siteOrigin, summarize } from '#lib/seo.js';
	import { ownerLabel } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import FeedTimeline from '#lib/components/feed-timeline.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const origin = $derived(siteOrigin(page.url.origin));
	const base = $derived(`/w/${w.slug}`);
	// Its people who may add things: the start buttons when it is empty.
	const canAdd = $derived(w.permissions?.includes('edit_content') ?? false);

</script>

<!-- Only public workshops are indexed; "a09f members" and private ones are not for search results. -->
<Seo
	title={w.name}
	description={w.description ? summarize(w.description) : `${w.name}, ${workshopKind(w.fields)} on a09f${w.owner_name ? ` by ${ownerLabel(w)}` : ''}.`}
	path={`/w/${w.slug}`}
	noindex={!findableWorkshop(w)}
	image={w.logo_url}
	imageAlt={w.logo_url ? `Logo of ${w.name}` : undefined}
	imageSquare={Boolean(w.logo_url)}
	schema={[
		{
			'@type': 'Organization',
			'@id': `${origin}/w/${w.slug}#workshop`,
			name: w.name,
			url: `${origin}/w/${w.slug}`,
			...(w.description ? { description: w.description } : {}),
			...(w.logo_url ? { logo: w.logo_url } : {}),
			foundingDate: w.created_at.slice(0, 10),
			...(w.owner_handle
				? { founder: { '@type': 'Person', name: w.owner_name, alternateName: `@${w.owner_handle}`, url: `${origin}/u/${w.owner_handle}` } }
				: {})
		},
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: 'Discover workshops', path: '/workshops/discover' },
			{ name: w.name, path: `/w/${w.slug}` }
		])
	]}
/>

<!-- Feed: what happened in the workshop, the way social networks show it:
     repairs and projects started, logbook entries (❤ and comments in place),
     discussions, newest first. Adding things happens in their own section. -->
<section aria-labelledby="feed-title">
	<h2 id="feed-title" class="mb-3 text-xl font-semibold sm:text-2xl">Recent activity</h2>
	<FeedTimeline feed={data.feed} more={`${base}/feed`}>
		{#snippet empty()}
			{#if page.url.searchParams.get('show')}
				<EmptyState icon={Icon.Feed} title="Nothing like that yet">
					<Button href={base} variant="outline" class="h-11 text-base"><Icon.Feed data-icon="inline-start" class="size-5" aria-hidden="true" /> Show all activity</Button>
				</EmptyState>
			{:else}
				<EmptyState icon={Icon.Feed} title="Nothing has happened here yet" text="Start a repair or a project: every step you log, every question and answer shows up here, newest first.">
					{#if canAdd}
						<Button href={`${base}/repairs/new`} class="h-11 text-base"><Icon.Device data-icon="inline-start" class="size-5" aria-hidden="true" /> Start a repair</Button>
						<Button href={`${base}/projects/new`} variant="outline" class="h-11 text-base"><Icon.Project data-icon="inline-start" class="size-5" aria-hidden="true" /> Start a project</Button>
					{/if}
				</EmptyState>
			{/if}
		{/snippet}
	</FeedTimeline>
</section>
