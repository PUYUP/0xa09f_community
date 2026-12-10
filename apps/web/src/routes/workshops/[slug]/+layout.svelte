<script lang="ts">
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
			{ href: `${base}/members`, label: 'People', icon: Icon.People, show: !!w.my_role },
			{ href: `${base}/settings`, label: 'Settings', icon: Icon.Settings, show: w.permissions.includes('edit_settings') }
		].filter((t) => t.show)
	);
</script>

<div class="space-y-6">
	<header class="space-y-3">
		<a href="/workshops" class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />All workshops</a>
		<div class="flex items-center gap-4">
			<WorkshopLogo workshop={w} size="lg" />
			<h1 class="text-2xl font-bold sm:text-3xl">{w.name}</h1>
		</div>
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
					class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-3 py-2 text-sm font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
						? 'border-primary text-foreground'
						: 'text-muted-foreground hover:text-foreground border-transparent'}"
				>
					<tab.icon class="size-5" aria-hidden="true" />
					{tab.label}
				</a>
			{/each}
		</nav>
	{/if}

	{@render children()}
</div>
