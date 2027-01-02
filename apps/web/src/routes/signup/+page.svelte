<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AuthFlow from '#lib/components/auth-flow.svelte';
	import type { PageProps } from './$types';

	let { form }: PageProps = $props();
</script>

<Seo title="Sign up" description="Join a09f, the logbook and community for people who repair and restore electronics, cars and motorcycles." noindex />

<AuthFlow mode="signup" {form} />
