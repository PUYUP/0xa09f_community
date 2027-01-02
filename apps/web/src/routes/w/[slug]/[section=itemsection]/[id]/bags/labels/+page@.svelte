<!--
  Print labels for bags of parts (outside the workshop's layout: only the
  labels print). Numbered ones can be printed and stuck on before taking
  anything apart: the code opens an empty bag, ready to be filled in.
-->
<script lang="ts">
	import BagLabel from '#lib/components/vehicle/bag-label.svelte';
	import LabelPages, { PER_SHEET } from '#lib/components/label-pages.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { page } from '$app/state';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const a = $derived(data.asset);
	const n = $derived(data.labels.length);
	let paper = $state<'sheet' | 'single'>('sheet');
	let skip = $state('');
	const chip = (on: boolean) => `inline-flex h-10 cursor-pointer items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium ${on ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
</script>

<Seo title={`Bag labels: ${a.name} · ${a.workshop?.name ?? ''}`} description="Print labels for bags of parts." noindex />

<div class="space-y-6 print:hidden">
	<a href={data.back} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}: bags</a>
	<div class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.Label class="size-7" aria-hidden="true" />Bag labels</h1>
		<p class="text-muted-foreground max-w-prose text-base">Scan the code with a phone to open the bag. Numbered labels can go on the bags before you start: a bag with nothing in it opens ready to be filled in.</p>
	</div>

	<section class="max-w-2xl space-y-4 rounded-lg border p-4" aria-label="Which labels">
		<div class="flex flex-wrap gap-2">
			{#if data.mode === 'chosen'}<span class={chip(true)}><Icon.Selected class="size-4" aria-hidden="true" />{n} you chose</span>{/if}
			<a href={page.url.pathname} class={chip(data.mode === 'off')} aria-current={data.mode === 'off' ? 'true' : undefined}>{#if data.mode === 'off'}<Icon.Selected class="size-4" aria-hidden="true" />{:else}<Icon.Bag class="size-4" aria-hidden="true" />{/if}Bags still off ({data.off})</a>
		</div>
		<form method="GET" class="flex flex-wrap items-end gap-3">
			<div class="space-y-1.5">
				<Label for="labels-from" class="text-base">Numbered from</Label>
				<Input id="labels-from" name="from" required inputmode="numeric" pattern={'[1-9][0-9]{0,4}'} maxlength={5} value={data.from} class="h-11 w-32 text-base tabular-nums" />
			</div>
			<div class="space-y-1.5">
				<Label for="labels-count" class="text-base">How many</Label>
				<Input id="labels-count" name="count" required inputmode="numeric" pattern={'[1-9][0-9]{0,2}'} maxlength={3} value={data.count} class="h-11 w-24 text-base tabular-nums" />
			</div>
			<Button type="submit" variant="outline" class="h-11 text-base"><Icon.Show data-icon="inline-start" class="size-5" aria-hidden="true" /> Show them</Button>
		</form>
	</section>

	{#if n}
		<section class="max-w-2xl space-y-4 rounded-lg border p-4" aria-label="On what paper">
			<div class="flex flex-wrap gap-2" role="radiogroup" aria-label="Paper">
				{#each [{ value: 'sheet' as const, label: 'A4 label sheets', icon: Icon.Document }, { value: 'single' as const, label: 'Label printer', icon: Icon.Print }] as p (p.value)}
					<label class="has-focus-visible:ring-ring/50 has-focus-visible:ring-3 {chip(paper === p.value)}"><input type="radio" name="paper" value={p.value} bind:group={paper} class="sr-only" /><p.icon class="size-4" aria-hidden="true" />{p.label}</label>
				{/each}
			</div>
			{#if paper === 'sheet'}
				<p class="text-muted-foreground max-w-prose text-base">3 × 7 labels of 63.5 × 38.1 mm (Avery L7160 or similar). In the print dialog choose A4, no margins and 100% scale.</p>
				<div class="space-y-1.5">
					<Label for="labels-skip" class="text-base" optional>Labels to skip</Label>
					<Input id="labels-skip" bind:value={skip} inputmode="numeric" maxlength={2} placeholder="0" aria-describedby="labels-skip-note" class="h-11 w-24 text-base tabular-nums" />
					<p id="labels-skip-note" class="text-muted-foreground text-sm">Gone from the first sheet already, counted from the top left.</p>
				</div>
			{:else}
				<p class="text-muted-foreground max-w-prose text-base">One label of 63.5 × 38.1 mm to a page: the size of most label printers' standard labels.</p>
			{/if}
			<Button type="button" class="h-11 text-base" onclick={() => window.print()}><Icon.Print data-icon="inline-start" class="size-5" aria-hidden="true" /> Print {n} {n === 1 ? 'label' : 'labels'}</Button>
			<noscript><p class="text-muted-foreground text-base">Use your browser's Print command.</p></noscript>
			{#if data.left}<p class="text-muted-foreground text-sm">Ten sheets at a time: {data.left} more are not shown. Choose them in the list, or print them by number.</p>{/if}
		</section>
		<p class="text-muted-foreground text-sm">Preview</p>
	{:else}
		<p class="text-muted-foreground text-base">No bag is off the vehicle. Print numbered labels to start with.</p>
	{/if}
</div>

{#key paper}
	<LabelPages labels={data.labels} single={paper === 'single'} skip={Math.min(Number(skip) || 0, PER_SHEET - 1)}>
		{#snippet label(l)}<BagLabel qr={l.qr} number={l.number} name={l.name} where={l.where} vehicle={a.name} />{/snippet}
	</LabelPages>
{/key}
