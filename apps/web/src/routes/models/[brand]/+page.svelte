<script lang="ts">
	import BrandPage from '#lib/components/models/brand-page.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<BrandPage brand={data.brand} />
