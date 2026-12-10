<script lang="ts">
	import { page } from '$app/state';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { roleLabel, visibilityLabel } from '#lib/workshop-roles.js';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/workshops/${w.slug}`);
	const tabs = $derived(
		[
			{ href: base, label: 'Overview', show: true },
			{ href: `${base}/members`, label: 'People', show: !!w.my_role },
			{ href: `${base}/settings`, label: 'Settings', show: w.permissions.includes('edit_settings') }
		].filter((t) => t.show)
	);
</script>

<div class="space-y-6">
	<header class="space-y-3">
		<a href="/workshops" class="text-muted-foreground text-base underline">← All workshops</a>
		<h1 class="text-3xl font-bold">{w.name}</h1>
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
		<nav class="flex gap-1 border-b" aria-label="Workshop sections">
			{#each tabs as tab (tab.href)}
				{@const active = page.url.pathname === tab.href}
				<a
					href={tab.href}
					aria-current={active ? 'page' : undefined}
					class="-mb-px border-b-2 px-4 py-3 text-base font-medium {active
						? 'border-primary text-foreground'
						: 'text-muted-foreground hover:text-foreground border-transparent'}"
				>
					{tab.label}
				</a>
			{/each}
		</nav>
	{/if}

	{@render children()}
</div>
