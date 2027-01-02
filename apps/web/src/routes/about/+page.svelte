<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';

	const origin = $derived(siteOrigin(page.url.origin));
</script>

<Seo
	title="About"
	description="About a09f: a logbook and community for people who repair and restore electronics, cars and motorcycles."
	type="article"
	schema={[breadcrumbs(origin, [{ name: 'a09f', path: '/' }, { name: 'About', path: '/about' }])]}
/>

<article class="mx-auto max-w-3xl space-y-8 text-lg leading-relaxed">
	<header class="space-y-3">
		<h1 class="text-3xl font-bold sm:text-4xl">About a09f</h1>
		<p>
			a09f is the logbook for things worth fixing: a place to record, share and ask about the repair and restoration of
			electronics, cars and motorcycles, from a tube radio that hums to a car that comes back from a barn.
		</p>
	</header>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Why a09f exists</h2>
		<p>
			Notes, readings, diagrams and hard-won fixes end up scattered across notebooks, chat threads and the phone’s
			gallery. Good restorations are shown in videos, where the one value you need is hard to find again. a09f keeps
			each repair, project and tool in one place with a dated logbook, so you can pick up where you left off and others
			can find what you found.
		</p>
	</section>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">Two fields, kept apart</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>
				<strong>Electronics:</strong> radios, amplifiers, consoles, test gear and your own builds, with circuit symbols to
				sketch with, supply readings and calibrations.
			</li>
			<li>
				<strong>Vehicles:</strong> cars, motorcycles and the like, with an outline to mark rust and filler on, numbered bags
				for what comes off, parts sent out to specialists, and what is still original.
			</li>
		</ul>
		<p>
			A workshop does one of the two or both, and every repair, project, tool and part says which it is for. What they share
			is the way of working: look closely, write it down, one careful step at a time.
		</p>
	</section>

	<section class="space-y-3">
		<h2 class="text-2xl font-semibold">What you can do here</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>
				<strong>Workshops:</strong> Your own bench or garage, or one you run with others: public, for a09f members only, or
				private.
			</li>
			<li>
				<strong>Logbooks:</strong> Every step with its status, photos you can draw on, readings, hours, documents, and the
				tools and parts used.
			</li>
			<li>
				<strong>Parts and tools:</strong> What you have in stock and where it lies, what each job still needs, and one
				shopping list.
			</li>
			<li>
				<strong>Models:</strong> A page for every model people work on, with what usually goes wrong and what fixed it.
			</li>
			<li>
				<strong>Community:</strong> Ask for help when stuck, follow a restoration, and learn from other people’s repairs.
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
