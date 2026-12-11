<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AuthFlow from '#lib/components/auth-flow.svelte';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
</script>

<Seo title="Log in with a code" description="Log in to a09f with a code sent to your email." noindex />

<AuthFlow mode="code-login" {form} />
