<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { SITE_DESCRIPTION, siteOrigin } from '#lib/seo.js';
	import { personName } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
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

{#if data.me}
	<section class="space-y-3">
		<h1 class="text-2xl font-bold sm:text-3xl">Hi, {personName(data.me)}</h1>
		<p class="text-muted-foreground">
			You are logged in. Your feed and log books will appear here.
		</p>
		<div class="flex flex-wrap gap-3">
			<Button href="/workshops" size="lg"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Go to your workshops</Button>
			<Button href="/workshops/discover" size="lg" variant="outline"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
		</div>
		<p class="text-muted-foreground text-sm">Member ID: {data.me.user_id}</p>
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

	<section class="space-y-3 border-t py-10" aria-labelledby="discover-title">
		<h2 id="discover-title" class="text-xl font-semibold sm:text-2xl">See what others are working on</h2>
		<p class="text-muted-foreground max-w-2xl text-lg">
			Look around the workshops people have opened to everyone: their benches, their projects, their log books.
		</p>
		<Button href="/workshops/discover" size="lg" variant="outline"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
	</section>
{/if}
