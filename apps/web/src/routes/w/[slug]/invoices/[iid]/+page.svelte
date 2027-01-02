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
	import { fieldOf } from '#lib/fields.js';
	import { itemHref } from '#lib/assets.js';
	import BillLines from '#lib/components/bill-lines.svelte';
	import { boughtOn as dayText, localDay, warrantyText } from '#lib/receipts.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const v = $derived(data.invoice);
	const base = $derived(`/w/${w.slug}/invoices`);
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
		{#if v.estimate}
			<div class="space-y-0.5 sm:order-last">
				<dt class="text-muted-foreground text-sm">Made from</dt>
				<dd><a href={`/w/${w.slug}/estimates/${v.estimate.id}`} class="inline-flex items-center gap-1.5 text-base underline"><Icon.Estimate class="size-4" aria-hidden="true" />Estimate {v.estimate.number}</a></dd>
			</div>
		{/if}
		{#if v.item || v.repair}
			<div class="space-y-0.5">
				<dt class="text-muted-foreground text-sm">{v.field === 'vehicle' ? 'Vehicle' : 'Device'}</dt>
				{#if v.item}<dd class="text-base font-medium break-words">{v.item}</dd>{/if}
				{#if v.repair}{@const F = fieldOf(v.field)}<dd><a href={itemHref(w.slug, 'device', v.repair.id)} class="inline-flex items-center gap-1.5 text-base underline"><F.icon class="size-4" aria-hidden="true" />Open the repair</a></dd>{/if}
			</div>
		{/if}
	</dl>

	<BillLines bill={v} />

	{#if v.warranty_until || v.warranty_note}
		<section class="space-y-1">
			<h3 class="flex items-center gap-2 text-lg font-semibold"><Icon.Warranty class="text-muted-foreground size-5" aria-hidden="true" />Warranty{v.warranty_until ? ` ${warrantyText(v.warranty_until)}` : ''}</h3>
			{#if v.warranty_note}<p class="text-base break-words whitespace-pre-line">{v.warranty_note}</p>{/if}
		</section>
	{/if}
	{#if v.note}<section class="space-y-1"><h3 class="text-lg font-semibold">Note</h3><p class="text-base break-words whitespace-pre-line">{v.note}</p></section>{/if}
</article>
