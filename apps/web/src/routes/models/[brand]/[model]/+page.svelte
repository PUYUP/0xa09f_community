<!--
  A device model across a09f: every repair (and tool) of this brand and
  model the reader may see, the problems people had with it (and the answer
  that solved each), and the latest logbook entries. For whoever has one on
  the bench: what usually goes wrong, and what fixed it.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import LogEntryCard from '#lib/components/log-entry-card.svelte';
	import { itemHref, jobLabel, kindOf, statusLabel, isFinished } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const m = $derived(data.model);
	const title = $derived(`${m.brand} ${m.model}`);
	const origin = $derived(siteOrigin(page.url.origin));
	const path = $derived(`/models/${m.brand_key}/${m.model_key}`);
	const stats = $derived(
		[
			{ label: m.repairs === 1 ? 'repair' : 'repairs', n: m.repairs },
			{ label: 'fixed', n: m.fixed },
			{ label: m.tools === 1 ? 'in a workshop as a tool' : 'in workshops as tools', n: m.tools },
			{ label: m.workshops === 1 ? 'workshop' : 'workshops', n: m.workshops }
		].filter((s) => s.n > 0)
	);
	const description = $derived(
		`${title}: ${m.repairs ? `${m.repairs} ${m.repairs === 1 ? 'repair' : 'repairs'} logged on a09f` : 'on a09f'}${m.problems.length ? ', the problems people had and what fixed them' : ''}.`
	);
</script>

<Seo
	{title}
	{description}
	{path}
	schema={[
		{ '@type': 'CollectionPage', name: `${title} repairs`, url: `${origin}${path}`, isPartOf: { '@id': `${origin}/#website` }, dateModified: m.updated_at },
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: title, path }
		])
	]}
/>

<div class="space-y-8">
	<header class="space-y-2">
		<p class="text-muted-foreground text-sm">Device model</p>
		<h1 class="text-2xl font-bold sm:text-3xl">{title}</h1>
		{#if stats.length}
			<p class="text-muted-foreground flex flex-wrap gap-x-4 gap-y-1 text-base">
				{#each stats as s (s.label)}<span><span class="text-foreground font-semibold tabular-nums">{s.n}</span> {s.label}</span>{/each}
			</p>
		{/if}
	</header>

	{#if m.problems.length}
		<section class="space-y-3" aria-labelledby="problems-title">
			<h2 id="problems-title" class="flex items-center gap-2 text-lg font-semibold sm:text-xl"><Icon.HelpWanted class="size-5 text-amber-600" aria-hidden="true" />Problems and solutions</h2>
			<ul class="space-y-3">
				{#each m.problems as p (p.id)}
					<li class="space-y-2 rounded-lg border p-3 sm:p-4">
						<p class="text-muted-foreground text-sm">
							<a href={itemHref(p.item.workshop.slug, p.item.kind, p.item.id)}>{p.item.name}</a> · {p.item.workshop.name} · <time datetime={p.asked_at}>{timeAgo(p.asked_at)}</time>
						</p>
						<p class="text-base whitespace-pre-line break-words">{p.note}</p>
						{#if p.open}
							<a href={p.url} class="inline-flex items-center gap-1.5 rounded-full bg-amber-500/15 px-3 py-1 text-sm font-semibold text-amber-900 no-underline dark:text-amber-200"><Icon.HelpWanted class="size-4" aria-hidden="true" />Still looking for help: answer it</a>
						{:else}
							<div class="rounded-md border border-green-600/30 bg-green-600/5 px-3 py-2 text-sm">
								<p class="font-medium text-green-800 dark:text-green-300"><Icon.Selected class="mr-1 inline size-4 align-[-3px]" aria-hidden="true" />Solved{#if p.helped}{' '}with help from {p.helped.by}{/if}</p>
								{#if p.helped?.body}<p class="mt-1 line-clamp-4 break-words">“{p.helped.body}”</p>{/if}
								<a href={p.helped?.url ?? p.url} class="mt-1 inline-block text-sm font-medium">See the thread</a>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	<section class="space-y-3" aria-labelledby="items-title">
		<h2 id="items-title" class="text-lg font-semibold sm:text-xl">Repairs and tools</h2>
		<ul class="grid gap-3 sm:grid-cols-2">
			{#each m.items as it (it.id)}
				{@const kind = kindOf(it.kind)}
				<li>
					<a href={itemHref(it.workshop.slug, it.kind, it.id)} class="hover:bg-muted flex h-full gap-3 rounded-lg border p-3 no-underline">
						<span class="bg-muted text-muted-foreground grid size-16 shrink-0 place-items-center overflow-hidden rounded-md border">
							{#if it.cover_thumb_url}<img src={it.cover_thumb_url} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-7" aria-hidden="true" />{/if}
						</span>
						<span class="min-w-0 flex-1 space-y-1">
							<span class="text-foreground block truncate font-semibold">{it.name}</span>
							<span class="text-muted-foreground block truncate text-sm">{jobLabel(it.kind)} · {it.workshop.name}</span>
							{#if it.status}<Badge variant={isFinished(it.status) ? 'default' : 'secondary'}>{statusLabel(it.status)}</Badge>{/if}
							{#if it.last_entry}<span class="text-muted-foreground line-clamp-2 block text-sm">{it.last_entry}</span>{/if}
						</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>

	{#if m.entries.length}
		<section class="space-y-3" aria-labelledby="entries-title">
			<h2 id="entries-title" class="text-lg font-semibold sm:text-xl">Latest from the logbooks</h2>
			<ul class="space-y-3">
				{#each m.entries as e (e.id)}<li><LogEntryCard entry={e} slug={e.workshop_slug ?? ''} /></li>{/each}
			</ul>
		</section>
	{/if}
</div>
