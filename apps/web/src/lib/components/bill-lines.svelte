<!-- What is on an invoice or an estimate: the work, the parts, a discount and the total. -->
<script lang="ts">
	import { money } from '#lib/money.js';
	import { quantityText, timesPrice } from '#lib/units.js';
	import type { InvoiceLine } from '#lib/server/api.js';

	let { bill }: { bill: { currency: string; lines: InvoiceLine[]; discount: number; total: number } } = $props();
	const m = (amount: number) => money({ amount, currency: bill.currency });
	const groups = $derived(
		[
			{ title: 'Work', lines: bill.lines.filter((l) => l.kind === 'work') },
			{ title: 'Parts', lines: bill.lines.filter((l) => l.kind === 'part') }
		].filter((g) => g.lines.length)
	);
</script>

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
	{#if bill.discount}<p class="flex justify-between gap-4 border-b p-3 text-base"><span>Discount</span><span class="shrink-0 tabular-nums">−{m(bill.discount)}</span></p>{/if}
	<p class="flex items-baseline justify-between gap-4 px-3 py-2.5"><span class="text-base font-medium">Total</span><span class="text-lg font-semibold tabular-nums">{m(bill.total)}</span></p>
</div>
