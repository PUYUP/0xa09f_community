<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetForm from '#lib/components/asset-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
</script>

<Seo title={`Add a project · ${w.name}`} description="Add something to build." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Add a project</h2>
	<Card.Root>
		<Card.Content>
			<AssetForm kind="project" kinds={['project']} error={form?.error ?? ''} values={form?.values} submitLabel="Add" cancelHref={`/workshops/${w.slug}/projects`} />
		</Card.Content>
	</Card.Root>
</div>
