<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import LogEntryCard from '#lib/components/log-entry-card.svelte';
	import LogEntryForm from '#lib/components/log-entry-form.svelte';
	import EntryTargetPicker from '#lib/components/entry-target-picker.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import { Paged } from '#lib/paged.svelte.js';
	import { itemHref, kindOf, statusLabel } from '#lib/assets.js';
	import { compactCount } from '#lib/format.js';
	import type { WorkshopLogbookEntry } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/workshops/${w.slug}/logbook`);
	const canWrite = $derived(data.log.can_write);
	const filterQs = $derived(`${data.open ? '&open=1' : ''}${data.photos ? '&photos=1' : ''}`);
	// The entries, a page at a time ("Show older").
	const pages = new Paged<WorkshopLogbookEntry>(
		() => data.log.entries,
		() => data.log.has_more,
		async (before, limit) => {
			const res = await fetch(`${base}/more?before=${before}${limit ? `&limit=${limit}` : ''}${filterQs}`);
			const r = (await res.json()) as { entries: WorkshopLogbookEntry[]; has_more: boolean; message?: string };
			if (!res.ok) throw new Error(r.message ?? 'That did not load. Please try again.');
			return { items: r.entries, has_more: r.has_more };
		}
	);
	const filters = $derived([
		{ label: 'All entries', href: base, active: !data.open && !data.photos, icon: Icon.Logbook },
		{ label: 'Open jobs', href: `${base}?open=1`, active: data.open, icon: Icon.Device },
		{ label: 'With photos', href: `${base}?photos=1`, active: data.photos, icon: Icon.Gallery }
	]);
	const chip = (active: boolean) =>
		`inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium ${active ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
	const BENCH_SHOWN = 6;
</script>

<Seo title={`Logbook · ${w.name}`} description={`The logbook of ${w.name}: what was done on its devices and tools.`} noindex />

<div class="space-y-6">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl">
			<Icon.Logbook class="text-muted-foreground size-6" aria-hidden="true" />Logbook <span class="text-muted-foreground text-base font-normal">{compactCount(data.log.total)}</span>
		</h2>
		{#if canWrite}<EntryTargetPicker slug={w.slug} bench={data.bench} />{/if}
	</div>

	<!-- Writing: the form for the item chosen (?for=), the same as on its page. -->
	{#if data.target}
		{@const t = data.target}
		{@const k = kindOf(t.kind)}
		<section class="space-y-3" aria-labelledby="new-entry-title">
			<div class="flex items-center justify-between gap-3">
				<h3 id="new-entry-title" class="flex min-w-0 items-center gap-2 text-lg font-semibold">
					<k.icon class="text-muted-foreground size-5 shrink-0" aria-hidden="true" /><span class="truncate">New entry: {t.name}</span>
				</h3>
				<a href={base} class="text-muted-foreground hover:text-foreground inline-flex h-10 shrink-0 items-center gap-1.5 rounded-md px-2 text-sm font-medium hover:bg-muted"><Icon.Cancel class="size-4" aria-hidden="true" />Cancel</a>
			</div>
			<LogEntryForm asset={t} {form} assetIdField />
		</section>
	{/if}

	<!-- On the bench: devices not done and projects not working yet, latest worked on first, each one tap from a new entry. -->
	{#if data.bench.length}
		<section class="space-y-2" aria-labelledby="bench-title">
			<h3 id="bench-title" class="text-muted-foreground text-sm font-medium">On the bench <span class="font-normal">{data.benchTotal}</span></h3>
			<ul class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
				{#each data.bench.slice(0, BENCH_SHOWN) as d (d.id)}
					<li class="flex items-center gap-3 rounded-lg border p-2">
						<a href={itemHref(w.slug, d.kind, d.id)} class="flex min-w-0 flex-1 items-center gap-3">
							<span class="bg-muted text-muted-foreground flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-md border">
								{#if d.cover_thumb_url}<img src={d.cover_thumb_url} alt="" loading="lazy" class="size-full object-cover" />{:else}{@const K = kindOf(d.kind).icon}<K class="size-5" aria-hidden="true" />{/if}
							</span>
							<span class="min-w-0">
								<span class="block truncate text-sm font-medium">{d.name}</span>
								<span class="text-muted-foreground block text-xs">{statusLabel(d.status)}</span>
							</span>
						</a>
						{#if canWrite}
							<a href={`${base}?for=${d.id}`} class="hover:bg-muted inline-flex h-9 shrink-0 items-center gap-1 rounded-md border px-2.5 text-sm font-medium" aria-label={`New entry for ${d.name}`}>
								<Icon.Create class="size-4" aria-hidden="true" />Entry
							</a>
						{/if}
					</li>
				{/each}
			</ul>
			{#if data.benchTotal > BENCH_SHOWN}
				<a href={`/workshops/${w.slug}/inventory?kind=device`} class="text-muted-foreground inline-flex items-center gap-1 text-sm underline">All devices<Icon.Next class="size-4" aria-hidden="true" /></a>
			{/if}
		</section>
	{/if}

	<nav class="flex flex-wrap gap-2" aria-label="Which entries">
		{#each filters as f (f.label)}
			<a href={f.href} class={chip(f.active)} aria-current={f.active ? 'true' : undefined}><f.icon class="size-4" aria-hidden="true" />{f.label}</a>
		{/each}
	</nav>

	{#if data.before}<p class="text-muted-foreground text-sm">Older entries. <a href={`${base}${filterQs ? `?${filterQs.slice(1)}` : ''}`} class="underline">Back to the newest</a></p>{/if}
	{#if pages.items.length}
		<ul class="space-y-3">
			{#each pages.items as e (e.id)}<li><LogEntryCard entry={e} slug={w.slug} /></li>{/each}
		</ul>
		{#if pages.hasMore}
			<ShowOlder href={`${base}?before=${pages.lastId}${filterQs}`} label="Show older entries" loading={pages.loading} error={pages.error} onclick={pages.next} />
		{/if}
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Logbook class="mx-auto size-10" aria-hidden="true" />
			<p>{data.open || data.photos ? 'No entries like that yet.' : canWrite ? 'No entries yet. Choose “New entry” to write the first one.' : 'No entries yet.'}</p>
		</div>
	{/if}
</div>
