<script lang="ts">
	import { ownerLabel } from '#lib/people.js';
	import { compactCount } from '#lib/format.js';
	import FollowButton from '#lib/components/follow-button.svelte';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import FieldMark from '#lib/components/field-mark.svelte';
	import { vehiclesOnly, worksOnBoth } from '#lib/fields.js';
	import * as Icon from '#lib/icons.js';
	import { page } from '$app/state';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { roleLabel, visibilityLabel } from '#lib/workshop-roles.js';
	import { serviceCategoryLabel } from '#lib/services.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/w/${w.slug}`);
	// Sections of the workshop. Settings is not one of them: it is a button in
	// the header that opens its own page (like creating a workshop).
	const tabs = $derived(
		[
			{ href: base, label: 'Feed', icon: Icon.Feed, show: true },
			// What it offers to others: right after what it does, for visitors
			// too. Hidden while empty, except to those who can add services.
			{
				href: `${base}/services`,
				label: 'Services',
				icon: Icon.Service,
				show: !!w.service_categories?.length || w.permissions.includes('edit_settings')
			},
			{ href: `${base}/logbook`, label: 'Logbook', icon: Icon.Logbook, show: true },
			// Written but not in the logbook yet: quick logs to assign, one's own drafts (its people).
			{ href: `${base}/unfinished`, label: 'Unfinished', icon: Icon.UnfinishedLogs, count: w.unfinished_count, show: !!w.my_role },
			// The work: devices being repaired and things being built (updated often)...
			{ href: `${base}/repairs`, label: 'Repairs', icon: vehiclesOnly(w.fields) ? Icon.Car : Icon.Device, show: true },
			{ href: `${base}/projects`, label: 'Projects', icon: Icon.Project, show: true },
			// ...and what it uses: its parts (members only) and tools.
			{ href: `${base}/parts`, label: 'Parts', icon: Icon.Part, show: !!w.my_role },
			{ href: `${base}/tools`, label: 'Tools', icon: Icon.Tool, show: true },
			// What the open repairs and projects still need to buy (members: parts are).
			{ href: `${base}/shopping`, label: 'Shopping', icon: Icon.Shopping, count: w.to_buy_count, show: !!w.my_role },
			// What was bought, shop by shop (members: prices are).
			{ href: `${base}/receipts`, label: 'Receipts', icon: Icon.Receipt, show: !!w.my_role },
			// What repairs are going to cost (made from a repair): there once there is one; the count: not answered yet.
			{ href: `${base}/estimates`, label: 'Estimates', icon: Icon.Estimate, count: w.open_estimate_count, show: !!w.estimate_count },
			// What customers were billed (made from a repair): there once there is one; the count: not paid yet.
			{ href: `${base}/invoices`, label: 'Invoices', icon: Icon.Invoice, count: w.unpaid_count, show: !!w.invoice_count },
			// What went to another workshop, or is on offer: there once there is one.
			{ href: `${base}/handed-over`, label: 'Handed over', icon: Icon.HandOver, show: !!w.handed_over_count },
			{ href: `${base}/members`, label: 'People', icon: Icon.People, count: w.member_count, show: !!w.my_role },
			{
				href: `${base}/invitations`,
				label: 'Invitations',
				icon: Icon.Email,
				badge: w.pending_invitations,
				show: w.permissions.includes('manage_members')
			}
		].filter((t) => t.show)
	);
	// An item's page is about the item: its name is the heading there.
	const ofItem = $derived(!!page.route.id?.includes('[section=itemsection]/[id]'));
	// Settings is a page of its own: no workshop header or sections around it.
	const standalone = $derived(page.url.pathname === `${base}/settings`);
</script>

