<script lang="ts">
	import { page } from '$app/state';
	import Seo from '#lib/components/seo.svelte';
	import { findableWorkshop } from '#lib/seo.js';
	import ItemList from '#lib/components/item-list.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	// In search results when the workshop is public, the list unfiltered (no
	// ?query) and not empty; filtered pages point to it (canonical) anyway.
	const noindex = $derived(!findableWorkshop(w) || page.url.search !== '' || data.list.total === 0);
</script>

<Seo title={`Repairs · ${w.name}`} description={`What is being repaired and restored at ${w.name} on a09f.`} {noindex} />

<ItemList {data} slug={w.slug} fields={w.fields} />
