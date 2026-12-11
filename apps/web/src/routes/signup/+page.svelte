<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AuthFlow from '#lib/components/auth-flow.svelte';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
</script>

<Seo title="Sign up" description="Join a09f, the community for electronics hobbyists who repair and restore equipment." noindex />

<AuthFlow mode="signup" {form} />
