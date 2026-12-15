<!--
  Title, "New workshop", the Yours | Discover tabs and the search box at the
  top of /workshops and /workshops/discover. Signed-out visitors only get
  Discover, so they see the title and search without tabs or the create
  button. Search is a plain GET form (?q=), so it works without JavaScript
  and results can be shared; it searches the tab that is open.
-->
<script lang="ts">
	import { scrollTabs } from '#lib/tabs.js';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';

	let { signedIn }: { signedIn: boolean } = $props();

	const q = $derived(page.url.searchParams.get('q')?.trim() ?? '');
	const service = $derived(page.url.searchParams.get('service') ?? '');
	// Switching tabs keeps the search.
	const withQ = (href: string) => (q ? `${href}?q=${encodeURIComponent(q)}` : href);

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
		<nav class="tabs-row" use:scrollTabs={page.url.pathname + page.url.search} aria-label="Workshop lists">
			{#each tabs as tab (tab.href)}
				{@const active = page.url.pathname === tab.href}
				<a
					href={withQ(tab.href)}
					aria-current={active ? 'page' : undefined}
					class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-1.5 py-2 text-xs font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
						? 'border-primary text-foreground'
						: 'text-muted-foreground hover:text-foreground border-transparent'}"
				>
					<tab.icon class="size-5" aria-hidden="true" />
					{tab.label}
				</a>
			{/each}
		</nav>
	{/if}

	<form method="GET" action={page.url.pathname} role="search" class="flex gap-2">
		<label for="workshop-search" class="sr-only">Search workshops</label>
		<div class="relative min-w-0 flex-1">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<Input
				id="workshop-search"
				name="q"
				type="search"
				value={q}
				maxlength={200}
				enterkeyhint="search"
				placeholder="Search names and descriptions"
				class="h-11 pl-10 text-base"
			/>
		</div>
		<!-- A search keeps the kind of service picked on Discover. -->
		{#if service}<input type="hidden" name="service" value={service} />{/if}
		<Button type="submit" class="h-11 text-base"><Icon.Search data-icon="inline-start" class="size-5" aria-hidden="true" /> Search</Button>
	</form>
</div>
