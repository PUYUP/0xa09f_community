<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetForm from '#lib/components/asset-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
</script>

<Seo title={`Add to inventory · ${w.name}`} description="Add a tool or a part." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Add to inventory</h2>
	<Card.Root>
		<Card.Content>
			<AssetForm
				kind={data.kind}
				kinds={['tool', 'part']}
				error={form?.error ?? ''}
				values={form?.values}
				submitLabel="Add"
				cancelHref={`/workshops/${w.slug}/inventory`}
			/>
		</Card.Content>
	</Card.Root>
</div>
