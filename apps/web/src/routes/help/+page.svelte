<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import HelpCard from '#lib/components/help-card.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import type { HelpItem, HelpPage } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const kind = $derived(page.url.searchParams.get('kind') ?? '');
	const solved = $derived(page.url.searchParams.get('show') === 'solved');
	// Links keep the other choice: Needs help / Solved, and the kind.
	const qs = (o: { show?: boolean; kind?: string; before?: number }) => {
		const p = new URLSearchParams();
		if (o.show ?? solved) p.set('show', 'solved');
		const k = o.kind ?? kind;
		if (k) p.set('kind', k);
		if (o.before) p.set('before', String(o.before));
		return p.toString();
	};
	const FILTERS = [
		{ value: '', label: 'All', icon: Icon.HelpWanted },
		{ value: 'repairs', label: 'Repairs', icon: Icon.Device },
		{ value: 'projects', label: 'Projects', icon: Icon.Project }
	];
	const filterHref = (k: string) => `/help${qs({ kind: k }) ? `?${qs({ kind: k })}` : ''}`;
	const showHref = (sv: boolean) => `/help${qs({ show: sv, kind }) ? `?${qs({ show: sv, kind })}` : ''}`;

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
		const seen = new Set(data.help.items.map((i) => i.request_id));
		return [...data.help.items, ...older.filter((i) => !seen.has(i.request_id))];
	});
	const hasMore = $derived(next ? next.hasMore : data.help.has_more);
	const lastId = $derived(items.at(-1)?.request_id ?? 0);
	const olderHref = $derived(`/help?${qs({ before: lastId })}`);

	async function loadOlder(e: MouseEvent) {
		e.preventDefault();
		loading = true;
		error = '';
		try {
			const res = await fetch(`/help/more?${qs({ before: lastId })}`);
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

<Seo title="Needs help" description="Repairs, restorations and projects where their makers are stuck: answer with a tip, a measurement to take or a diagram." path="/help" noindex={Boolean(kind || solved || page.url.searchParams.get('before'))} />

<section class="space-y-4" aria-labelledby="help-page-title">
	<div class="space-y-1">
		<h1 id="help-page-title" class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.HelpWanted class="size-7 text-amber-600" aria-hidden="true" />Needs help</h1>
		<p class="text-muted-foreground text-base">
			{#if solved}
				Problems solved with help from the community, and the answers that did it.
			{:else}
				{data.help.total === 0 ? 'Nobody is stuck right now.' : data.help.total === 1 ? '1 repair or project is stuck.' : `${data.help.total} repairs and projects are stuck.`}
				A tip, a measurement to take or a diagram can be all it takes.
			{/if}
		</p>
	</div>

	<FieldFilter nothing={!items.length} />

	<!-- Needs help / Solved: what is open, and what was solved (with the answer). -->
	<nav class="grid grid-cols-2 border-b" aria-label="Help requests">
		{#each [{ sv: false, label: 'Needs help', n: data.help.total, icon: Icon.HelpWanted }, { sv: true, label: 'Solved', n: data.help.solved_total, icon: Icon.Selected }] as t (t.label)}
			{@const active = solved === t.sv}
			<a href={showHref(t.sv)} data-sveltekit-noscroll aria-current={active ? 'page' : undefined} class="-mb-px flex items-center justify-center gap-1.5 border-b-2 px-3 py-2 text-xs font-medium no-underline sm:text-sm {active ? 'border-primary text-foreground' : 'text-muted-foreground hover:text-foreground border-transparent'}">
				<t.icon class="size-4" aria-hidden="true" />{t.label}{#if t.n}<span class="tabular-nums">({t.n})</span>{/if}
			</a>
		{/each}
	</nav>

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
			{#each items as it (it.request_id)}<li><HelpCard item={it} plain /></li>{/each}
		</ul>
		{#if hasMore}<ShowOlder href={olderHref} label="Show more" {loading} {error} onclick={loadOlder} />{/if}
	{:else}
		{#if solved}
			<EmptyState icon={Icon.Selected} title="Nothing solved yet" text="When an answer helps someone, the problem and the answer show up here." />
		{:else}
			<EmptyState icon={Icon.HelpWanted} title="Nobody is stuck right now" text="Stuck on a repair or a project yourself? Open it and choose “Ask for help”: it reaches everyone.">
				<Button href="/workshops" variant="outline" class="h-11 text-base"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> Your workshops</Button>
			</EmptyState>
		{/if}
	{/if}
</section>
