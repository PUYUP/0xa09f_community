<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { SITE_DESCRIPTION, siteOrigin } from '#lib/seo.js';
	import { personName } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import FeedTimeline from '#lib/components/feed-timeline.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const origin = $derived(siteOrigin(page.url.origin));
</script>

<Seo
	title="a09f · Electronics repair &amp; restoration log books"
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
		}
	]}
/>

{#snippet nothing()}
	<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
		<Icon.Feed class="mx-auto size-10" aria-hidden="true" />
		<p>Nothing to show yet. <a class="underline" href="/workshops/discover">Discover workshops</a></p>
	</div>
{/snippet}

{#if data.me}
	<section class="space-y-3">
		<h1 class="text-2xl font-bold sm:text-3xl">Hi, {personName(data.me)}</h1>
		<div class="flex flex-wrap gap-3">
			<Button href="/workshops" size="lg"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Your workshops</Button>
			<Button href="/workshops/discover" size="lg" variant="outline"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
		</div>
	</section>

	<!-- What happens across a09f: your workshops and the open ones, newest first. -->
	<section class="mt-8 border-t pt-6" aria-labelledby="feed-title">
		<h2 id="feed-title" class="mb-1 text-xl font-semibold sm:text-2xl">What's happening</h2>
		<p class="text-muted-foreground mb-3 text-base">Repairs, projects and discussions in your workshops and the ones open to everyone.</p>
		<FeedTimeline feed={data.feed} more="/feed" showWorkshop empty={nothing} />
	</section>
{:else}
	<section class="space-y-5 py-10">
		<h1 class="text-3xl font-bold sm:text-4xl leading-tight">
			Log every repair.<br />Share every teardown.
		</h1>
		<p class="text-muted-foreground max-w-2xl text-lg">
			a09f is where electronics hobbyists document repairs and restorations, share photos
			of what is inside, and help each other.
		</p>
		<div class="flex flex-wrap gap-3">
			<Button href="/signup" size="lg"><Icon.SignUp data-icon="inline-start" class="size-5" aria-hidden="true" /> Join for free</Button>
			<Button href="/login" size="lg" variant="outline"><Icon.LogIn data-icon="inline-start" class="size-5" aria-hidden="true" /> I already have an account</Button>
		</div>
	</section>

	<!-- Visitors see the community at work: what happens in the open workshops. -->
	<section class="border-t py-10" aria-labelledby="feed-title">
		<h2 id="feed-title" class="mb-1 text-xl font-semibold sm:text-2xl">See what others are working on</h2>
		<p class="text-muted-foreground mb-3 max-w-2xl text-lg">
			The latest from workshops opened to everyone: their repairs, their projects, their discussions.
			<a href="/workshops/discover" class="whitespace-nowrap underline">Discover workshops</a>
		</p>
		<FeedTimeline feed={data.feed} more="/feed" showWorkshop empty={nothing} />
	</section>
{/if}
