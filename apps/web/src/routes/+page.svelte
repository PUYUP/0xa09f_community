<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { SITE_DESCRIPTION, siteOrigin } from '#lib/seo.js';
	import { personName } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { enhance } from '$app/forms';
	import { FollowNothing } from '#lib/components/follow-nothing.svelte';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import FeedTimeline from '#lib/components/feed-timeline.svelte';
	import HelpCard from '#lib/components/help-card.svelte';
	import HomeLanding, { FAQ } from '#lib/components/home-landing.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const origin = $derived(siteOrigin(page.url.origin));
	// Visitors get a taste of the feed (the newest few), then the rest of the page; all of it is on /feed.
	const VISITOR_FEED = 6;
	const visitorFeed = $derived({ ...data.feed, items: data.feed.items.slice(0, VISITOR_FEED), has_more: false });
</script>

<Seo
	title="a09f · Repair &amp; restoration logs for electronics and vehicles"
	description={SITE_DESCRIPTION}
	schema={[
		{
			'@type': 'WebSite',
			'@id': `${origin}/#website`,
			name: 'a09f',
			url: `${origin}/`,
			description: SITE_DESCRIPTION,
			publisher: { '@id': `${origin}/#organization` },
			inLanguage: 'en',
			potentialAction: {
				'@type': 'SearchAction',
				target: { '@type': 'EntryPoint', urlTemplate: `${origin}/workshops/discover?q={search_term_string}` },
				'query-input': 'required name=search_term_string'
			}
		},
		// Visitors see the questions too: the FAQ, for search results.
		...(data.me
			? []
			: [{ '@type': 'FAQPage', mainEntity: FAQ.map((f) => ({ '@type': 'Question', name: f.q, acceptedAnswer: { '@type': 'Answer', text: f.a } })) }])
	]}
/>

<!-- Stuck repairs and projects first: the quickest way to take part. -->
{#snippet needsHelp()}
	{#if data.help.items.length}
		<section class="mt-8 space-y-3 border-t pt-6" aria-labelledby="needs-help-title">
			<div class="flex flex-wrap items-baseline justify-between gap-2">
				<h2 id="needs-help-title" class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.HelpWanted class="size-6 text-amber-600" aria-hidden="true" />Needs help</h2>
				<a href="/help" class="text-base font-medium">See all {data.help.total}</a>
			</div>
			<ul class="grid gap-3 lg:grid-cols-3">
				{#each data.help.items as it (it.request_id)}<li><HelpCard item={it} /></li>{/each}
			</ul>
		</section>
	{/if}
{/snippet}

{#snippet nothing()}
	<EmptyState icon={Icon.Feed} title="Quiet for now" text={data.me ? 'Start a repair or a project in your workshop: what you log shows up here, and in your friends’ feeds.' : 'Repairs and projects from open workshops show up here as people log them.'}>
		{#if data.me}<Button href="/workshops" class="h-11 text-base"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Your workshops</Button>{/if}
		<Button href="/workshops/discover" variant="outline" class="h-11 text-base"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
	</EmptyState>
{/snippet}

{#if data.me}
	<section class="space-y-3">
		<h1 class="text-2xl font-bold sm:text-3xl">Hi, {personName(data.me)}</h1>
		<div class="flex flex-wrap gap-3">
			<Button href="/workshops" size="lg"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Your workshops</Button>
			<Button href="/workshops/discover" size="lg" variant="outline"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
			<Button href="/help" size="lg" variant="outline"><Icon.HelpWanted data-icon="inline-start" class="size-5" aria-hidden="true" /> Needs help{#if data.help.total}{' '}({data.help.total}){/if}</Button>
		</div>
	</section>

	{#if data.offerWeekly}
		<!-- One line: the weekly summary by email (off unless chosen). -->
		<form method="POST" action="?/weeklyOn" use:enhance class="mt-6 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-dashed px-3 py-2">
			<p class="text-muted-foreground text-sm"><Icon.Email class="mr-1 inline size-4 align-[-3px]" aria-hidden="true" />Get a weekly summary by email: your workshops, who needs help, what was solved.</p>
			<Button type="submit" variant="outline" class="h-10 text-base"><Icon.Email data-icon="inline-start" class="size-4" aria-hidden="true" /> Turn on</Button>
		</form>
	{/if}

	<FieldFilter class="mt-6" nothing={!data.feed.items.length && !data.help.items.length} />
	{@render needsHelp()}

	<!-- What happens across a09f: your workshops and the open ones, newest first. -->
	<section class="mt-8 border-t pt-6" aria-labelledby="feed-title">
		<h2 id="feed-title" class="mb-1 text-xl font-semibold sm:text-2xl">What's happening</h2>
		<p class="text-muted-foreground mb-3 text-base">Repairs, projects and discussions in your workshops and the ones open to everyone.</p>
		<FeedTimeline feed={data.feed} more="/feed" showWorkshop scopes empty={nothing} emptyFollowing={FollowNothing} />
	</section>
{:else}
	<!-- Visitors: what a09f is and does, then the community at work (who needs help, what the open workshops do). -->
	<HomeLanding>
		{@render needsHelp()}
		<section class="border-t py-10" aria-labelledby="feed-title">
			<h2 id="feed-title" class="mb-1 text-2xl font-bold sm:text-3xl">See what others are working on</h2>
			<p class="text-muted-foreground mb-3 max-w-2xl text-lg">
				The latest from workshops opened to everyone: their repairs, their projects, their discussions.
				<a href="/workshops/discover" class="whitespace-nowrap underline">Discover workshops</a>
			</p>
			<FieldFilter class="mb-3" nothing={!visitorFeed.items.length} />
			<FeedTimeline feed={visitorFeed} more="/feed" showWorkshop empty={nothing} />
			{#if data.feed.items.length > VISITOR_FEED || data.feed.has_more}
				<Button href="/feed" variant="outline" class="mt-4 h-11 text-base"><Icon.Feed data-icon="inline-start" class="size-5" aria-hidden="true" /> See all activity</Button>
			{/if}
		</section>
	</HomeLanding>
{/if}
