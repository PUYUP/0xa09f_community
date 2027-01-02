<!--
  A workshop's list of items, for its four sections: Repairs (devices being
  repaired), Projects (things being built), Tools and Parts (what the other
  two use). Search (a plain GET form), a Filter menu (status, tools needing
  attention or calibration, or parts running low), Add, the cards, labels for the page
  and the pages. Coming back from an item scrolls to its card and makes it
  glow.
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
	import { itemHref, SECTION_LABEL, statusesFor, statusLabel, statusTitle, type Section } from '#lib/assets.js';
	import { vehiclesOnly, WORK_FIELDS, worksOnBoth } from '#lib/fields.js';
	import { compactCount } from '#lib/format.js';
	import { NOT_RECORDED, OUTCOMES, outcomeOf } from '#lib/outcomes.js';
	import { rememberInventoryList } from '#lib/inventory-back.js';
	import type { AssetList } from '#lib/server/api.js';

	type ListData = {
		list: AssetList;
		section: Section;
		kind: string;
		q: string;
		/** electronics or vehicles only ('' both) */
		field: string;
		status: string;
		/** repairs that ended so, or 'unrecorded' */
		outcome: string;
		attention: boolean;
		/** tools to calibrate within 30 days, or sooner */
		due: boolean;
		/** parts gone or below the minimum kept */
		low: boolean;
		/** vehicles with parts at a specialist */
		sent: boolean;
		/** repairs done under this service only */
		service?: { id: number; name: string } | null;
		pages: number;
	};
	let { data, slug, fields = ['electronics'] }: { data: ListData; slug: string; /** what the workshop works on */ fields?: string[] } = $props();
	const both = $derived(worksOnBoth(fields));
	const vehicles = $derived(vehiclesOnly(fields));
	// Parts at a specialist: of vehicles only, so not offered where there are none.
	const canSend = $derived(fields.includes('vehicle') && data.field !== 'electronics');

	const section = $derived(data.section);
	const base = $derived(`/w/${slug}/${section}`);
	const counts = $derived(data.list.counts);
	const statuses = $derived(statusesFor(data.kind, vehicles || data.field === 'vehicle' ? 'other' : ''));
	const outcomes = [...OUTCOMES, { value: 'unrecorded', label: NOT_RECORDED }];
	// Per section: its icon, one of it (and several), what the empty list says.
	const SECTIONS = $derived<Record<Section, { icon: typeof Icon.Device; one: string; many: string; empty: string; emptyHint: string }>>({
		repairs: { icon: vehicles ? Icon.Car : Icon.Device, one: 'repair', many: 'repairs', empty: 'No repairs yet', emptyHint: vehicles ? 'Add a car or motorcycle you are restoring or repairing: its logbook keeps every step, and others can help when you are stuck.' : 'Add a device you are repairing or restoring: its logbook keeps every step, and others can help when you are stuck.' },
		projects: { icon: Icon.Project, one: 'project', many: 'projects', empty: 'No projects yet', emptyHint: vehicles ? 'Add what you are building, a café racer or an engine on the stand: its parts list, its logbook and its photos in one place.' : 'Add what you are building, an Arduino gadget or a kit: its parts list, its logbook and its photos in one place.' },
		tools: { icon: Icon.Tool, one: 'tool', many: 'tools', empty: 'No tools yet', emptyHint: 'Add your instruments and tools: each keeps its own logbook, condition and the jobs it was used on.' },
		parts: { icon: Icon.Part, one: 'part', many: 'parts', empty: 'No parts yet', emptyHint: 'Add the parts you keep: repairs and projects take them from stock, and the shopping list fills itself.' }
	});
	const about = $derived(SECTIONS[section]);
	const addHref = $derived(`${base}/new${data.field ? `?field=${data.field}` : ''}`);

	// A list address, with the search kept unless said otherwise.
	const href = (pageNo = 1, o: { status?: string; outcome?: string; attention?: boolean; due?: boolean; low?: boolean; sent?: boolean; q?: string; service?: number; field?: string } = {}) => {
		const p = new URLSearchParams();
		const field = o.field ?? data.field; // stays until another is chosen
		if (field) p.set('field', field);
		const q = o.q ?? data.q;
		if (q) p.set('q', q);
		if (o.service) p.set('service', String(o.service));
		if (o.status) p.set('status', o.status);
		if (o.outcome) p.set('outcome', o.outcome);
		if (o.attention) p.set('attention', '1');
		if (o.due) p.set('due', '1');
		if (o.low) p.set('low', '1');
		if (o.sent) p.set('sent', '1');
		if (pageNo > 1) p.set('page', String(pageNo));
		const s = p.toString();
		return s ? `${base}?${s}` : base;
	};
	const current = $derived({ status: data.status, outcome: data.outcome, attention: data.attention, due: data.due, low: data.low, sent: data.sent, service: data.service?.id });
	const filtered = $derived(!!(data.q || data.status || data.outcome || data.attention || data.due || data.low || data.sent || data.service));
	const filterLabel = $derived(
		[data.service ? `Service: ${data.service.name}` : '', data.status ? statusLabel(data.status) : data.outcome ? (outcomeOf(data.outcome)?.label ?? NOT_RECORDED) : data.attention ? 'Needs attention' : data.due ? 'Calibration due' : data.low ? 'Running low' : data.sent ? 'Parts sent out' : '']
			.filter(Boolean)
			.join(' · ')
	);
	const chip = (active: boolean) =>
		`inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium ${active ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
	// Labels for the page: the section's label sheet reads the same query.
	const labelsHref = $derived(`/w/${slug}/${section}/labels${page.url.search}`);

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
	<!-- The section and how many, Add on the right (full width on phones). -->
	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl">
			<about.icon class="text-muted-foreground size-6" aria-hidden="true" />
			{SECTION_LABEL[section]} <span class="text-muted-foreground text-base font-normal">{compactCount(counts[data.kind as keyof typeof counts] ?? 0)}</span>
		</h2>
		{#if data.list.can_add}
			<Button href={addHref} class="h-11 w-full text-base sm:w-auto"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add {about.one}</Button>
		{/if}
	</div>

	{#if both}
		<!-- A workshop that does both: the two are never mixed up, and can be looked at apart. -->
		<nav class="flex flex-wrap gap-2" aria-label="Electronics or vehicles">
			{#each [{ value: '', label: 'All', icon: Icon.BothFields }, ...WORK_FIELDS] as f (f.value)}
				<a href={href(1, { ...current, field: f.value })} class={chip(data.field === f.value)} aria-current={data.field === f.value ? 'true' : undefined} data-sveltekit-reset="false"><f.icon class="size-4" aria-hidden="true" />{f.label}</a>
			{/each}
		</nav>
	{/if}

	<!-- Search (a plain GET form: works without JavaScript; it keeps the
	     filter), then the Filter menu. -->
	<div class="flex gap-2">
		<form method="GET" action={base} role="search" class="flex min-w-0 flex-1 gap-2" data-sveltekit-reset="false">
			{#if data.field}<input type="hidden" name="field" value={data.field} />{/if}
			{#if data.status}<input type="hidden" name="status" value={data.status} />{/if}
			{#if data.outcome}<input type="hidden" name="outcome" value={data.outcome} />{/if}
			{#if data.service}<input type="hidden" name="service" value={data.service.id} />{/if}
			{#if data.attention}<input type="hidden" name="attention" value="1" />{/if}
			{#if data.due}<input type="hidden" name="due" value="1" />{/if}
			{#if data.low}<input type="hidden" name="low" value="1" />{/if}
			{#if data.sent}<input type="hidden" name="sent" value="1" />{/if}
			<label for="items-search" class="sr-only">Search {SECTION_LABEL[section].toLowerCase()}</label>
			<div class="relative min-w-0 flex-1">
				<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
				<Input id="items-search" name="q" type="search" value={data.q} maxlength={200} enterkeyhint="search" placeholder={section === 'projects' ? 'Name or notes' : section === 'parts' ? 'Name, number or place' : 'Name, brand, model or serial'} class="h-11 pl-10 text-base" />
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
				{#if section === 'tools'}
					<DropdownMenu.Label class="text-muted-foreground text-sm font-normal">Condition</DropdownMenu.Label>
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(1, { attention: true }), { reset: false })}>
						<Icon.Selected class="size-5 {data.attention ? '' : 'invisible'}" aria-hidden="true" />Needs attention
					</DropdownMenu.Item>
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(1, { due: true }), { reset: false })}>
						<Icon.Selected class="size-5 {data.due ? '' : 'invisible'}" aria-hidden="true" />Calibration due
					</DropdownMenu.Item>
				{:else if section === 'parts'}
					<DropdownMenu.Label class="text-muted-foreground text-sm font-normal">Stock</DropdownMenu.Label>
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(1, { low: true }), { reset: false })}>
						<Icon.Selected class="size-5 {data.low ? '' : 'invisible'}" aria-hidden="true" />Running low
					</DropdownMenu.Item>
				{:else}
					<DropdownMenu.Label class="text-muted-foreground text-sm font-normal">{statusTitle(data.kind)}</DropdownMenu.Label>
					{#each statuses as st (st.value)}
						<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(1, { status: st.value, service: data.service?.id }), { reset: false })}>
							<Icon.Selected class="size-5 {data.status === st.value ? '' : 'invisible'}" aria-hidden="true" />{st.label}
						</DropdownMenu.Item>
					{/each}
					{#if canSend}
						<DropdownMenu.Separator />
						<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(1, { sent: true }), { reset: false })}>
							<Icon.Selected class="size-5 {data.sent ? '' : 'invisible'}" aria-hidden="true" />Parts sent out
						</DropdownMenu.Item>
					{/if}
					{#if data.kind === 'device'}
						<DropdownMenu.Separator />
						<DropdownMenu.Label class="text-muted-foreground text-sm font-normal">Outcome</DropdownMenu.Label>
						{#each outcomes as o (o.value)}
							<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(1, { outcome: o.value, service: data.service?.id }), { reset: false })}>
								<Icon.Selected class="size-5 {data.outcome === o.value ? '' : 'invisible'}" aria-hidden="true" />{o.label}
							</DropdownMenu.Item>
						{/each}
					{/if}
				{/if}
				{#if filterLabel}
					<DropdownMenu.Separator />
					<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => goto(href(), { reset: false })}>
						<Icon.Cancel class="size-5" aria-hidden="true" />Clear filter
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</div>

	<!-- Without JavaScript the Filter menu cannot open: the same choices as links. -->
	<noscript>
		<nav class="flex flex-wrap gap-2" aria-label="Filter">
			{#if section === 'tools'}
				<a href={href(1, { attention: true })} class={chip(data.attention)}>Needs attention</a>
				<a href={href(1, { due: true })} class={chip(data.due)}>Calibration due</a>
			{:else if section === 'parts'}
				<a href={href(1, { low: true })} class={chip(data.low)}>Running low</a>
			{:else}
				{#each statuses as st (st.value)}<a href={href(1, { status: st.value, service: data.service?.id })} class={chip(data.status === st.value)}>{st.label}</a>{/each}
				{#if canSend}<a href={href(1, { sent: true })} class={chip(data.sent)}>Parts sent out</a>{/if}
				{#if data.kind === 'device'}{#each outcomes as o (o.value)}<a href={href(1, { outcome: o.value, service: data.service?.id })} class={chip(data.outcome === o.value)}>{o.label}</a>{/each}{/if}
			{/if}
		</nav>
	</noscript>

	{#if data.list.calibrations_overdue && !filtered}
		<p class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border px-4 py-3 text-base">
			<span class="size-2.5 shrink-0 rounded-full bg-red-600" aria-hidden="true"></span>
			<span class="min-w-0 flex-1">{data.list.calibrations_overdue === 1 ? 'One tool is' : `${data.list.calibrations_overdue} tools are`} past the calibration date.</span>
			<a href={href(1, { due: true })} class="inline-flex min-h-8 items-center gap-1.5 font-medium underline"><Icon.Readings class="size-4" aria-hidden="true" />See what is due</a>
		</p>
	{/if}

	{#if data.list.sent_out_overdue && !filtered}
		<p class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border px-4 py-3 text-base">
			<span class="size-2.5 shrink-0 rounded-full bg-red-600" aria-hidden="true"></span>
			<span class="min-w-0 flex-1">{data.list.sent_out_overdue === 1 ? 'Parts of one vehicle are' : `Parts of ${data.list.sent_out_overdue} vehicles are`} not back on the day they were promised for.</span>
			<a href={href(1, { sent: true })} class="inline-flex min-h-8 items-center gap-1.5 font-medium underline"><Icon.SentOut class="size-4" aria-hidden="true" />See what is out</a>
		</p>
	{/if}

	{#if filtered}
		<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-base" role="status">
			<span>
				{data.list.total} {data.list.total === 1 ? about.one : about.many}{#if data.q}{' '}matching <strong class="text-foreground">“{data.q}”</strong>{/if}{#if filterLabel}{' '}· <strong class="text-foreground">{filterLabel}</strong>{/if}
			</span>
			{#if filterLabel}
				<a href={href()} class="inline-flex items-center gap-1.5 underline"><Icon.Cancel class="size-4" aria-hidden="true" />Clear filter</a>
			{/if}
			{#if data.q}
				<a href={href(1, { ...current, q: '' })} class="inline-flex items-center gap-1.5 underline"><Icon.ClearSearch class="size-4" aria-hidden="true" />Clear search</a>
			{/if}
		</p>
	{/if}

	{#if data.list.assets.length === 0}
		{#if data.list.page > 1}
			<EmptyState icon={about.icon} title="Nothing on this page">
				<Button href={href(1, current)} variant="outline" class="h-11 text-base"><Icon.Back data-icon="inline-start" class="size-5" aria-hidden="true" /> First page</Button>
			</EmptyState>
		{:else if filtered}
			<EmptyState icon={Icon.Search} title="Nothing matches" text={`Try other words${filterLabel ? ' or another filter' : ''}.`}>
				{#if data.q}<Button href={href(1, { ...current, q: '' })} variant="outline" class="h-11 text-base"><Icon.ClearSearch data-icon="inline-start" class="size-5" aria-hidden="true" /> Clear search</Button>{/if}
			</EmptyState>
		{:else}
			<EmptyState icon={about.icon} title={about.empty} text={data.list.can_add ? about.emptyHint : `${SECTION_LABEL[section]} added here show up on this page.`}>
				{#if data.list.can_add}<Button href={addHref} class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a {about.one}</Button>{/if}
			</EmptyState>
		{/if}
	{:else}
		<section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" aria-label={SECTION_LABEL[section]}>
			{#each data.list.assets as a (a.id)}
				<AssetCard asset={a} href={itemHref(slug, a.kind, a.id)} id={`asset-${a.id}`} mark={both} />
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
					<Button href={href(data.list.page - 1, current)} variant="outline" class="h-11 text-base" rel="prev"><Icon.Previous data-icon="inline-start" class="size-5" aria-hidden="true" /> Previous</Button>
				{:else}<span></span>{/if}
				<span class="text-muted-foreground text-base">Page {data.list.page} of {data.pages}</span>
				{#if data.list.page < data.pages}
					<Button href={href(data.list.page + 1, current)} variant="outline" class="h-11 text-base" rel="next">Next <Icon.Next data-icon="inline-end" class="size-5" aria-hidden="true" /></Button>
				{:else}<span></span>{/if}
			</nav>
		{/if}
	{/if}
</div>
