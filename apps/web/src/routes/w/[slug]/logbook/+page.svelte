<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import EmptyState from '#lib/components/empty-state.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import Seo from '#lib/components/seo.svelte';
	import { findableWorkshop } from '#lib/seo.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Icon from '#lib/icons.js';
	import LogEntryCard from '#lib/components/log-entry-card.svelte';
	import LogEntryForm from '#lib/components/log-entry-form.svelte';
	import EntryTargetPicker from '#lib/components/entry-target-picker.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import { Paged } from '#lib/paged.svelte.js';
	import { itemHref, kindOf, statusLabel, LOG_KINDS, type LogKind } from '#lib/assets.js';
	import { compactCount } from '#lib/format.js';
	import type { WorkshopLogbookEntry } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/w/${w.slug}/logbook`);
	const canWrite = $derived(data.log.can_write);
	// The filters as a query string: one kind (or all), then only open ones and/or with photos.
	const qsOf = (f: { kind: LogKind | ''; open: boolean; photos: boolean }) =>
		[f.kind && `kind=${f.kind}`, f.open && f.kind !== 'tools' && 'open=1', f.photos && 'photos=1'].filter(Boolean).join('&');
	const hrefOf = (f: { kind: LogKind | ''; open: boolean; photos: boolean }) => {
		const q = qsOf(f);
		return q ? `${base}?${q}` : base;
	};
	const now = $derived({ kind: data.kind, open: data.open, photos: data.photos });
	const filterQs = $derived(qsOf(now) ? `&${qsOf(now)}` : '');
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
	const kinds = $derived([
		{ kind: '' as const, label: 'All', icon: Icon.Logbook },
		{ kind: 'repairs' as const, label: 'Repairs', icon: Icon.Device },
		{ kind: 'projects' as const, label: 'Projects', icon: Icon.Project },
		{ kind: 'tools' as const, label: 'Tools', icon: Icon.Tool }
	]);
	const chip = (active: boolean) =>
		`inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium ${active ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
	const shown = $derived(kinds.find((k) => k.kind === data.kind) ?? kinds[0]);
	const onlyCount = $derived(Number(data.open) + Number(data.photos));
	const onlyLabel = $derived([data.open && 'Open only', data.photos && 'With photos'].filter(Boolean).join(' · '));
	// Changing what is shown keeps the page where it is (the menus sit below the bench).
	const stay = (href: string) => goto(href, { reset: false });
	const BENCH_SHOWN = 4;
	// On the bench, following the kind chosen (tools are never on it).
	const benchGroups = $derived(
		[
			{ kind: 'repairs' as const, title: 'Repairs on the bench', all: 'All repairs', items: data.bench.repairs, total: data.bench.repairsTotal },
			{ kind: 'projects' as const, title: 'Projects on the bench', all: 'All projects', items: data.bench.projects, total: data.bench.projectsTotal }
		].filter((g) => g.items.length && (!data.kind || data.kind === g.kind))
	);
	const emptyText = $derived(
		data.kind || data.open || data.photos ? 'Try another filter.' : canWrite ? 'Choose “New entry” above and write down the first step: what you found, measured or fixed.' : 'The workshop’s repairs and projects show their steps here.'
	);
</script>

<Seo title={`Logbook · ${w.name}`} description={`The logbook of ${w.name}: what was done on its repairs, projects and tools.`} noindex={!findableWorkshop(w) || page.url.search !== '' || data.log.entries.length === 0} />

<div class="space-y-6">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl">
			<Icon.Logbook class="text-muted-foreground size-6" aria-hidden="true" />Logbook <span class="text-muted-foreground text-base font-normal">{compactCount(data.log.total)}</span>
		</h2>
		{#if canWrite}<EntryTargetPicker slug={w.slug} repairs={data.bench.repairs} projects={data.bench.projects} start={data.kind ? LOG_KINDS[data.kind] : ''} />{/if}
	</div>

	<!-- Writing: the form for the item chosen (?for=), the same as on its page. -->
	{#if data.target}
		{@const t = data.target}
		{@const k = kindOf(t.kind, t.vehicle_type)}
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

	<!-- On the bench: repairs not done and projects not working yet, latest worked on first, each one tap from a new entry. -->
	{#each benchGroups as g (g.kind)}
		<section class="space-y-2" aria-labelledby={`bench-${g.kind}`}>
			<h3 id={`bench-${g.kind}`} class="text-muted-foreground text-sm font-medium">{g.title} <span class="font-normal">{g.total}</span></h3>
			<ul class="grid gap-2 sm:grid-cols-2">
				{#each g.items.slice(0, BENCH_SHOWN) as d (d.id)}
					<li class="flex items-center gap-3 rounded-lg border p-2">
						<a href={itemHref(w.slug, d.kind, d.id)} class="flex min-w-0 flex-1 items-center gap-3">
							<span class="bg-muted text-muted-foreground flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-md border">
								{#if d.cover_thumb_url}<img src={smallUrl(d.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}{@const K = kindOf(d.kind, d.vehicle_type).icon}<K class="size-5" aria-hidden="true" />{/if}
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
			{#if g.total > BENCH_SHOWN}
				<a href={`/w/${w.slug}/${g.kind}`} class="text-muted-foreground inline-flex items-center gap-1 text-sm underline">{g.all}<Icon.Next class="size-4" aria-hidden="true" /></a>
			{/if}
		</section>
	{/each}

	<!-- Which entries: Show (one kind, or all) and Filter (open ones only, with photos); without JavaScript, the same choices as links. -->
	<div class="flex flex-wrap items-center gap-2">
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="outline" class="h-11 text-base">
						<shown.icon data-icon="inline-start" class="size-5" aria-hidden="true" /> Show: {shown.label}<Icon.Expand data-icon="inline-end" class="text-muted-foreground size-4" aria-hidden="true" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="start" class="min-w-56">
				{#each kinds as k (k.label)}
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => stay(hrefOf({ ...now, kind: k.kind }))}>
						<Icon.Selected class="size-5 {data.kind === k.kind ? '' : 'invisible'}" aria-hidden="true" /><k.icon class="text-muted-foreground size-5" aria-hidden="true" />{k.label}
					</DropdownMenu.Item>
				{/each}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button {...props} variant="outline" class="h-11 text-base" aria-label={onlyCount ? `Filter: ${onlyLabel}` : 'Filter'}>
						<Icon.Filter data-icon="inline-start" class="size-5" aria-hidden="true" /> Filter{#if onlyCount}<span class="bg-primary text-primary-foreground grid size-5 place-items-center rounded-full text-xs font-semibold tabular-nums" aria-hidden="true">{onlyCount}</span>{/if}
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="start" class="min-w-56">
				{#if data.kind !== 'tools'}
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => stay(hrefOf({ ...now, open: !data.open }))}>
						<Icon.Selected class="size-5 {data.open ? '' : 'invisible'}" aria-hidden="true" /><Icon.Unfinished class="text-muted-foreground size-5" aria-hidden="true" />Open only
					</DropdownMenu.Item>
				{/if}
				<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => stay(hrefOf({ ...now, photos: !data.photos }))}>
					<Icon.Selected class="size-5 {data.photos ? '' : 'invisible'}" aria-hidden="true" /><Icon.Gallery class="text-muted-foreground size-5" aria-hidden="true" />With photos
				</DropdownMenu.Item>
				{#if onlyCount}
					<DropdownMenu.Separator />
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => stay(hrefOf({ ...now, open: false, photos: false }))}>
						<Icon.Cancel class="size-5" aria-hidden="true" />Clear filter
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		{#if onlyCount}<p class="text-muted-foreground text-sm">{onlyLabel}</p>{/if}
	</div>
	<noscript>
		<nav class="flex flex-wrap gap-2" aria-label="Which entries">
			{#each kinds as k (k.label)}<a href={hrefOf({ ...now, kind: k.kind })} class={chip(data.kind === k.kind)} data-sveltekit-reset="false">{k.label}</a>{/each}
			{#if data.kind !== 'tools'}<a href={hrefOf({ ...now, open: !data.open })} class={chip(data.open)}>Open only</a>{/if}
			<a href={hrefOf({ ...now, photos: !data.photos })} class={chip(data.photos)}>With photos</a>
		</nav>
	</noscript>

	{#if data.before}<p class="text-muted-foreground text-sm">Older entries. <a href={`${base}${filterQs ? `?${filterQs.slice(1)}` : ''}`} class="underline">Back to the newest</a></p>{/if}
	{#if pages.items.length}
		<ul class="space-y-3">
			{#each pages.items as e (e.id)}<li><LogEntryCard entry={e} slug={w.slug} /></li>{/each}
		</ul>
		{#if pages.hasMore}
			<ShowOlder href={`${base}?before=${pages.lastId}${filterQs}`} label="Show older entries" loading={pages.loading} error={pages.error} onclick={pages.next} />
		{/if}
	{:else}
		<EmptyState icon={Icon.Logbook} title={data.kind || data.open || data.photos ? 'No entries like that yet' : 'No logbook entries yet'} text={emptyText} />
	{/if}
</div>
