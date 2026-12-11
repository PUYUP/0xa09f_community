<!--
  Print one label for an item (outside the workshop's layout: only the label
  is printed). The page is the label's size, for label printers; for sheets
  of labels use the inventory's "Print labels".
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetLabel from '#lib/components/asset-label.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { assetSubtitle } from '#lib/assets.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
</script>

<Seo title={`Label: ${a.name} · ${w.name}`} description={`Print a label for ${a.name}.`} noindex />

<div class="space-y-6 print:hidden">
	<a href={`/workshops/${w.slug}/inventory/${a.id}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}</a>
	<div class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Label class="size-7" aria-hidden="true" />Print a label</h1>
		<p class="text-muted-foreground max-w-prose text-base">
			Stick it on the {a.kind === 'part' ? 'drawer or bag' : a.kind}. Scanning the code with a phone opens this item's page. The label is 63.5 × 38.1 mm: the size of most label printers' standard labels.
		</p>
	</div>
	<Button type="button" class="h-11 text-base" onclick={() => window.print()}><Icon.Print data-icon="inline-start" class="size-5" aria-hidden="true" /> Print</Button>
	<noscript><p class="text-muted-foreground text-base">Use your browser's Print command.</p></noscript>
	<p class="text-muted-foreground text-sm">Preview</p>
</div>

<div class="label-frame w-fit">
	<AssetLabel qr={data.qr} name={a.name} subtitle={assetSubtitle(a)} number={a.id} workshop={w.name} />
</div>

<style>
	.label-frame {
		outline: 1px dashed var(--border);
	}
	@media print {
		.label-frame {
			outline: none;
		}
	}
	@page {
		size: 63.5mm 38.1mm;
		margin: 0;
	}
</style>
