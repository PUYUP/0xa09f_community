<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import AssetCard from '#lib/components/asset-card.svelte';
	import { KINDS } from '#lib/assets.js';
	import { compactCount } from '#lib/format.js';
	import { page } from '$app/state';
	import { rememberInventoryList } from '#lib/inventory-back.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/workshops/${w.slug}/inventory`);
	const counts = $derived(data.list.counts);
	const all = $derived(Object.values(counts).reduce((s, n) => s + (n ?? 0), 0));
	const filters = $derived([
		{ value: '', label: 'All', count: all, icon: Icon.Inventory },
		...KINDS.filter((k) => k.value in counts).map((k) => ({ value: k.value, label: k.plural, count: counts[k.value] ?? 0, icon: k.icon }))
	]);
	const href = (kind: string, page = 1) => {
		const p = new URLSearchParams();
		if (kind) p.set('kind', kind);
		if (page > 1) p.set('page', String(page));
		const s = p.toString();
		return s ? `${base}?${s}` : base;
	};
	// Back from an item (#asset-<id>): make its card glow (the browser has
	// already scrolled to it).
	$effect(() => {
		const id = page.url.hash.slice(1);
		const card = id.startsWith('asset-') ? document.getElementById(id) : null;
		if (!card) return;
		card.classList.remove('is-found');
		void card.offsetWidth; // restart the animation
		card.classList.add('is-found');
		const t = setTimeout(() => card.classList.remove('is-found'), 1700);
		return () => clearTimeout(t);
	});
	// Remember where the list is (kind, page) for the items' back link.
	$effect(() => rememberInventoryList(w.slug, page.url.pathname + page.url.search));
	const addHref = $derived(`${base}/new${data.kind ? `?kind=${data.kind}` : ''}`);
</script>

<Seo title={`Inventory · ${w.name}`} description={`Devices and tools of ${w.name} on a09f.`} noindex />

<div class="space-y-6">
	<!-- Phones: the kinds as icon-over-label tiles in one even row, then a
	     full-width Add button. Wider screens: a row of pills, Add on the right. -->
	<div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
		<nav class="grid gap-1 sm:flex sm:flex-wrap sm:gap-2 {filters.length === 4 ? 'grid-cols-4' : 'grid-cols-3'}" aria-label="Show">
			{#each filters as f (f.value)}
				{@const active = data.kind === f.value}
				<a
					href={href(f.value)}
					aria-current={active ? 'page' : undefined}
					class="flex min-w-0 flex-col items-center gap-0.5 rounded-lg border px-0.5 py-2 text-center text-sm leading-tight font-medium max-[359px]:text-xs sm:h-10 sm:flex-row sm:gap-1.5 sm:rounded-full sm:px-3.5 sm:py-0 {active
						? 'bg-primary text-primary-foreground border-primary'
						: 'hover:bg-muted'}"
				>
					<f.icon class="size-5 sm:size-4" aria-hidden="true" />
					<span>{f.label} <span class="font-normal {active ? 'opacity-80' : 'text-muted-foreground'}">{compactCount(f.count)}</span></span>
				</a>
			{/each}
		</nav>
		{#if data.list.can_add}
			<Button href={addHref} class="h-11 w-full text-base sm:w-auto"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add to inventory</Button>
		{/if}
	</div>

	{#if data.list.assets.length === 0}
		<div class="text-muted-foreground space-y-3 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Inventory class="mx-auto size-10" aria-hidden="true" />
			<p>
				{#if data.list.page > 1}
					Nothing on this page. <a class="underline" href={href(data.kind)}>Go to the first page</a>.
				{:else if data.list.can_add}
					Nothing here yet. Add the devices you are repairing, your tools and your parts.
				{:else}
					Nothing here yet.
				{/if}
			</p>
		</div>
	{:else}
		<section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" aria-label="Inventory">
			{#each data.list.assets as a (a.id)}
				<AssetCard asset={a} href={`${base}/${a.id}`} id={`asset-${a.id}`} />
			{/each}
		</section>
		{#if data.pages > 1}
			<nav class="flex items-center justify-between gap-3" aria-label="Pages">
				{#if data.list.page > 1}
					<Button href={href(data.kind, data.list.page - 1)} variant="outline" class="h-11 text-base" rel="prev"><Icon.Previous data-icon="inline-start" class="size-5" aria-hidden="true" /> Previous</Button>
				{:else}<span></span>{/if}
				<span class="text-muted-foreground text-base">Page {data.list.page} of {data.pages}</span>
				{#if data.list.page < data.pages}
					<Button href={href(data.kind, data.list.page + 1)} variant="outline" class="h-11 text-base" rel="next">Next <Icon.Next data-icon="inline-end" class="size-5" aria-hidden="true" /></Button>
				{:else}<span></span>{/if}
			</nav>
		{/if}
	{/if}
</div>
