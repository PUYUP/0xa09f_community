<!--
  The workshop's shopping list: per part, how many to buy and which open
  repairs and projects still need it (each a link to its list of parts).
  Bought opens the stock dialog with how many already filled in; the part's
  name opens its page with "Used for" set to the job (when only one needs it).
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import StockDialog, { type StockPart } from '#lib/components/stock-dialog.svelte';
	import { page } from '$app/state';
	import { itemHref, SECTION_LABEL, type Section } from '#lib/assets.js';
	import type { ShoppingItem } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	// Back to the list it was opened from (?from=repairs|projects|inventory), if any.
	const from = $derived(((s) => (s && s in SECTION_LABEL ? (s as Section) : null))(page.url.searchParams.get('from')));
	let stockPart = $state<StockPart | null>(null);
	const partHref = (it: ShoppingItem) => `/workshops/${w.slug}/inventory/${it.part_id}${it.for.length === 1 ? `?for=${it.for[0].id}` : ''}`;
</script>

<Seo title={`Shopping list · ${w.name}`} description="Parts to buy for the open repairs and projects." noindex />

<div class="space-y-5">
	{#if from}<a href={`/workshops/${w.slug}/${from}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{SECTION_LABEL[from]}</a>{/if}
	<div class="space-y-1">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.Shopping class="text-muted-foreground size-6" aria-hidden="true" />Shopping list</h2>
		<p class="text-muted-foreground text-base">What the repairs not done and the projects not working yet still need, beyond what is in stock.</p>
	</div>
	<StockDialog bind:part={stockPart} action="?/partStock" />
	{#if data.items.length}
		<ul class="divide-y rounded-lg border">
			{#each data.items as it (it.part_id)}
				<li class="space-y-2 p-3">
					<div class="flex items-start justify-between gap-3">
						<div class="min-w-0 space-y-0.5">
							<a href={partHref(it)} class="block text-base font-medium break-words underline">{it.part_name}</a>
							<p class="text-muted-foreground text-sm">Needed {it.needed} · in stock {it.stock}</p>
						</div>
						<div class="shrink-0 text-right">
							<p class="text-2xl font-bold tabular-nums">{it.to_buy}</p>
							<p class="text-muted-foreground text-xs">to buy</p>
						</div>
					</div>
					<div class="flex flex-wrap items-end justify-between gap-2">
						<!-- Who needs it: each job, how many, one tap to its list of parts. -->
						<ul class="flex min-w-0 flex-wrap gap-1.5" aria-label={`Needed for`}>
							{#each it.for as f (f.id)}
								{@const K = f.kind === 'project' ? Icon.Project : Icon.Device}
								<li>
									<a href={`${itemHref(w.slug, f.kind, f.id)}?tab=parts`} class="hover:bg-muted inline-flex h-8 max-w-full items-center gap-1.5 rounded-full border px-2.5 text-sm">
										<K class="text-muted-foreground size-3.5 shrink-0" aria-hidden="true" /><span class="truncate">{f.name}</span><span class="text-muted-foreground shrink-0">needs <span class="tabular-nums">{f.short}</span></span>
									</a>
								</li>
							{/each}
						</ul>
						<Button type="button" variant="outline" class="ml-auto h-9 shrink-0 px-2.5 text-sm" onclick={() => (stockPart = { id: it.part_id, name: it.part_name, stock: it.stock, direction: 'in', amount: it.to_buy })}>
							<Icon.Restock data-icon="inline-start" class="size-4" aria-hidden="true" /> Bought
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Shopping class="mx-auto size-10" aria-hidden="true" />
			<p>Nothing to buy: the open repairs and projects have what they need.</p>
		</div>
	{/if}
</div>
