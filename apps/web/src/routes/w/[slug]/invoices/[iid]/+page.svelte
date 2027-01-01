<!--
  An invoice: whose it is, the work and the parts with their prices, the
  total and whether it is paid. Export PDF makes the customer's copy.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import InvoiceStatus from '#lib/components/invoice-status.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref } from '#lib/assets.js';
	import { money } from '#lib/money.js';
	import { boughtOn as dayText, localDay } from '#lib/receipts.js';
	import { quantityText, timesPrice } from '#lib/units.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const v = $derived(data.invoice);
	const base = $derived(`/w/${w.slug}/invoices`);
	const m = (amount: number) => money({ amount, currency: v.currency });
	const groups = $derived(
		[
			{ title: 'Work', lines: v.lines.filter((l) => l.kind === 'work') },
			{ title: 'Parts', lines: v.lines.filter((l) => l.kind === 'part') }
		].filter((g) => g.lines.length)
	);
</script>

<Seo title={`Invoice ${v.number} · ${w.name}`} description="What the customer pays for a repair." noindex />

<article class="max-w-3xl space-y-6">
	<a href={base} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Invoices</a>
	{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}
	<header class="space-y-3">
		<div class="space-y-1">
			<h2 class="text-xl font-semibold sm:text-2xl">Invoice {v.number}</h2>
			<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 text-base"><span class="tabular-nums">{dayText(v.issued_on)}</span><InvoiceStatus paidOn={v.paid_on} withDay /></p>
		</div>
		<div class="flex flex-wrap gap-2">
			<!-- A plain link to the file: no JavaScript needed. -->
			<Button href={`${base}/${v.id}/pdf`} data-sveltekit-reload class="h-11 text-base"><Icon.Download data-icon="inline-start" class="size-5" aria-hidden="true" /> Export PDF</Button>
			{#if v.can_edit}
				<!-- Paid today, where the reader is. -->
				<form method="POST" action="?/paid" use:enhance={({ formData }) => { if (formData.get('paid') === '1') formData.set('paid_on', localDay()); }}>
					<input type="hidden" name="paid" value={v.paid_on ? '0' : '1'} />
					<Button type="submit" variant="outline" class="h-11 text-base">
						{#if v.paid_on}<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as not paid{:else}<Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as paid{/if}
					</Button>
				</form>
				<Button href={`${base}/${v.id}/edit`} variant="outline" class="h-11 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>
				<form method="POST" action="?/delete" use:enhance>
					<ConfirmSubmit title={`Delete invoice ${v.number}?`} description="The repair and its parts stay as they are. The number is not used again. This cannot be undone." confirmLabel="Delete invoice" confirmIcon={Icon.Delete} destructive class="text-destructive h-11 text-base">
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Delete
					</ConfirmSubmit>
				</form>
			{/if}
		</div>
	</header>

	<dl class="grid gap-4 sm:grid-cols-2">
		<div class="space-y-0.5">
			<dt class="text-muted-foreground text-sm">Customer</dt>
			<dd class="text-base font-medium break-words">{v.customer.name}</dd>
			{#if v.customer.address}<dd class="text-base break-words whitespace-pre-line">{v.customer.address}</dd>{/if}
			{#if v.customer.contact}<dd class="text-base break-words">{v.customer.contact}</dd>{/if}
		</div>
		{#if v.item || v.repair}
			<div class="space-y-0.5">
				<dt class="text-muted-foreground text-sm">Device</dt>
				{#if v.item}<dd class="text-base font-medium break-words">{v.item}</dd>{/if}
				{#if v.repair}<dd><a href={itemHref(w.slug, 'device', v.repair.id)} class="inline-flex items-center gap-1.5 text-base underline"><Icon.Device class="size-4" aria-hidden="true" />Open the repair</a></dd>{/if}
			</div>
		{/if}
	</dl>

	<div class="rounded-lg border">
		{#each groups as g (g.title)}
			<section aria-label={g.title} class="border-b">
				<h3 class="text-muted-foreground bg-muted/40 border-b px-3 py-2 text-sm font-medium">{g.title}</h3>
				<ul class="divide-y">
					{#each g.lines as l, i (i)}
						<li class="flex items-start justify-between gap-4 p-3">
							<span class="min-w-0"><span class="block text-base break-words">{l.description}</span>{#if l.quantity !== 1 || l.unit}<span class="text-muted-foreground text-sm tabular-nums">{quantityText(l.quantity, l.unit)} × {m(l.unit_price)}</span>{/if}</span>
							<span class="shrink-0 text-base tabular-nums">{m(timesPrice(l.unit_price, l.quantity))}</span>
						</li>
					{/each}
				</ul>
			</section>
		{/each}
		{#if v.discount}<p class="flex justify-between gap-4 border-b p-3 text-base"><span>Discount</span><span class="shrink-0 tabular-nums">−{m(v.discount)}</span></p>{/if}
		<p class="flex items-baseline justify-between gap-4 px-3 py-2.5"><span class="text-base font-medium">Total</span><span class="text-lg font-semibold tabular-nums">{m(v.total)}</span></p>
	</div>

	{#if v.note}<section class="space-y-1"><h3 class="text-lg font-semibold">Note</h3><p class="text-base break-words whitespace-pre-line">{v.note}</p></section>{/if}
</article>
