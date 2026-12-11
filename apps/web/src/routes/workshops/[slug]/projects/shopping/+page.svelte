<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const base = $derived(`/workshops/${w.slug}/inventory`);
	const home = $derived(`/workshops/${w.slug}/projects`);
</script>

<Seo title={`Shopping list · ${w.name}`} description="Parts to buy for the open projects." noindex />

<div class="space-y-5">
	<a href={home} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Projects</a>
	<div class="space-y-1">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.Shopping class="text-muted-foreground size-6" aria-hidden="true" />Shopping list</h2>
		<p class="text-muted-foreground text-base">What the projects not working yet still need, beyond what is in stock. It follows their bills of materials and the parts already used.</p>
	</div>
	{#if data.items.length}
		<ul class="divide-y rounded-lg border">
			{#each data.items as it (it.part_id)}
				<li class="flex items-start justify-between gap-4 p-3">
					<div class="min-w-0 space-y-0.5">
						<a href={`${base}/${it.part_id}`} class="block text-base font-medium break-words underline">{it.part_name}</a>
						<p class="text-muted-foreground text-sm">Needed {it.needed} · in stock {it.stock}</p>
						<p class="text-muted-foreground text-sm break-words"><Icon.Project class="mr-1 inline size-3.5 align-[-2px]" aria-hidden="true" />{it.projects}</p>
					</div>
					<div class="shrink-0 text-right">
						<p class="text-2xl font-bold tabular-nums">{it.to_buy}</p>
						<p class="text-muted-foreground text-xs">to buy</p>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Shopping class="mx-auto size-10" aria-hidden="true" />
			<p>Nothing to buy: the open projects have what their bills of materials ask for.</p>
		</div>
	{/if}
</div>
