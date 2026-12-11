<!--
  Print labels for one page of the inventory, on A4 sheets of 3 × 7 labels
  of 63.5 × 38.1 mm (Avery L7160 and the like). On screen a preview that
  wraps (nothing scrolls sideways); on paper the exact sheet layout.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetLabel from '#lib/components/asset-label.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { assetSubtitle } from '#lib/assets.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const workshop = $derived(data.workshop);
	const PER_SHEET = 21;
	const sheets = $derived(Array.from({ length: Math.ceil(data.labels.length / PER_SHEET) }, (_, i) => data.labels.slice(i * PER_SHEET, (i + 1) * PER_SHEET)));
</script>

<Seo title={`Print labels · ${workshop.name}`} description="Print inventory labels." noindex />

<div class="space-y-6 print:hidden">
	<a href={data.back} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Inventory</a>
	<div class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Label class="size-7" aria-hidden="true" />Print labels</h1>
		<p class="text-muted-foreground max-w-prose text-base">
			{data.labels.length} {data.labels.length === 1 ? 'label' : 'labels'}, one for each item on that page of the inventory. They print on A4 sheets of 3 × 7 labels of 63.5 × 38.1 mm (Avery L7160 or similar). In the print dialog choose A4, no margins and 100% scale.
		</p>
	</div>
	{#if data.labels.length}
		<Button type="button" class="h-11 text-base" onclick={() => window.print()}><Icon.Print data-icon="inline-start" class="size-5" aria-hidden="true" /> Print</Button>
		<noscript><p class="text-muted-foreground text-base">Use your browser's Print command.</p></noscript>
	{/if}
	<p class="text-muted-foreground text-sm">Preview</p>
</div>

{#each sheets as sheet, i (i)}
	<div class="sheet">
		{#each sheet as l (l.asset.id)}
			<div class="cell"><AssetLabel qr={l.qr} name={l.asset.name} subtitle={assetSubtitle(l.asset)} number={l.asset.id} workshop={workshop.name} /></div>
		{/each}
	</div>
{/each}

<style>
	/* Screen: a wrapping preview. */
	.sheet {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: 1rem;
	}
	.cell {
		outline: 1px dashed var(--border);
	}
	/* Paper: A4, 3 × 7 labels, Avery L7160 margins and pitch. */
	@media print {
		.sheet {
			display: grid;
			grid-template-columns: repeat(3, 63.5mm);
			grid-auto-rows: 38.1mm;
			column-gap: 2.54mm;
			row-gap: 0;
			gap: 0 2.54mm;
			margin: 0;
			padding: 15.15mm 7.25mm 0;
			width: 210mm;
			height: 297mm;
			box-sizing: border-box;
			break-after: page;
		}
		.sheet:last-child {
			break-after: auto;
		}
		.cell {
			outline: none;
		}
	}
	@page {
		size: A4;
		margin: 0;
	}
</style>
