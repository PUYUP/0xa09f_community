<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import ItemList from '#lib/components/item-list.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
</script>

<Seo title={`Inventory · ${w.name}`} description={`The tools and parts of ${w.name} on a09f.`} noindex />

<ItemList {data} slug={w.slug} />
