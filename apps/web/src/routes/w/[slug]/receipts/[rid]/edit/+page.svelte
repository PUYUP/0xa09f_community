<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import ReceiptForm from '#lib/components/receipt-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
</script>

<Seo title={`Edit receipt · ${w.name}`} description="Parts bought together." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Edit receipt</h2>
	<p class="text-muted-foreground text-base">The stock follows what you change here. Photos and PDFs are added on the receipt's page.</p>
	<Card.Root>
		<Card.Content>
			<ReceiptForm slug={w.slug} receipt={data.receipt} toBuy={data.toBuy} error={form?.error ?? ''} values={form?.values} submitLabel="Save" cancelHref={`/w/${w.slug}/receipts/${data.receipt.id}`} />
		</Card.Content>
	</Card.Root>
</div>
