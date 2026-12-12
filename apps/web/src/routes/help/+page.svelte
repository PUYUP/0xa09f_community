<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import HelpCard from '#lib/components/help-card.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import type { HelpItem, HelpPage } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const kind = $derived(page.url.searchParams.get('kind') ?? '');
	const FILTERS = [
		{ value: '', label: 'All', icon: Icon.HelpWanted },
		{ value: 'repairs', label: 'Repairs', icon: Icon.Device },
		{ value: 'projects', label: 'Projects', icon: Icon.Project }
	];
	const filterHref = (k: string) => (k ? `/help?kind=${k}` : '/help');

	// Older ones added in place; back to the first page when the filter changes.
	let older = $state<HelpItem[]>([]);
	let next = $state<{ hasMore: boolean } | null>(null);
	let loading = $state(false);
	let error = $state('');
	$effect(() => {
		void data.help;
		older = [];
		next = null;
	});
	const items = $derived.by(() => {
		const seen = new Set(data.help.items.map((i) => i.id));
		return [...data.help.items, ...older.filter((i) => !seen.has(i.id))];
	});
	const hasMore = $derived(next ? next.hasMore : data.help.has_more);
	const lastId = $derived(items.at(-1)?.id ?? 0);
	const olderHref = $derived(`/help?${new URLSearchParams({ ...(kind ? { kind } : {}), before: String(lastId) })}`);

	async function loadOlder(e: MouseEvent) {
		e.preventDefault();
		loading = true;
		error = '';
		try {
			const res = await fetch(`/help/more?${new URLSearchParams({ ...(kind ? { kind } : {}), before: String(lastId) })}`);
			const p = (await res.json()) as HelpPage & { message?: string };
			if (!res.ok) throw new Error(p.message ?? 'Could not load more.');
			older = [...older, ...p.items];
			next = { hasMore: p.has_more };
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			loading = false;
		}
	}
</script>

<Seo title="Needs help" description="Repairs and electronics projects where their makers are stuck: answer with a tip, a measurement to take or a schematic." path="/help" noindex={Boolean(kind || page.url.searchParams.get('before'))} />

<section class="space-y-4" aria-labelledby="help-page-title">
	<div class="space-y-1">
		<h1 id="help-page-title" class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.HelpWanted class="size-7 text-amber-600" aria-hidden="true" />Needs help</h1>
		<p class="text-muted-foreground text-base">
			{data.help.total === 0 ? 'Nobody is stuck right now.' : data.help.total === 1 ? '1 repair or project is stuck.' : `${data.help.total} repairs and projects are stuck.`}
			A tip, a measurement to take or a schematic can be all it takes.
		</p>
	</div>

	<nav class="flex flex-wrap gap-2" aria-label="Show">
		{#each FILTERS as f (f.value)}
			{@const active = kind === f.value}
			<a href={filterHref(f.value)} data-sveltekit-noscroll aria-current={active ? 'true' : undefined} class="inline-flex h-9 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium no-underline {active ? 'bg-primary text-primary-foreground border-primary' : 'text-foreground hover:bg-muted'}">
				<f.icon class="size-4" aria-hidden="true" />{f.label}
			</a>
		{/each}
	</nav>

	{#if items.length}
		<ul class="space-y-3">
			{#each items as it (it.id)}<li><HelpCard item={it} /></li>{/each}
		</ul>
		{#if hasMore}<ShowOlder href={olderHref} label="Show more" {loading} {error} onclick={loadOlder} />{/if}
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.HelpWanted class="mx-auto size-10" aria-hidden="true" />
			<p>Nothing here right now. Stuck on a repair or project yourself? Open it and choose “Ask for help”.</p>
		</div>
	{/if}
</section>
