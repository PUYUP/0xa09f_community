<!--
  What customers were billed: an invoice per row, the newest first, with what
  is still to be paid on top. Invoices are made from a repair's page.
-->
<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import InvoiceStatus from '#lib/components/invoice-status.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { money, sum } from '#lib/money.js';
	import { boughtOn as dayText } from '#lib/receipts.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const list = $derived(data.list);
	const base = $derived(`/w/${w.slug}/invoices`);
	const here = $derived(data.unpaid ? `${base}?unpaid=1` : base);
	const FILTERS = $derived([
		{ href: base, label: 'All', n: list.count, on: !data.unpaid },
		{ href: `${base}?unpaid=1`, label: 'Not paid', n: list.unpaid, on: data.unpaid }
	]);
</script>

<Seo title={`Invoices · ${w.name}`} description="What customers were billed for repairs." noindex />

<div class="space-y-5">
	<div class="space-y-1">
		<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.Invoice class="text-muted-foreground size-6" aria-hidden="true" />Invoices</h2>
		<p class="text-muted-foreground text-base">What customers pay for repairs. Create one on the repair's page. Only the workshop's people see them.</p>
	</div>
	{#if list.count}
		{#if list.to_pay.length}
			<p class="rounded-lg border px-3 py-2.5 text-base"><strong class="tabular-nums">{sum({ totals: list.to_pay, unpriced: 0 })}</strong> still to be paid, on {list.unpaid} {list.unpaid === 1 ? 'invoice' : 'invoices'}</p>
		{/if}
		<nav class="flex gap-2" aria-label="Which invoices">
			{#each FILTERS as f (f.label)}
				<a href={f.href} aria-current={f.on ? 'page' : undefined} class="inline-flex h-10 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium {f.on ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}">
					{f.label} <span class="font-normal tabular-nums {f.on ? 'opacity-80' : 'text-muted-foreground'}">{f.n}</span>
				</a>
			{/each}
		</nav>
	{/if}
	{#if data.older}<p class="text-muted-foreground text-sm">Older invoices. <a href={here} class="underline">Back to the newest</a></p>{/if}
	{#if list.invoices.length}
		<ul class="divide-y rounded-lg border">
			{#each list.invoices as v (v.id)}
				<li>
					<a href={`${base}/${v.id}`} class="hover:bg-muted flex items-start justify-between gap-4 p-3">
						<span class="min-w-0 space-y-0.5">
							<span class="block text-base font-medium break-words">{v.customer}</span>
							<span class="text-muted-foreground block text-sm tabular-nums">{v.number} · {dayText(v.issued_on)}</span>
							{#if v.item}<span class="text-muted-foreground block text-sm break-words">{v.item}</span>{/if}
						</span>
						<span class="flex shrink-0 flex-col items-end gap-0.5">
							<span class="text-base font-semibold tabular-nums">{money(v.total)}</span>
							<InvoiceStatus paidOn={v.paid_on} />
						</span>
					</a>
				</li>
			{/each}
		</ul>
		{#if list.has_more}
			<Button href={`${base}?${data.unpaid ? 'unpaid=1&' : ''}before=${list.invoices[list.invoices.length - 1].id}`} variant="outline" class="h-11 text-base"><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Show older invoices</Button>
		{/if}
	{:else if list.count}
		<EmptyState icon={Icon.Selected} title="Everything is paid" text="Invoices not paid yet show up here." />
	{:else}
		<EmptyState icon={Icon.Invoice} title="No invoices yet" text="Open a repair and choose Create invoice: its owner, the work and the parts used are filled in for you.">
			<Button href={`/w/${w.slug}/repairs`} class="h-11 text-base"><Icon.Device data-icon="inline-start" class="size-5" aria-hidden="true" /> Go to repairs</Button>
		</EmptyState>
	{/if}
</div>
