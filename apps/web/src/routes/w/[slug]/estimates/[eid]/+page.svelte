<!--
  An estimate: what a repair is going to cost. Export PDF makes the copy to
  send, with a place to sign; the customer's answer is written down here. An
  approved one becomes an invoice.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import BillLines from '#lib/components/bill-lines.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EstimateStatus from '#lib/components/estimate-status.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { fieldOf } from '#lib/fields.js';
	import { itemHref } from '#lib/assets.js';
	import { boughtOn as dayText, localDay } from '#lib/receipts.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const e = $derived(data.estimate);
	const base = $derived(`/w/${w.slug}/estimates`);
	const open = $derived(!e.answered_on);
	const newInvoice = $derived(e.status === 'approved' && e.repair ? `/w/${w.slug}/invoices/new?repair=${e.repair.id}&estimate=${e.id}` : '');
	// It happened today, where the reader is.
	const today = ({ formData }: { formData: FormData }) => formData.set('on', localDay());
</script>

<Seo title={`Estimate ${e.number} · ${w.name}`} description="What a repair is going to cost." noindex />

<article class="max-w-3xl space-y-6">
	<a href={base} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Estimates</a>
	{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}
	<header class="space-y-3">
		<div class="space-y-1">
			<h2 class="text-xl font-semibold sm:text-2xl">Estimate {e.number}</h2>
			<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 text-base">
				<span class="tabular-nums">{dayText(e.issued_on)}</span>
				<EstimateStatus status={e.status} expired={e.expired} on={e.answered_on || e.sent_on} />
				{#if open && e.valid_until}<span class="text-sm tabular-nums">{e.expired ? 'Was valid until' : 'Valid until'} {dayText(e.valid_until)}</span>{/if}
			</p>
		</div>
		{#if e.can_edit}
			<!-- What comes next: send it, write down the answer, bill it. -->
			<div class="flex flex-wrap gap-2">
				{#if open}
					{#if e.status === 'draft'}
						<form method="POST" action="?/status" use:enhance={today}>
							<input type="hidden" name="status" value="sent" />
							<Button type="submit" class="h-11 text-base"><Icon.Send data-icon="inline-start" class="size-5" aria-hidden="true" /> Mark as sent</Button>
						</form>
					{/if}
					<form method="POST" action="?/status" use:enhance={today}>
						<input type="hidden" name="status" value="approved" />
						<Button type="submit" variant={e.status === 'draft' ? 'outline' : 'default'} class="h-11 text-base"><Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" /> Customer approved</Button>
					</form>
					<form method="POST" action="?/status" use:enhance={today}>
						<input type="hidden" name="status" value="refused" />
						<Button type="submit" variant="outline" class="h-11 text-base"><Icon.Failed data-icon="inline-start" class="size-5" aria-hidden="true" /> Customer refused</Button>
					</form>
				{:else}
					{#if newInvoice && !e.invoices.length}
						<Button href={newInvoice} class="h-11 text-base"><Icon.Invoice data-icon="inline-start" class="size-5" aria-hidden="true" /> Create invoice</Button>
					{/if}
					{#if !e.invoices.length}
						<form method="POST" action="?/status" use:enhance>
							<input type="hidden" name="status" value={e.sent_on ? 'sent' : 'draft'} />
							<input type="hidden" name="back" value="1" />
							<Button type="submit" variant="outline" class="h-11 text-base"><Icon.Undo data-icon="inline-start" class="size-5" aria-hidden="true" /> Take the answer back</Button>
						</form>
					{/if}
				{/if}
			</div>
		{/if}
		<div class="flex flex-wrap gap-2">
			<!-- A plain link to the file: no JavaScript needed. -->
			<Button href={`${base}/${e.id}/pdf`} variant="outline" data-sveltekit-reload class="h-11 text-base"><Icon.Download data-icon="inline-start" class="size-5" aria-hidden="true" /> Export PDF</Button>
			{#if e.can_edit}
				{#if open}<Button href={`${base}/${e.id}/edit`} variant="outline" class="h-11 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>{/if}
				<form method="POST" action="?/delete" use:enhance>
					<ConfirmSubmit title={`Delete estimate ${e.number}?`} description="The repair and its parts stay as they are, and so does an invoice made from it. The number is not used again. This cannot be undone." confirmLabel="Delete estimate" confirmIcon={Icon.Delete} destructive class="text-destructive h-11 text-base">
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Delete
					</ConfirmSubmit>
				</form>
			{/if}
		</div>
	</header>

	<dl class="grid gap-4 sm:grid-cols-2">
		<div class="space-y-0.5">
			<dt class="text-muted-foreground text-sm">Customer</dt>
			<dd class="text-base font-medium break-words">{e.customer.name}</dd>
			{#if e.customer.address}<dd class="text-base break-words whitespace-pre-line">{e.customer.address}</dd>{/if}
			{#if e.customer.contact}<dd class="text-base break-words">{e.customer.contact}</dd>{/if}
		</div>
		{#if e.item || e.repair}
			<div class="space-y-0.5">
				<dt class="text-muted-foreground text-sm">{e.field === 'vehicle' ? 'Vehicle' : 'Device'}</dt>
				{#if e.item}<dd class="text-base font-medium break-words">{e.item}</dd>{/if}
				{#if e.repair}{@const F = fieldOf(e.field)}<dd><a href={itemHref(w.slug, 'device', e.repair.id)} class="inline-flex items-center gap-1.5 text-base underline"><F.icon class="size-4" aria-hidden="true" />Open the repair</a></dd>{/if}
			</div>
		{/if}
		{#if e.invoices.length}
			<div class="space-y-0.5">
				<dt class="text-muted-foreground text-sm">Billed on</dt>
				{#each e.invoices as v (v.id)}<dd><a href={`/w/${w.slug}/invoices/${v.id}`} class="inline-flex items-center gap-1.5 text-base underline"><Icon.Invoice class="size-4" aria-hidden="true" />Invoice {v.number}</a></dd>{/each}
			</div>
		{/if}
	</dl>

	<BillLines bill={e} />

	{#if e.note}<section class="space-y-1"><h3 class="text-lg font-semibold">Note</h3><p class="text-base break-words whitespace-pre-line">{e.note}</p></section>{/if}
</article>
