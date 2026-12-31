<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import InvoiceForm from '#lib/components/invoice-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const v = $derived(data.invoice);
</script>

<Seo title={`Edit invoice ${v.number} · ${w.name}`} description="What the customer pays for a repair." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Edit invoice {v.number}</h2>
	{#if v.paid_on}<p class="text-muted-foreground text-base">This invoice is marked as paid. It stays so when you save.</p>{/if}
	<Card.Root>
		<Card.Content>
			<InvoiceForm invoice={v} error={form?.error ?? ''} values={form?.values} submitLabel="Save" cancelHref={`/w/${w.slug}/invoices/${v.id}`} />
		</Card.Content>
	</Card.Root>
</div>
