<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import { ownerLabel } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import FeedTimeline from '#lib/components/feed-timeline.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const origin = $derived(siteOrigin(page.url.origin));
	const base = $derived(`/w/${w.slug}`);

</script>

<!-- Only public workshops are indexed; "a09f members" and private ones are not for search results. -->
<Seo
	title={w.name}
	description={w.description ? summarize(w.description) : `${w.name}, an electronics workshop on a09f${w.owner_name ? ` by ${ownerLabel(w)}` : ''}.`}
	path={`/w/${w.slug}`}
	noindex={w.visibility !== 'public'}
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
			<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
				<Icon.Feed class="mx-auto size-10" aria-hidden="true" />
				{#if page.url.searchParams.get('show')}
					<p>Nothing like that yet. <a class="underline" href={base}>Show all activity</a></p>
				{:else}
					<p>Nothing has happened here yet. Start a <a class="underline" href={`${base}/repairs`}>repair</a> or a <a class="underline" href={`${base}/projects`}>project</a>, and it shows up here.</p>
				{/if}
			</div>
		{/snippet}
	</FeedTimeline>
</section>