{#if standalone}
	{@render children()}
{:else}
<div class="space-y-6">
	<header class="space-y-3">
		<a href={data.back.href} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{data.back.label}</a>
		<div class="flex flex-wrap items-center justify-between gap-4">
			<div class="flex min-w-0 items-center gap-4">
				<WorkshopLogo workshop={w} size="lg" />
				<div class="min-w-0 space-y-1">
					<svelte:element this={ofItem ? 'p' : 'h1'} class="text-2xl font-bold sm:text-3xl">{w.name}</svelte:element>
					<!-- Tells apart workshops with the same name. -->
					{#if w.my_role === 'owner'}
						<p class="text-muted-foreground text-base">by you</p>
					{:else if w.owner_name}
						<p class="text-muted-foreground text-base">
							by {#if w.owner_handle}<a href={`/u/${w.owner_handle}`} class="underline">{ownerLabel(w)}</a>{:else}{w.owner_name}{/if}
						</p>
					{/if}
				</div>
			</div>
			<div class="flex flex-wrap items-center gap-x-4 gap-y-2">
				{#if w.follow}<FollowButton follow={w.follow} what={{ of: 'workshop', key: w.slug }} name={w.name} own={w.my_role === 'owner' && w.member_count === 1} />{/if}
				{#if w.permissions.includes('edit_settings')}
					<Button href={`${base}/settings`} variant="outline" class="h-11 text-base"><Icon.Settings data-icon="inline-start" class="size-5" aria-hidden="true" /> Settings</Button>
				{/if}
			</div>
		</div>
		{#if w.description}
			<p class="text-muted-foreground max-w-3xl text-base whitespace-pre-line sm:text-lg">{w.description}</p>
		{:else if w.permissions.includes('edit_settings')}
			<a href={`${base}/settings`} class="text-muted-foreground inline-block text-base underline">Add a description</a>
		{/if}
		<div class="flex flex-wrap items-center gap-2 text-sm">
			{#if w.my_role}
				<Badge>You are {roleLabel(w.my_role).toLowerCase()}</Badge>
			{:else}
				<Badge variant="secondary">You are visiting</Badge>
			{/if}
			<Badge variant="outline">{visibilityLabel(w.visibility)}</Badge>
			{#if w.demo}<Badge variant="secondary" class="gap-1" title="Made up, to show what a09f keeps: do not take its values over"><Icon.Info class="size-3.5" aria-hidden="true" />Demo: a made-up story</Badge>{/if}
			<FieldMark field={worksOnBoth(w.fields) ? 'both' : w.fields[0]} />
			{#each w.service_categories ?? [] as c (c)}
				<a href={`${base}/services`} class="hover:underline">
					<Badge variant="secondary" class="gap-1"><Icon.Service class="size-3.5" aria-hidden="true" />{serviceCategoryLabel(c)}</Badge>
				</a>
			{/each}
		</div>
	</header>

	<!-- Sections: every one always visible, never behind a scroll.
	     Phones: four icon-over-label tiles per row; a fifth starts a new row.
	     Desktop (lg): a sidebar list. -->
	<!-- The sidebar column stretches to the content's height, so its line runs
	     the full length; the list itself stays in view while scrolling. -->
	<div class="lg:grid lg:grid-cols-[13rem_1fr] lg:gap-8">
		{#if tabs.length > 1}
			<div class="lg:border-r lg:pr-4">
			<nav
				aria-label="Workshop sections"
				class="mb-6 grid grid-cols-4 gap-1 border-b pb-3 transition-[top] duration-300 motion-reduce:transition-none lg:sticky lg:top-[calc(var(--header-offset)+1rem)] lg:mb-0 lg:flex lg:flex-col lg:border-b-0 lg:pb-0"
			>
				{#each tabs as tab (tab.href)}
					{@const active = tab.href === base ? page.url.pathname === base : page.url.pathname.startsWith(tab.href)}
					<a
						href={tab.href}
						aria-current={active ? 'page' : undefined}
						class="look-section flex min-w-0 flex-col items-center gap-1 rounded-lg px-0.5 py-2 text-center text-xs font-medium lg:flex-row lg:gap-3 lg:px-3 lg:py-2.5 lg:text-left lg:text-base {active
							? 'bg-primary/10 text-foreground'
							: 'text-muted-foreground hover:bg-muted hover:text-foreground'}"
					>
						<!-- On phones a count sits on the icon's corner (like the bell). -->
						<span class="relative inline-flex shrink-0">
							<tab.icon class="size-5 {active ? 'text-primary' : ''}" aria-hidden="true" />
							{#if 'badge' in tab && tab.badge}
								<span
									class="bg-badge absolute -top-2 -right-2.5 min-w-4.5 rounded-full px-1 text-center text-[11px] leading-4.5 font-bold text-white lg:hidden"
									aria-hidden="true">{tab.badge > 99 ? '99+' : tab.badge}</span
								>
							{/if}
						</span>
						<!-- A count: plain text on phones, a pill on tablets (after the name) and
						     desktops (at the end of the row). -->
						<span class="lg:flex-1">
							{#if 'short' in tab && tab.short}<span class="lg:hidden">{tab.short}</span><span class="hidden lg:inline">{tab.label}</span>{:else}{tab.label}{/if}{#if 'count' in tab && tab.count}<span class="sr-only">&nbsp;{compactCount(tab.count)}</span><span class="text-muted-foreground font-normal md:hidden" aria-hidden="true">&nbsp;{compactCount(tab.count)}</span><span
									class="bg-muted text-foreground ml-1 hidden min-w-5 rounded-full border px-1.5 text-center text-[11px] leading-4.5 font-semibold tabular-nums md:inline-block lg:hidden"
									aria-hidden="true">{compactCount(tab.count)}</span
								>{/if}{#if 'badge' in tab && tab.badge}<span class="sr-only">&nbsp;({tab.badge} pending)</span>{/if}
						</span>
						{#if 'count' in tab && tab.count}
							<span class="bg-muted text-foreground hidden min-w-6 rounded-full border px-1.5 text-center text-xs leading-5.5 font-semibold tabular-nums lg:inline" aria-hidden="true">{compactCount(tab.count)}</span>
						{/if}
						{#if 'badge' in tab && tab.badge}
							<span class="bg-badge hidden min-w-6 rounded-full px-1.5 text-center text-xs leading-6 font-bold text-white lg:inline" aria-hidden="true">{tab.badge > 99 ? '99+' : tab.badge}</span>
						{/if}
					</a>
				{/each}
			</nav>
			</div>
		{/if}
		<div class="min-w-0 lg:col-start-2">
			{@render children()}
		</div>
	</div>
</div>
{/if}
