<!--
  Not found, no access, or something broke. Never indexed.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { page } from '$app/state';
	import { Button } from '#lib/components/ui/button/index.js';

	const notFound = $derived(page.status === 404);
	const title = $derived(notFound ? 'Page not found' : page.status === 403 ? 'No access' : 'Something went wrong');
</script>

<Seo {title} description="This page is not available on a09f." noindex />

<section class="mx-auto max-w-xl space-y-4 py-10 text-center">
	<p class="text-muted-foreground text-base">Error {page.status}</p>
	<h1 class="text-2xl font-bold sm:text-3xl">{title}</h1>
	<p class="text-muted-foreground text-lg">
		{#if notFound}
			This page does not exist, or it is private.
		{:else if page.status === 403}
			You do not have access to this page.
		{:else}
			{page.error?.message ?? 'Please try again in a moment.'}
		{/if}
	</p>
	<Button href="/" size="lg" class="h-12 text-base"><Icon.Back data-icon="inline-start" class="size-5" aria-hidden="true" /> Go to the home page</Button>
</section>
