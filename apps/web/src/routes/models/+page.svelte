<script lang="ts">
	import BrandsPage from '#lib/components/models/brands-page.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<BrandsPage list={data.list} />
