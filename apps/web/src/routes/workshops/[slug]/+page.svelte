<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import { ownerLabel } from '#lib/people.js';
	import * as Icon from '#lib/icons.js';
	import { itemHref, kindOf, statusLabel } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const origin = $derived(siteOrigin(page.url.origin));
	const base = $derived(`/workshops/${w.slug}`);

	// One timeline: logbook entries, and items added or changed. A change that
	// is just a logbook entry (it touches the item too) shows once, as the entry.
	type Row =
		| { type: 'log'; at: string; key: string; e: (typeof data.log)[number] }
		| { type: 'asset'; at: string; key: string; a: (typeof data.recent.assets)[number] };
	const rows = $derived.by(() => {
		const logged = data.log.map((e): Row => ({ type: 'log', at: e.created_at, key: `log-${e.id}`, e }));
		const near = (id: number, at: string) =>
			data.log.some((e) => e.asset_id === id && Math.abs(new Date(e.created_at).getTime() - new Date(at).getTime()) < 120_000);
		const changed = data.recent.assets
			.filter((a) => !near(a.id, a.updated_at))
			.map((a): Row => ({ type: 'asset', at: a.updated_at, key: `asset-${a.id}`, a }));
		return [...logged, ...changed].sort((x, y) => y.at.localeCompare(x.at)).slice(0, 15);
	});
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

<!-- Feed: what happened in the workshop: logbook entries and the inventory's
     latest changes, newest first. Adding things happens in their own section. -->
<section class="space-y-4" aria-labelledby="feed-title">
	<h2 id="feed-title" class="text-xl font-semibold sm:text-2xl">Recent activity</h2>
	{#if rows.length}
		<ol class="divide-y rounded-lg border">
			{#each rows as r (r.key)}
				{@const kind = kindOf(r.type === 'log' ? r.e.asset_kind : r.a.kind)}
				{@const thumb = r.type === 'log' ? r.e.cover_thumb_url : r.a.cover_thumb_url}
				<li>
					<a href={`${r.type === 'log' ? itemHref(w.slug, r.e.asset_kind, r.e.asset_id) : itemHref(w.slug, r.a.kind, r.a.id)}${r.type === 'log' ? '#log-title' : ''}`} class="hover:bg-muted flex items-center gap-4 p-3">
						<span class="bg-muted text-muted-foreground relative flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-lg">
							{#if thumb}
								<img src={thumb} alt="" loading="lazy" class="size-full object-cover" />
							{:else}
								<kind.icon class="size-7" aria-hidden="true" />
							{/if}
							{#if r.type === 'log'}
								<span class="bg-primary text-primary-foreground absolute right-0.5 bottom-0.5 grid size-6 place-items-center rounded-md" aria-hidden="true"><Icon.Logbook class="size-3.5" /></span>
							{/if}
						</span>
						<span class="min-w-0 flex-1">
							{#if r.type === 'log'}
								{@const e = r.e}
								<span class="block truncate text-base font-medium">{e.asset_name}</span>
								{#if e.body}<span class="line-clamp-2 text-sm">{e.body}</span>{/if}
								<span class="text-muted-foreground block text-sm">
									{#if e.status}Status set to {statusLabel(e.status)}{:else}Logbook entry{/if}{#if e.by}{' '}by {e.by}{/if} · <time datetime={e.created_at}>{timeAgo(e.created_at)}</time>
								</span>
							{:else}
								{@const a = r.a}
								{@const isNew = Math.abs(new Date(a.updated_at).getTime() - new Date(a.created_at).getTime()) < 60_000}
								<span class="block truncate text-base font-medium">{a.name}</span>
								<span class="text-muted-foreground block text-sm">
									{kind.label} {isNew ? 'added to' : 'updated in'} the inventory · <time datetime={a.updated_at}>{timeAgo(a.updated_at)}</time>
								</span>
							{/if}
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
