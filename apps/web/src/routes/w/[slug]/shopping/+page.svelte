<!--
  The workshop's shopping list: per part, how many to buy and which open
  repairs and projects still need it (each a link to its list of parts).
  Bought opens the stock dialog with how many already filled in; the part's
  name opens its page with "Used for" set to the job (when only one needs it).
-->
<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import StockDialog, { type StockPart } from '#lib/components/stock-dialog.svelte';
	import { page } from '$app/state';
	import { itemHref, SECTION_LABEL, type Section } from '#lib/assets.js';
	import { money, sum, unpriced } from '#lib/money.js';
	import { quantityText } from '#lib/units.js';
	import type { ShoppingItem } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	// Back to the list it was opened from (?from=repairs|projects|...), if any.
	const from = $derived(((s) => (s && s in SECTION_LABEL ? (s as Section) : null))(page.url.searchParams.get('from')));
	let stockPart = $state<StockPart | null>(null);
	const partHref = (it: ShoppingItem) => `/w/${w.slug}/parts/${it.part_id}${it.for.length === 1 ? `?for=${it.for[0].id}` : ''}`;
</script>

<Seo title={`Shopping list · ${w.name}`} description="Parts to buy for the open repairs and projects." noindex />

<div class="space-y-5">
	{#if from}<a href={`/w/${w.slug}/${from}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{SECTION_LABEL[from]}</a>{/if}
	<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
	<div class="min-w-0 space-y-1">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.Shopping class="text-muted-foreground size-6" aria-hidden="true" />Shopping list</h2>
		<p class="text-muted-foreground text-base">What the repairs not done and the projects not working yet still need beyond what is in stock, and the parts below the minimum you keep.</p>
	</div>
	{#if data.items.length && w.permissions.includes('edit_content')}
		<!-- Several bought at once: one receipt, these parts first. -->
		<Button href={`/w/${w.slug}/receipts/new`} class="h-11 w-full shrink-0 text-base sm:w-auto"><Icon.Receipt data-icon="inline-start" class="size-5" aria-hidden="true" /> Add receipt</Button>
	{/if}
	</div>
	<StockDialog bind:part={stockPart} action="?/partStock" />
	{#if data.items.length}
		{#if data.estimate.totals.length}
			<!-- What the list should come to, at what each part cost last time. -->
			<p class="rounded-lg border px-3 py-2.5 text-base">About <strong class="tabular-nums">{sum(data.estimate)}</strong> at the last prices{#if data.estimate.unpriced}<span class="text-muted-foreground">{' · '}{unpriced(data.estimate)}</span>{/if}</p>
		{/if}
		<ul class="divide-y rounded-lg border">
			{#each data.items as it (it.part_id)}
				<li class="space-y-2 p-3">
					<div class="flex items-start justify-between gap-3">
						<div class="min-w-0 space-y-0.5">
							<a href={partHref(it)} class="block text-base font-medium break-words underline">{it.part_name}</a>
							{#if it.part_number || it.spec}<p class="text-sm break-words">{#if it.part_number}<span class="font-mono">{it.part_number}</span>{/if}{it.part_number && it.spec ? ' · ' : ''}{it.spec ?? ''}</p>{/if}
							{#if it.equivalents}<p class="text-muted-foreground text-sm break-words">Or: {it.equivalents}</p>{/if}
							<p class="text-muted-foreground text-sm">{#if it.needed}Needed {quantityText(it.needed, it.unit)} · {/if}in stock {quantityText(it.stock, it.unit)}{#if it.min_stock !== undefined}{' · '}keep at least {quantityText(it.min_stock, it.unit)}{/if}</p>
						</div>
						<div class="shrink-0 text-right">
							<p class="text-2xl font-bold tabular-nums">{quantityText(it.to_buy, it.unit)}</p>
							<p class="text-muted-foreground text-xs">to buy</p>
							{#if it.estimate}<p class="text-muted-foreground text-xs tabular-nums">about {money(it.estimate)}</p>{/if}
						</div>
					</div>
					<div class="flex flex-wrap items-end justify-between gap-2">
						<!-- Who needs it: each job, how many, one tap to its list of parts. -->
						<ul class="flex min-w-0 flex-wrap gap-1.5" aria-label={`Needed for`}>
							{#each it.for as f (f.id)}
								{@const K = f.kind === 'project' ? Icon.Project : Icon.Device}
								<li>
									<a href={`${itemHref(w.slug, f.kind, f.id)}?tab=parts`} class="hover:bg-muted inline-flex h-8 max-w-full items-center gap-1.5 rounded-full border px-2.5 text-sm">
										<K class="text-muted-foreground size-3.5 shrink-0" aria-hidden="true" /><span class="truncate">{f.name}</span><span class="text-muted-foreground shrink-0">needs <span class="tabular-nums">{quantityText(f.short, it.unit)}</span></span>
									</a>
								</li>
							{/each}
						</ul>
						<Button type="button" variant="outline" class="ml-auto h-9 shrink-0 px-2.5 text-sm" onclick={() => (stockPart = { id: it.part_id, name: it.part_name, stock: it.stock, unit: it.unit, direction: 'in', amount: it.to_buy })}>
							<Icon.Restock data-icon="inline-start" class="size-4" aria-hidden="true" /> Bought
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<EmptyState icon={Icon.Shopping} title="Nothing to buy" text="The open repairs and projects have what they need. Parts found missing in a logbook entry, or short in a project’s parts list, or below the minimum you keep, show up here." />
	{/if}
</div>
