<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import InvoiceForm from '#lib/components/invoice-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { itemHref } from '#lib/assets.js';
	import { page } from '$app/state';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const repair = $derived(itemHref(w.slug, 'device', data.draft.repair.id));
	const before = $derived(data.draft.invoices);
</script>

<Seo title={`New invoice · ${w.name}`} description="What the customer pays for a repair." noindex />

<div class="max-w-3xl space-y-4">
	<a href={repair} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{data.draft.repair.name}</a>
	<h2 class="text-xl font-semibold sm:text-2xl">New invoice</h2>
	{#if before.length}
		<Alert><AlertDescription class="text-base">This repair already has {#each before as v, i (v.id)}{i ? ', ' : ''}<a href={`/w/${w.slug}/invoices/${v.id}`} class="underline">{v.number}</a>{/each}. Remove what was billed there from this one.</AlertDescription></Alert>
	{/if}
	<Card.Root>
		<Card.Content>
			{#key page.url.search}
				<InvoiceForm draft={data.draft} today={data.today} error={form?.error ?? ''} values={form?.values} submitLabel="Create invoice" cancelHref={repair} />
			{/key}
		</Card.Content>
	</Card.Root>
</div>
