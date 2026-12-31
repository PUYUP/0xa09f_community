<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';

	const origin = $derived(siteOrigin(page.url.origin));
</script>

<Seo
	title="About"
	description="About a09f: a community and workshop logbook for electronics repair, restoration, and builds."
	type="article"
	schema={[breadcrumbs(origin, [{ name: 'a09f', path: '/' }, { name: 'About', path: '/about' }])]}
/>

<article class="mx-auto max-w-3xl space-y-8 text-lg leading-relaxed">
	<header class="space-y-3">
		<h1 class="text-3xl font-bold sm:text-4xl">About a09f</h1>
		<p>
			a09f is a shared bench logbook and community for people who repair, restore, and build
			electronics—from vintage radios and test gear to custom PCBs and embedded projects.
		</p>
	</header>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Why a09f exists</h2>
		<p>
			Repair notes, measurements, schematics, and hard-won fixes often end up scattered across
			notebooks, chat threads, or forgotten folders. a09f keeps each device, tool, and project in
			one place with a dated logbook so you and your workshop can pick up where you left off.
		</p>
	</section>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">What you can do here</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>
				<strong>Workshops:</strong> Run a personal bench or collaborate with others, with public,
				member-only, or private visibility.
			</li>
			<li>
				<strong>Logbooks:</strong> Record step-by-step troubleshooting, status changes, photos,
				attachments (logs, PDFs, dumps), tools used, and parts consumed.
			</li>
			<li>
				<strong>Parts, tools &amp; BOMs:</strong> Track spare parts, stock levels, and shopping lists
				linked directly to repairs and builds.
			</li>
			<li>
				<strong>Community:</strong> Share bench photos, ask for help when stuck, and learn from
				other people's repairs.
			</li>
		</ul>
	</section>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Get in touch</h2>
		<p>
			Have a question, feedback, or need help with your account? Visit our
			<a href="/contact" class="underline">Contact</a> page or read our
			<a href="/terms" class="underline">Terms</a> and
			<a href="/privacy" class="underline">Privacy Policy</a>.
		</p>
	</section>
</article>
