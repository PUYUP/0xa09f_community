<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import { ownerLabel } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { kindOf } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const origin = $derived(siteOrigin(page.url.origin));
	const base = $derived(`/workshops/${w.slug}`);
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

<!-- Feed: what happened in the workshop. For now the inventory's latest
     changes; the activity log (added, edited, photos, stock, log books, people
     joining) will fill it. Adding things happens in their own section. -->
<section class="space-y-4" aria-labelledby="feed-title">
	<h2 id="feed-title" class="text-xl font-semibold sm:text-2xl">Recent activity</h2>
	{#if data.recent.assets.length}
		<ol class="divide-y rounded-lg border">
			{#each data.recent.assets.slice(0, 12) as a (a.id)}
				{@const kind = kindOf(a.kind)}
				{@const isNew = Math.abs(new Date(a.updated_at).getTime() - new Date(a.created_at).getTime()) < 60_000}
				<li>
					<a href={`${base}/inventory/${a.id}`} class="hover:bg-muted flex items-center gap-4 p-3">
						<span class="bg-muted text-muted-foreground flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-lg">
							{#if a.cover_thumb_url}
								<img src={a.cover_thumb_url} alt="" loading="lazy" class="size-full object-cover" />
							{:else}
								<kind.icon class="size-7" aria-hidden="true" />
							{/if}
						</span>
						<span class="min-w-0 flex-1">
							<span class="block truncate text-base font-medium">{a.name}</span>
							<span class="text-muted-foreground block text-sm">
								{kind.label} {isNew ? 'added to' : 'updated in'} the inventory · <time datetime={a.updated_at}>{timeAgo(a.updated_at)}</time>
							</span>
						</span>
						<Icon.Next class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
					</a>
				</li>
			{/each}
		</ol>
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Feed class="mx-auto size-10" aria-hidden="true" />
			<p>Nothing has happened here yet. New things in the <a class="underline" href={`${base}/inventory`}>inventory</a> will show up here.</p>
		</div>
	{/if}
</section>
