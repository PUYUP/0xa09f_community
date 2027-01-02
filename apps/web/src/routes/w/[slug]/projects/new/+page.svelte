<script lang="ts">
	import { page } from '$app/state';
	import Seo from '#lib/components/seo.svelte';
	import AssetForm from '#lib/components/asset-form.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	// Added from a list of one field: that one is chosen.
	const startField = $derived(page.url.searchParams.get('field') ?? '');
</script>

<Seo title={`Add a project · ${w.name}`} description="Add something to build." noindex />

<div class="max-w-3xl space-y-4">
	<h2 class="text-xl font-semibold sm:text-2xl">Add a project</h2>
	<Card.Root>
		<Card.Content>
			<AssetForm visibility={w.visibility} fields={w.fields} field={startField} kind="project" kinds={['project']} error={form?.error ?? ''} values={form?.values} submitLabel="Add" cancelHref={`/w/${w.slug}/projects`} />
		</Card.Content>
	</Card.Root>
</div>
