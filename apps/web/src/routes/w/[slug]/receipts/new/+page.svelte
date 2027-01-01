<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import ReceiptForm from '#lib/components/receipt-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
</script>

<Seo title={`Add a receipt · ${w.name}`} description="Parts bought together." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Add a receipt</h2>
	<Card.Root>
		<Card.Content>
			<ReceiptForm slug={w.slug} toBuy={data.toBuy} boughtFor={data.boughtFor} today={data.today} error={form?.error ?? ''} values={form?.values} submitLabel="Add receipt" cancelHref={`/w/${w.slug}/receipts`} />
		</Card.Content>
	</Card.Root>
</div>
