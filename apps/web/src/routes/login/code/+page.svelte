<script lang="ts">
	import AuthFlow from '#lib/components/auth-flow.svelte';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
</script>

<svelte:head><title>Log in with a code · a09f</title></svelte:head>

<AuthFlow mode="code-login" {form} />
