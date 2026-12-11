<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import AssetCard from '#lib/components/asset-card.svelte';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { goto } from '$app/navigation';
	import { KINDS, STATUSES, statusLabel } from '#lib/assets.js';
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
	// A list address. The search stays when the kind changes; the status and
	// attention filters belong to one kind and are dropped then.
	const href = (kind: string, page = 1, o: { status?: string; attention?: boolean; q?: string } = {}) => {
		const p = new URLSearchParams();
		if (kind) p.set('kind', kind);
		const q = o.q ?? data.q;
		if (q) p.set('q', q);
		if (o.status) p.set('status', o.status);
		if (o.attention) p.set('attention', '1');
		if (page > 1) p.set('page', String(page));
		const s = p.toString();
		return s ? `${base}?${s}` : base;
	};
	// The filters in force, for the pages and the "first page" link.
	const current = $derived({ status: data.status, attention: data.attention });
	const filtered = $derived(!!(data.q || data.status || data.attention));
	const filterLabel = $derived(data.status ? statusLabel(data.status) : data.attention ? 'Needs attention' : '');
	const chip = (active: boolean) =>
		`inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium ${active ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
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
	<!-- Search (a plain GET form: works without JavaScript; it keeps the kind
	     and the filter), then the Filter menu, like the account menu. -->
	<div class="flex gap-2">
	<form method="GET" action={base} role="search" class="flex min-w-0 flex-1 gap-2" data-sveltekit-reset="false">
		{#if data.kind}<input type="hidden" name="kind" value={data.kind} />{/if}
		{#if data.status}<input type="hidden" name="status" value={data.status} />{/if}
		{#if data.attention}<input type="hidden" name="attention" value="1" />{/if}
		<label for="inventory-search" class="sr-only">Search the inventory</label>
		<div class="relative min-w-0 flex-1">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<Input id="inventory-search" name="q" type="search" value={data.q} maxlength={200} enterkeyhint="search" placeholder="Name, brand, model or serial" class="h-11 pl-10 text-base" />
		</div>
		<Button type="submit" variant="outline" class="h-11 text-base"><Icon.Search data-icon="inline-start" class="size-5" aria-hidden="true" /> Search</Button>
	</form>
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="outline" class="relative h-11 text-base" aria-label={filterLabel ? `Filter: ${filterLabel}` : 'Filter'}>
					<Icon.Filter data-icon="inline-start" class="size-5" aria-hidden="true" /> Filter
					{#if filterLabel}<span class="bg-primary ring-background absolute -top-1 -right-1 size-3 rounded-full ring-2" aria-hidden="true"></span>{/if}
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="min-w-60">
			<DropdownMenu.Label class="text-muted-foreground flex items-center gap-2 text-sm font-normal"><Icon.Device class="size-4" aria-hidden="true" />Devices by repair status</DropdownMenu.Label>
			{#each STATUSES as st (st.value)}
				<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href('device', 1, { status: st.value }))}>
					<Icon.Selected class="size-5 {data.status === st.value ? '' : 'invisible'}" aria-hidden="true" />{st.label}
				</DropdownMenu.Item>
			{/each}
			<DropdownMenu.Separator />
			<DropdownMenu.Label class="text-muted-foreground flex items-center gap-2 text-sm font-normal"><Icon.Tool class="size-4" aria-hidden="true" />Tools</DropdownMenu.Label>
			<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href('tool', 1, { attention: true }))}>
				<Icon.Selected class="size-5 {data.attention ? '' : 'invisible'}" aria-hidden="true" />Needs attention
			</DropdownMenu.Item>
			{#if filterLabel}
				<DropdownMenu.Separator />
				<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(data.kind))}>
					<Icon.Cancel class="size-5" aria-hidden="true" />Clear filter
				</DropdownMenu.Item>
			{/if}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
	</div>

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

	<!-- Without JavaScript the Filter menu cannot open: the same choices as links. -->
	<noscript>
		<nav class="flex flex-wrap gap-2" aria-label="Filter">
			{#each STATUSES as st (st.value)}<a href={href('device', 1, { status: st.value })} class={chip(data.status === st.value)}>{st.label}</a>{/each}
			<a href={href('tool', 1, { attention: true })} class={chip(data.attention)}>Needs attention</a>
		</nav>
	</noscript>

	{#if filtered}
		<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-base" role="status">
			<span>
				{data.list.total} {data.list.total === 1 ? 'item' : 'items'}{#if data.q}{' '}matching <strong class="text-foreground">“{data.q}”</strong>{/if}{#if filterLabel}{' '}· <strong class="text-foreground">{filterLabel}</strong>{/if}
			</span>
			{#if filterLabel}
				<a href={href(data.kind)} class="inline-flex items-center gap-1.5 underline"><Icon.Cancel class="size-4" aria-hidden="true" />Clear filter</a>
			{/if}
			{#if data.q}
				<a href={href(data.kind, 1, { ...current, q: '' })} class="inline-flex items-center gap-1.5 underline"><Icon.ClearSearch class="size-4" aria-hidden="true" />Clear search</a>
			{/if}
		</p>
	{/if}

	{#if data.list.assets.length === 0}
		<div class="text-muted-foreground space-y-3 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Inventory class="mx-auto size-10" aria-hidden="true" />
			<p>
				{#if data.list.page > 1}
					Nothing on this page. <a class="underline" href={href(data.kind, 1, current)}>Go to the first page</a>.
				{:else if filtered}
					Nothing matches. Try other words{#if data.status || data.attention} or another filter{/if}.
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
		{#if data.list.can_add}
			<!-- Labels with QR codes for the items shown, on A4 label sheets. -->
			<Button href={`${base}/labels${page.url.search}`} variant="outline" class="h-11 w-full text-base sm:w-auto">
				<Icon.Label data-icon="inline-start" class="size-5" aria-hidden="true" /> Print labels for this page
			</Button>
		{/if}
		{#if data.pages > 1}
			<nav class="flex items-center justify-between gap-3" aria-label="Pages">
				{#if data.list.page > 1}
					<Button href={href(data.kind, data.list.page - 1, current)} variant="outline" class="h-11 text-base" rel="prev"><Icon.Previous data-icon="inline-start" class="size-5" aria-hidden="true" /> Previous</Button>
				{:else}<span></span>{/if}
				<span class="text-muted-foreground text-base">Page {data.list.page} of {data.pages}</span>
				{#if data.list.page < data.pages}
					<Button href={href(data.kind, data.list.page + 1, current)} variant="outline" class="h-11 text-base" rel="next">Next <Icon.Next data-icon="inline-end" class="size-5" aria-hidden="true" /></Button>
				{:else}<span></span>{/if}
			</nav>
		{/if}
	{/if}
</div>
