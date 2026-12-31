<!--
  What the workshop bought: a receipt per row, the newest first, with the
  shop, the day, its parts and the total; all of them together on top.
-->
<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { sum, unpriced } from '#lib/money.js';
	import { boughtOn, partNames } from '#lib/receipts.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const list = $derived(data.list);
	const base = $derived(`/w/${w.slug}/receipts`);
</script>

<Seo title={`Receipts · ${w.name}`} description="Parts bought, with their receipts." noindex />

<div class="space-y-5">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
		<div class="min-w-0 space-y-1">
			<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.Receipt class="text-muted-foreground size-6" aria-hidden="true" />Receipts</h2>
			<p class="text-muted-foreground text-base">Parts bought together: the shop, the prices and the paper itself. Only the workshop's people see them.</p>
		</div>
		{#if list.can_edit && list.count}
			<Button href={`${base}/new`} class="h-11 w-full shrink-0 text-base sm:w-auto"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add receipt</Button>
		{/if}
	</div>
	{#if list.totals.length}
		<p class="rounded-lg border px-3 py-2.5 text-base"><strong class="tabular-nums">{sum({ totals: list.totals, unpriced: 0 })}</strong> on {list.count} {list.count === 1 ? 'receipt' : 'receipts'}</p>
	{/if}
	{#if data.older}<p class="text-muted-foreground text-sm">Older receipts. <a href={base} class="underline">Back to the newest</a></p>{/if}
	{#if list.receipts.length}
		<ul class="divide-y rounded-lg border">
			{#each list.receipts as r (r.id)}
				<li>
					<a href={`${base}/${r.id}`} class="hover:bg-muted flex items-start justify-between gap-4 p-3">
						<span class="min-w-0 space-y-0.5">
							<span class="block text-base font-medium break-words">{r.shop || 'Receipt'}</span>
							<span class="text-muted-foreground flex flex-wrap items-center gap-x-1.5 text-sm">
								<span class="tabular-nums">{boughtOn(r.bought_on)}</span>
								{#if r.files}<span aria-hidden="true">·</span><span class="inline-flex items-center gap-1"><Icon.Attachment class="size-3.5" aria-hidden="true" />{r.files} {r.files === 1 ? 'file' : 'files'}</span>{/if}
							</span>
							<span class="text-muted-foreground block text-sm break-words">{partNames(r.names, r.parts)}</span>
						</span>
						<span class="shrink-0 text-right">
							{#if r.total.totals.length}<span class="block text-base font-semibold tabular-nums">{sum(r.total)}</span>{/if}
							{#if r.total.unpriced}<span class="text-muted-foreground block text-xs">{r.total.totals.length ? unpriced(r.total) : 'No price'}</span>{/if}
						</span>
					</a>
				</li>
			{/each}
		</ul>
		{#if list.has_more}
			<Button href={`${base}?before=${list.receipts[list.receipts.length - 1].id}`} variant="outline" class="h-11 text-base"><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Show older receipts</Button>
		{/if}
	{:else}
		<EmptyState icon={Icon.Receipt} title="No receipts yet" text="Bought several parts at once? One receipt puts them all in stock, with what each cost and a photo of the paper.">
			{#if list.can_edit}<Button href={`${base}/new`} class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a receipt</Button>{/if}
		</EmptyState>
	{/if}
</div>
