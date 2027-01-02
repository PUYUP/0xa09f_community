<!--
  Print labels for one page of a list, on A4 sheets of labels.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import LabelPages from '#lib/components/label-pages.svelte';
	import AssetLabel from '#lib/components/asset-label.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { assetSubtitle } from '#lib/assets.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const workshop = $derived(data.workshop);
</script>

<Seo title={`Print labels · ${workshop.name}`} description="Print item labels." noindex />

<div class="space-y-6 print:hidden">
	<a href={data.back} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Back</a>
	<div class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Label class="size-7" aria-hidden="true" />Print labels</h1>
		<p class="text-muted-foreground max-w-prose text-base">
			{data.labels.length} {data.labels.length === 1 ? 'label' : 'labels'}, one for each item on that page of the list. They print on A4 sheets of 3 × 7 labels of 63.5 × 38.1 mm (Avery L7160 or similar). In the print dialog choose A4, no margins and 100% scale.
		</p>
	</div>
	{#if data.labels.length}
		<Button type="button" class="h-11 text-base" onclick={() => window.print()}><Icon.Print data-icon="inline-start" class="size-5" aria-hidden="true" /> Print</Button>
		<noscript><p class="text-muted-foreground text-base">Use your browser's Print command.</p></noscript>
	{/if}
	<p class="text-muted-foreground text-sm">Preview</p>
</div>

<LabelPages labels={data.labels}>
	{#snippet label(l)}<AssetLabel qr={l.qr} name={l.asset.name} subtitle={assetSubtitle(l.asset)} number={l.asset.id} workshop={workshop.name} />{/snippet}
</LabelPages>
