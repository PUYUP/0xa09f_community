<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import { ownerLabel } from '#lib/people.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const origin = $derived(siteOrigin(page.url.origin));
</script>

<!-- Only public workshops are indexed; "a09f members" and private ones are not for search results. -->
<Seo
	title={w.name}
	description={w.description ? summarize(w.description) : `${w.name}, an electronics workshop on a09f${w.owner_name ? ` by ${ownerLabel(w)}` : ''}.`}
	path={`/workshops/${w.slug}`}
	noindex={w.visibility !== 'public'}
	image={w.logo_url}
	imageAlt={w.logo_url ? `Logo of ${w.name}` : undefined}
	imageSquare={Boolean(w.logo_url)}
	schema={[
		{
			'@type': 'Organization',
			'@id': `${origin}/workshops/${w.slug}#workshop`,
			name: w.name,
			url: `${origin}/workshops/${w.slug}`,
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
			{ name: w.name, path: `/workshops/${w.slug}` }
		])
	]}
/>

<div class="space-y-6">
	<Card.Root class="border-dashed">
		<Card.Header>
			<Card.Title class="text-xl">Equipment, parts and log books</Card.Title>
			<Card.Description class="text-base">
				{#if w.permissions.includes('edit_content')}
					Coming next: add the devices you are repairing, your tools and your parts stock here.
				{:else}
					This workshop's equipment and log books will appear here.
				{/if}
			</Card.Description>
		</Card.Header>
	</Card.Root>
</div>
