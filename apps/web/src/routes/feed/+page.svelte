<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import { FollowNothing } from '#lib/components/follow-nothing.svelte';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import FeedTimeline from '#lib/components/feed-timeline.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<!-- The same activity as the home page, so it stays out of search results. -->
<Seo title="What's happening" description="Repairs, projects and discussions from the workshops on a09f, newest first." noindex />

<section class="space-y-3">
	<h1 class="text-2xl font-bold sm:text-3xl">What's happening</h1>
	<p class="text-muted-foreground max-w-2xl text-lg">
		Repairs, projects and discussions from {data.me ? 'your workshops and ' : ''}the workshops open to everyone, newest first.
		<a href="/workshops/discover" class="whitespace-nowrap underline">Discover workshops</a>
	</p>
	<FieldFilter nothing={!data.feed.items.length} />
	<FeedTimeline feed={data.feed} more="/feed" showWorkshop scopes={!!data.me} emptyFollowing={FollowNothing}>
		{#snippet empty()}
			<EmptyState icon={Icon.Feed} title="Quiet for now" text="Repairs and projects from open workshops show up here as people log them.">
				<Button href="/workshops/discover" variant="outline" class="h-11 text-base"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
			</EmptyState>
		{/snippet}
	</FeedTimeline>
</section>
