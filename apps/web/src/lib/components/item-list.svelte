<!--
  A workshop's list of items, for its three sections: Repairs (devices being
  repaired), Projects (things being built) and the Inventory (tools and parts,
  what the other two use). Search (a plain GET form), a Filter menu (status,
  or tools needing attention), the kinds (Inventory only), Add, the cards,
  labels for the page, the shopping list (members) and the pages. Coming back
  from an item scrolls to its card and makes it glow.
-->
<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import AssetCard from '#lib/components/asset-card.svelte';
	import { itemHref, KINDS, SECTION_LABEL, statusesFor, statusLabel, statusTitle, type Section } from '#lib/assets.js';
	import { compactCount } from '#lib/format.js';
	import { rememberInventoryList } from '#lib/inventory-back.js';
	import type { AssetList } from '#lib/server/api.js';

	type ListData = {
		list: AssetList;
		section: Section;
		kind: string;
		q: string;
		status: string;
		attention: boolean;
		/** repairs done under this service only */
		service?: { id: number; name: string } | null;
		pages: number;
	};
	let { data, slug }: { data: ListData; slug: string } = $props();

	const section = $derived(data.section);
	const base = $derived(`/w/${slug}/${section}`);
	const counts = $derived(data.list.counts);
	const inventory = $derived(section === 'inventory');
	// The Inventory's kinds: all of it (tools and parts), tools, parts (members).
	const filters = $derived([
		{ value: '', label: 'All', count: (counts.tool ?? 0) + (counts.part ?? 0), icon: Icon.Inventory },
		...KINDS.filter((k) => (k.value === 'tool' || k.value === 'part') && k.value in counts).map((k) => ({ value: k.value, label: k.plural, count: counts[k.value] ?? 0, icon: k.icon }))
	]);
	const statuses = $derived(statusesFor(data.kind || (section === 'repairs' ? 'device' : section === 'projects' ? 'project' : '')));
	const addLabel = $derived(section === 'repairs' ? 'Add repair' : section === 'projects' ? 'Add project' : 'Add to inventory');
	const addHref = $derived(inventory ? `${base}/new${data.kind ? `?kind=${data.kind}` : ''}` : `${base}/new`);

	// A list address. The search stays when the kind changes; the status and
	// attention filters are dropped then.
	const href = (kind: string, pageNo = 1, o: { status?: string; attention?: boolean; q?: string; service?: number } = {}) => {
		const p = new URLSearchParams();
		if (inventory && kind) p.set('kind', kind);
		const q = o.q ?? data.q;
		if (q) p.set('q', q);
		if (o.service) p.set('service', String(o.service));
		if (o.status) p.set('status', o.status);
		if (o.attention) p.set('attention', '1');
		if (pageNo > 1) p.set('page', String(pageNo));
		const s = p.toString();
		return s ? `${base}?${s}` : base;
	};
	const current = $derived({ status: data.status, attention: data.attention, service: data.service?.id });
	const filtered = $derived(!!(data.q || data.status || data.attention || data.service));
	const filterLabel = $derived(
		[data.service ? `Service: ${data.service.name}` : '', data.status ? statusLabel(data.status) : data.attention ? 'Needs attention' : '']
			.filter(Boolean)
			.join(' · ')
	);
	const chip = (active: boolean) =>
		`inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium ${active ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
	// Labels for the page: the section's label sheet reads the same query.
	const labelsHref = $derived(`/w/${slug}/${section}/labels${page.url.search}`);
	const noun = $derived(section === 'repairs' ? ['repair', 'repairs'] : section === 'projects' ? ['project', 'projects'] : ['item', 'items']);

	// Back from an item (#asset-<id>): make its card glow (the browser has already scrolled to it).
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
	// Remember where the list is (search, filter, page) for the items' back link.
	$effect(() => rememberInventoryList(slug, page.url.pathname + page.url.search));
</script>

<div class="space-y-6">
	{#if !inventory}
		<!-- Repairs and Projects: the section and how many, Add on the right (full width on phones). -->
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl">
				{#if section === 'repairs'}<Icon.Device class="text-muted-foreground size-6" aria-hidden="true" />{:else}<Icon.Project class="text-muted-foreground size-6" aria-hidden="true" />{/if}
				{SECTION_LABEL[section]} <span class="text-muted-foreground text-base font-normal">{compactCount(counts[data.kind as keyof typeof counts] ?? 0)}</span>
			</h2>
			{#if data.list.can_add}
				<Button href={addHref} class="h-11 w-full text-base sm:w-auto"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {addLabel}</Button>
			{/if}
		</div>
	{/if}

	<!-- Search (a plain GET form: works without JavaScript; it keeps the kind
	     and the filter), then the Filter menu. -->
	<div class="flex gap-2">
		<form method="GET" action={base} role="search" class="flex min-w-0 flex-1 gap-2" data-sveltekit-reset="false">
			{#if inventory && data.kind}<input type="hidden" name="kind" value={data.kind} />{/if}
			{#if data.status}<input type="hidden" name="status" value={data.status} />{/if}
			{#if data.service}<input type="hidden" name="service" value={data.service.id} />{/if}
			{#if data.attention}<input type="hidden" name="attention" value="1" />{/if}
			<label for="items-search" class="sr-only">Search {SECTION_LABEL[section].toLowerCase()}</label>
			<div class="relative min-w-0 flex-1">
				<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
				<Input id="items-search" name="q" type="search" value={data.q} maxlength={200} enterkeyhint="search" placeholder={section === 'projects' ? 'Name or notes' : 'Name, brand, model or serial'} class="h-11 pl-10 text-base" />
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
				{#if inventory}
					<DropdownMenu.Label class="text-muted-foreground flex items-center gap-2 text-sm font-normal"><Icon.Tool class="size-4" aria-hidden="true" />Tools</DropdownMenu.Label>
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href('tool', 1, { attention: true }), { reset: false })}>
						<Icon.Selected class="size-5 {data.attention ? '' : 'invisible'}" aria-hidden="true" />Needs attention
					</DropdownMenu.Item>
				{:else}
					<DropdownMenu.Label class="text-muted-foreground text-sm font-normal">{statusTitle(data.kind)}</DropdownMenu.Label>
					{#each statuses as st (st.value)}
						<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(data.kind, 1, { status: st.value, service: data.service?.id }), { reset: false })}>
							<Icon.Selected class="size-5 {data.status === st.value ? '' : 'invisible'}" aria-hidden="true" />{st.label}
						</DropdownMenu.Item>
					{/each}
				{/if}
				{#if filterLabel}
					<DropdownMenu.Separator />
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(data.kind), { reset: false })}>
						<Icon.Cancel class="size-5" aria-hidden="true" />Clear filter
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>

	{#if inventory}
		<!-- Phones: the kinds as icon-over-label tiles in one even row, then a
		     full-width Add button. Wider screens: a row of pills, Add on the right. -->
		<div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
			<nav class="grid gap-1 sm:flex sm:flex-wrap sm:gap-2 {filters.length === 3 ? 'grid-cols-3' : 'grid-cols-2'}" aria-label="Show">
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
				<Button href={addHref} class="h-11 w-full text-base sm:w-auto"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {addLabel}</Button>
			{/if}
		</div>
	{/if}

	<!-- Without JavaScript the Filter menu cannot open: the same choices as links. -->
	<noscript>
		<nav class="flex flex-wrap gap-2" aria-label="Filter">
			{#if inventory}
				<a href={href('tool', 1, { attention: true })} class={chip(data.attention)}>Needs attention</a>
			{:else}
				{#each statuses as st (st.value)}<a href={href(data.kind, 1, { status: st.value, service: data.service?.id })} class={chip(data.status === st.value)}>{st.label}</a>{/each}
			{/if}
		</nav>
	</noscript>

	{#if filtered}
		<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-base" role="status">
			<span>
				{data.list.total} {data.list.total === 1 ? noun[0] : noun[1]}{#if data.q}{' '}matching <strong class="text-foreground">“{data.q}”</strong>{/if}{#if filterLabel}{' '}· <strong class="text-foreground">{filterLabel}</strong>{/if}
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
		{@const EmptyIcon = section === 'repairs' ? Icon.Device : section === 'projects' ? Icon.Project : Icon.Inventory}
		{#if data.list.page > 1}
			<EmptyState icon={EmptyIcon} title="Nothing on this page">
				<Button href={href(data.kind, 1, current)} variant="outline" class="h-11 text-base"><Icon.Back data-icon="inline-start" class="size-5" aria-hidden="true" /> First page</Button>
			</EmptyState>
		{:else if filtered}
			<EmptyState icon={Icon.Search} title="Nothing matches" text={`Try other words${data.status || data.attention ? ' or another filter' : ''}.`}>
				{#if data.q}<Button href={href(data.kind, 1, { ...current, q: '' })} variant="outline" class="h-11 text-base"><Icon.ClearSearch data-icon="inline-start" class="size-5" aria-hidden="true" /> Clear search</Button>{/if}
			</EmptyState>
		{:else if section === 'repairs'}
			<EmptyState icon={EmptyIcon} title="No repairs yet" text={data.list.can_add ? 'Add a device you are repairing or restoring: its logbook keeps every step, and others can help when you are stuck.' : 'Repairs added here show up on this page.'}>
				{#if data.list.can_add}<Button href={addHref} class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a repair</Button>{/if}
			</EmptyState>
		{:else if section === 'projects'}
			<EmptyState icon={EmptyIcon} title="No projects yet" text={data.list.can_add ? 'Add what you are building, an Arduino gadget or a kit: its parts list, its logbook and its photos in one place.' : 'Projects added here show up on this page.'}>
				{#if data.list.can_add}<Button href={addHref} class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a project</Button>{/if}
			</EmptyState>
		{:else}
			<EmptyState icon={EmptyIcon} title="Nothing in the inventory yet" text={data.list.can_add ? 'Add your tools and the parts you keep: repairs and projects take parts from stock, and the shopping list fills itself.' : 'Tools and parts added here show up on this page.'}>
				{#if data.list.can_add}<Button href={addHref} class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add {data.kind === 'part' ? 'a part' : data.kind === 'tool' ? 'a tool' : 'a tool or part'}</Button>{/if}
			</EmptyState>
		{/if}
	{:else}
		<section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" aria-label={SECTION_LABEL[section]}>
			{#each data.list.assets as a (a.id)}
				<AssetCard asset={a} href={itemHref(slug, a.kind, a.id)} id={`asset-${a.id}`} />
			{/each}
		</section>
		<div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap">
			{#if data.list.can_add}
				<!-- Labels with QR codes for the items shown, on A4 label sheets. -->
				<Button href={labelsHref} variant="outline" class="h-11 w-full text-base sm:w-auto">
					<Icon.Label data-icon="inline-start" class="size-5" aria-hidden="true" /> Print labels for this page
				</Button>
			{/if}
		</div>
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
