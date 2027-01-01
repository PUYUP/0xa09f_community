<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import InvoiceForm from '#lib/components/invoice-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const e = $derived(data.estimate);
</script>

<Seo title={`Edit estimate ${e.number} · ${w.name}`} description="What a repair is going to cost." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Edit estimate {e.number}</h2>
	{#if e.status === 'sent'}<p class="text-muted-foreground text-base">This estimate was sent. Send the customer the new one after you save.</p>{/if}
	<Card.Root>
		<Card.Content>
			<InvoiceForm kind="estimate" invoice={e} error={form?.error ?? ''} values={form?.values} submitLabel="Save" cancelHref={`/w/${w.slug}/estimates/${e.id}`} />
		</Card.Content>
	</Card.Root>
</div>
