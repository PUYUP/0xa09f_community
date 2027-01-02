<script lang="ts">
	import ModelPage from '#lib/components/models/model-page.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<ModelPage model={data.model} />
