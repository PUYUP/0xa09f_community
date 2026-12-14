<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';

	const origin = $derived(siteOrigin(page.url.origin));
</script>

<Seo
	title="Contact"
	description="How to reach the a09f team for support, feedback, content removal, or security reports."
	type="article"
	schema={[breadcrumbs(origin, [{ name: 'a09f', path: '/' }, { name: 'Contact', path: '/contact' }])]}
/>

<article class="mx-auto max-w-3xl space-y-8 text-lg leading-relaxed">
	<header class="space-y-3">
		<h1 class="text-3xl font-bold sm:text-4xl">Contact</h1>
		<p>
			Questions, bug reports, account help, or content takedown requests—here is how to reach us.
		</p>
	</header>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Email</h2>
		<p>
			For general support, feedback, privacy inquiries, or content removal requests, email us at
			<a href="mailto:hello@a09f.com" class="underline">hello@a09f.com</a>.
		</p>
	</section>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Reporting content</h2>
		<p>
			If you see spam, copyright issues, or anything that breaks our
			<a href="/terms#community" class="underline">community rules</a>, you can use the
			<strong>Report</strong> action directly on a post or comment while signed in, or email us with
			a link to the page.
		</p>
	</section>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Repair help from the community</h2>
		<p>
			If you are stuck on a repair or build, you can ask fellow members on the
			<a href="/help" class="underline">Help wanted</a> board.
		</p>
	</section>
</article>
