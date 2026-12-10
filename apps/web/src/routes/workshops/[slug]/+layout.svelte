<script lang="ts">
	import { ownerLabel } from '#lib/people.js';
	import { compactCount } from '#lib/format.js';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import * as Icon from '#lib/icons.js';
	import { page } from '$app/state';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { roleLabel, visibilityLabel } from '#lib/workshop-roles.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/workshops/${w.slug}`);
	const tabs = $derived(
		[
			{ href: base, label: 'Overview', icon: Icon.Overview, show: true },
			{ href: `${base}/members`, label: 'People', icon: Icon.People, count: w.member_count, show: !!w.my_role },
			{
				href: `${base}/invitations`,
				label: 'Invitations',
				icon: Icon.Email,
				badge: w.pending_invitations,
				show: w.permissions.includes('manage_members')
			},
			{ href: `${base}/settings`, label: 'Settings', icon: Icon.Settings, show: w.permissions.includes('edit_settings') }
		].filter((t) => t.show)
	);
</script>

<div class="space-y-6">
	<header class="space-y-3">
		<a href={data.back.href} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{data.back.label}</a>
		<div class="flex items-center gap-4">
			<WorkshopLogo workshop={w} size="lg" />
			<div class="min-w-0 space-y-1">
				<h1 class="text-2xl font-bold sm:text-3xl">{w.name}</h1>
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
		<!-- The description belongs to the workshop's identity, under its name;
		     Overview is kept for tools, instruments and log books. -->
		{#if w.description}
			<p class="text-muted-foreground max-w-3xl text-base whitespace-pre-line sm:text-lg">{w.description}</p>
		{:else if w.permissions.includes('edit_settings')}
			<a href={`/workshops/${w.slug}/settings`} class="text-muted-foreground inline-block text-base underline">Add a description</a>
		{/if}
		<div class="flex flex-wrap items-center gap-2 text-sm">
			{#if w.my_role}
				<Badge>You are {roleLabel(w.my_role).toLowerCase()}</Badge>
			{:else}
				<Badge variant="secondary">You are visiting</Badge>
			{/if}
			<Badge variant="outline">{visibilityLabel(w.visibility)}</Badge>
		</div>
	</header>

	{#if tabs.length > 1}
		<nav class="tabs-row" aria-label="Workshop sections">
			{#each tabs as tab (tab.href)}
				{@const active = tab.href === base ? page.url.pathname === base : page.url.pathname.startsWith(tab.href)}
				<a
					href={tab.href}
					aria-current={active ? 'page' : undefined}
					class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-1.5 py-2 text-sm font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
						? 'border-primary text-foreground'
						: 'text-muted-foreground hover:text-foreground border-transparent'}"
				>
					<!-- A count sits on the icon's corner (like the bell), so it never widens the tab. -->
					<span class={["relative inline-flex", "badge" in tab && tab.badge && "sm:mr-2"]}>
						<tab.icon class="size-5" aria-hidden="true" />
						{#if 'badge' in tab && tab.badge}
							<span
								class="bg-destructive absolute -top-2 -right-2.5 min-w-4.5 rounded-full px-1 text-center text-[11px] leading-4.5 font-bold text-white"
								aria-hidden="true">{tab.badge > 99 ? '99+' : tab.badge}</span
							>
						{/if}
					</span>
					<span>
						{tab.label}{#if 'count' in tab && tab.count}&nbsp;<span class="text-muted-foreground font-normal">{compactCount(tab.count)}</span>{/if}{#if 'badge' in tab && tab.badge}<span class="sr-only">&nbsp;({tab.badge} pending)</span>{/if}
					</span>
				</a>
			{/each}
		</nav>
	{/if}

	{@render children()}
</div>
