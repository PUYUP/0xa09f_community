<!--
  A receipt: the shop and the day, each part with how many and what was paid,
  shipping, the total, and its photos and PDFs (added and removed here).
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import ReceiptFiles from '#lib/components/receipt-files.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref } from '#lib/assets.js';
	import { each, money, sum, unpriced } from '#lib/money.js';
	import { boughtOn, fileSize } from '#lib/receipts.js';
	import { perUnit, quantityText } from '#lib/units.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const r = $derived(data.receipt);
	const base = $derived(`/w/${w.slug}/receipts`);
	const title = $derived(r.shop || 'Receipt');
	const parts = $derived(r.lines.length);
</script>

<Seo title={`${title}, ${boughtOn(r.bought_on)} · ${w.name}`} description="Parts bought together." noindex />

<article class="max-w-3xl space-y-6">
	<a href={base} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Receipts</a>
	{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}
	<header class="flex flex-wrap items-start justify-between gap-3">
		<div class="min-w-0 space-y-1">
			<h2 class="text-xl font-semibold break-words sm:text-2xl">{title}</h2>
			<p class="text-muted-foreground text-base">Bought on <span class="tabular-nums">{boughtOn(r.bought_on)}</span>{r.by ? ` · added by ${r.by}` : ''}</p>
			{#if r.for}{@const For = r.for.kind === 'project' ? Icon.Project : Icon.Device}<p class="text-base">For <a href={itemHref(w.slug, r.for.kind, r.for.id)} class="inline-flex items-center gap-1 underline"><For class="size-4" aria-hidden="true" />{r.for.name}</a></p>{/if}
		</div>
		<div class="flex flex-wrap gap-2">
			<!-- Its people can all take a copy. A plain link to the file: no JavaScript needed. -->
			<Button href={`${base}/${r.id}/pdf`} data-sveltekit-reload variant="outline" class="h-11 text-base"><Icon.Download data-icon="inline-start" class="size-5" aria-hidden="true" /> Export PDF</Button>
			{#if r.can_edit}
				<Button href={`${base}/${r.id}/edit`} variant="outline" class="h-11 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>
				<form method="POST" action="?/delete" use:enhance>
					<ConfirmSubmit
						title="Delete this receipt?"
						description={`Its ${parts === 1 ? 'part leaves' : `${parts} parts leave`} the stock again, and its photos and PDFs are deleted. Costs of repairs and projects are worked out without it. This cannot be undone.`}
						confirmLabel="Delete receipt"
						confirmIcon={Icon.Delete}
						destructive
						class="text-destructive h-11 text-base"
					>
						<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Delete
					</ConfirmSubmit>
				</form>
			{/if}
		</div>
	</header>

	<section class="space-y-2" aria-labelledby="receipt-lines">
		<h3 id="receipt-lines" class="flex items-baseline gap-2 text-lg font-semibold">Parts <span class="text-muted-foreground text-base font-normal tabular-nums">{parts}</span></h3>
		<div class="rounded-lg border">
			<ul class="divide-y">
				{#each r.lines as l (l.part_id)}
					<li class="flex items-start justify-between gap-4 p-3">
						<span class="min-w-0">
							<a href={itemHref(w.slug, 'part', l.part_id)} class="block text-base break-words underline">{l.part_name}</a>
							<span class="text-muted-foreground text-sm tabular-nums">{quantityText(l.quantity, l.unit)}{#if l.cost && l.quantity !== 1}{' · '}{each(l.cost.amount, l.quantity, l.cost.currency)} {perUnit(l.unit)}{/if}</span>
						</span>
						<span class="shrink-0 text-right text-base tabular-nums">{#if l.cost}{money(l.cost)}{:else}<span class="text-muted-foreground text-sm">No price</span>{/if}</span>
					</li>
				{/each}
				{#if r.gone_parts}
					<li class="text-muted-foreground flex items-start justify-between gap-4 p-3 text-base">
						<span>{r.gone_parts} {r.gone_parts === 1 ? 'part' : 'parts'} deleted since</span>
						{#if r.gone_cost}<span class="shrink-0 tabular-nums">{money(r.gone_cost)}</span>{/if}
					</li>
				{/if}
				{#if r.shipping}
					<li class="flex items-start justify-between gap-4 p-3 text-base"><span>Shipping and other costs</span><span class="shrink-0 tabular-nums">{money(r.shipping)}</span></li>
				{/if}
			</ul>
			{#if r.total.totals.length}
				<p class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 border-t px-3 py-2.5">
					<span class="text-base font-medium">Total</span>
					<span class="text-lg font-semibold tabular-nums">{sum(r.total)}</span>
					{#if r.total.unpriced}<span class="text-muted-foreground w-full text-sm">Not counted: {unpriced(r.total)}.</span>{/if}
				</p>
			{/if}
		</div>
	</section>

	{#if r.note}<section class="space-y-1"><h3 class="text-lg font-semibold">Note</h3><p class="text-base break-words whitespace-pre-line">{r.note}</p></section>{/if}

	{#if r.files.length || r.can_edit}
		<section class="space-y-3" aria-labelledby="receipt-paper">
			<h3 id="receipt-paper" class="text-lg font-semibold">Photos and PDFs</h3>
			{#if r.files.length}
				<ul class="divide-y rounded-lg border">
					{#each r.files as f (f.id)}
						<li class="flex items-center gap-3 p-3">
							<a href={f.url} target="_blank" rel="noopener" class="flex min-w-0 flex-1 items-center gap-3">
								{#if f.thumb_url}<img src={f.thumb_url} alt="" loading="lazy" class="bg-muted size-16 shrink-0 rounded-md border object-cover" />
								{:else}<span class="bg-muted text-muted-foreground grid size-16 shrink-0 place-items-center rounded-md border"><Icon.Document class="size-6" aria-hidden="true" /></span>{/if}
								<span class="min-w-0"><span class="block text-base break-words underline">{f.name}</span><span class="text-muted-foreground text-sm tabular-nums">{f.thumb_url ? 'Photo' : 'PDF'} · {fileSize(f.size)}</span></span>
							</a>
							{#if r.can_edit}
								<form method="POST" action="?/removeFile" use:enhance>
									<input type="hidden" name="file_id" value={f.id} />
									<ConfirmSubmit title={`Remove ${f.name}?`} description="The file is deleted from this receipt. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 px-2 text-sm">
										<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
									</ConfirmSubmit>
								</form>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
			{#if r.can_edit}<ReceiptFiles slug={w.slug} receiptId={r.id} have={r.files.length} />{/if}
		</section>
	{/if}
</article>
