<!--
  Title, "New workshop" and the Yours | Discover tabs at the top of
  /workshops and /workshops/discover. Signed-out visitors only get Discover,
  so they see the title without tabs or the create button.
-->
<script lang="ts">
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';

	let { signedIn }: { signedIn: boolean } = $props();

	const tabs = [
		{ href: '/workshops', label: 'Yours', icon: Icon.Workshop },
		{ href: '/workshops/discover', label: 'Discover', icon: Icon.Discover }
	];
</script>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 class="text-2xl font-bold sm:text-3xl">Workshops</h1>
		{#if signedIn}
			<Button href="/workshops/new" size="lg" class="h-12 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> New workshop</Button>
		{/if}
	</div>

	{#if signedIn}
		<nav class="tabs-row" aria-label="Workshop lists">
			{#each tabs as tab (tab.href)}
				{@const active = page.url.pathname === tab.href}
				<a
					href={tab.href}
					aria-current={active ? 'page' : undefined}
					class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-1.5 py-2 text-sm font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
						? 'border-primary text-foreground'
						: 'text-muted-foreground hover:text-foreground border-transparent'}"
				>
					<tab.icon class="size-5" aria-hidden="true" />
					{tab.label}
				</a>
			{/each}
		</nav>
	{/if}
</div>
