<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import InvoiceForm from '#lib/components/invoice-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { itemHref } from '#lib/assets.js';
	import { boughtOn as dayText } from '#lib/receipts.js';
	import { page } from '$app/state';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const repair = $derived(itemHref(w.slug, 'device', data.draft.repair.id));
	const before = $derived(data.draft.invoices ?? []);
	const warranty = $derived(before.find((v) => v.warranty_until && v.warranty_until >= data.today));
</script>

<Seo title={`New invoice · ${w.name}`} description="What the customer pays for a repair." noindex />

<div class="max-w-3xl space-y-4">
	<a href={repair} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{data.draft.repair.name}</a>
	<div class="space-y-1">
		<h2 class="text-xl font-semibold sm:text-2xl">New invoice</h2>
		{#if data.draft.estimate}<p class="text-muted-foreground text-base">As approved in <a href={`/w/${w.slug}/estimates/${data.draft.estimate.id}`} class="underline">estimate {data.draft.estimate.number}</a>. Change what turned out differently.</p>{/if}
	</div>
	{#if before.length}
		<Alert><AlertDescription class="text-base">This repair already has {#each before as v, i (v.id)}{i ? ', ' : ''}<a href={`/w/${w.slug}/invoices/${v.id}`} class="underline">{v.number}</a>{/each}. Remove what was billed there from this one.{#if warranty?.warranty_until}{' '}The work on {warranty.number} is under warranty until {dayText(warranty.warranty_until)}.{/if}</AlertDescription></Alert>
	{/if}
	<Card.Root>
		<Card.Content>
			{#key page.url.search}
				<InvoiceForm draft={data.draft} today={data.today} error={form?.error ?? ''} values={form?.values} submitLabel="Create invoice" cancelHref={repair} />
			{/key}
		</Card.Content>
	</Card.Root>
</div>
