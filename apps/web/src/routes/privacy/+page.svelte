<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';

	const sections = [
		{ id: 'collect', title: '1. Information we collect' },
		{ id: 'use', title: '2. How we use it' },
		{ id: 'sharing', title: '3. What is public vs. private' },
		{ id: 'cookies', title: '4. Cookies and local storage' },
		{ id: 'retention', title: '5. Retention and deletion' },
		{ id: 'contact', title: '6. Contact' }
	];
	const origin = $derived(siteOrigin(page.url.origin));
</script>

<Seo
	title="Privacy Policy"
	description="How a09f collects, uses, stores, and protects your account and workshop data."
	type="article"
	schema={[breadcrumbs(origin, [{ name: 'a09f', path: '/' }, { name: 'Privacy Policy', path: '/privacy' }])]}
/>

<article class="mx-auto max-w-3xl space-y-8 text-lg leading-relaxed">
	<header class="space-y-2">
		<h1 class="text-3xl font-bold sm:text-4xl">Privacy Policy</h1>
		<p class="text-muted-foreground text-base">Last updated: January 2, 2027</p>
		<p>
			This Privacy Policy explains what information a09f collects when you use our website and
			services, why we collect it, and the choices you have.
		</p>
	</header>

	<nav aria-label="Contents" class="rounded-lg border p-4 text-base">
		<p class="mb-2 font-semibold">Contents</p>
		<ol class="space-y-1">
			{#each sections as s (s.id)}<li><a class="underline" href={`#${s.id}`}>{s.title}</a></li>{/each}
		</ol>
	</nav>

	<section id="collect" class="space-y-3">
		<h2 class="text-2xl font-semibold">1. Information we collect</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>
				<strong>Account details:</strong> your email address, handle, display name, bio, and
				authentication credentials (or basic profile info from Google if you sign in with Google).
			</li>
			<li>
				<strong>Content you create:</strong> workshops, assets, logbook entries, comments, posts,
				and uploaded photos or file attachments. Uploaded photos have EXIF metadata (such as GPS
				location) stripped when processed.
			</li>
			<li>
				<strong>Details of people and vehicles, if you write them down:</strong> the name and contact details
				of a customer or owner, and a vehicle's number plate, VIN or frame number, engine number and the like. All of
				these are optional. Ask the person before you write down details that are not yours.
			</li>
			<li>
				<strong>What you follow:</strong> the items, workshops, models and people you choose to
				follow. Everyone sees how many follow something; the person it is about is told who.
			</li>
			<li>
				<strong>Basic operational logs:</strong> standard server request logs (IP address, browser
				user-agent, timestamps) used to keep the service reliable and protect against abuse.
			</li>
		</ul>
	</section>

	<section id="use" class="space-y-3">
		<h2 class="text-2xl font-semibold">2. How we use it</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>To run your account, workshops, logbooks, notifications, and email digests.</li>
			<li>To send transactional emails such as login verification codes and password resets.</li>
			<li>To prevent spam, abuse, and unauthorized access.</li>
		</ul>
		<p>We do not sell your personal information or show third-party advertising.</p>
	</section>

	<section id="sharing" class="space-y-3">
		<h2 class="text-2xl font-semibold">3. What is public vs. private</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>
				<strong>Public workshops &amp; profile posts:</strong> visible to anyone on the web and
				indexed by search engines.
			</li>
			<li>
				<strong>Members-only workshops:</strong> visible only to signed-in a09f members.
			</li>
			<li>
				<strong>Private workshops, items kept to the workshop's people &amp; item documents:</strong>
				visible only to members of that workshop. A link to a manual may be shown to visitors when a
				member chooses so; uploaded files never are.
			</li>
			<li>
				<strong>An owner's details and a vehicle's numbers:</strong> visible only to members of the workshop, even when
				the workshop is public; visitors cannot find anything by searching for them. They appear on an estimate, an
				invoice or a printed paper only when a member puts them there, and whoever is given that paper can read them.
			</li>
			<li>
				<strong>What a photo shows:</strong> everyone who can see a photo can also read a number plate, an address or a
				face in it. Members can hide such parts of a photo they added: the picture itself is changed and the old files are
				deleted. A copy can stay in our provider's cache for up to a day.
			</li>
			<li>
				<strong>Items handed over:</strong> when you hand an item over to someone, its photos, its
				logbook and the names of those who wrote it go to their workshop, and whoever can see that
				workshop can see them. The details of its owner never go along. A vehicle's
				numbers go along only if you choose so. If you offer an item
				to an email address, we use the address to send that offer and erase it once the offer is
				answered or taken back.
			</li>
			<li>
				<strong>Service providers:</strong> we use infrastructure providers for hosting, object
				storage, and email delivery solely to operate a09f.
			</li>
		</ul>
	</section>

	<section id="cookies" class="space-y-3">
		<h2 class="text-2xl font-semibold">4. Cookies and local storage</h2>
		<p>
			We use our own cookies only, and only for what the site needs: to keep you signed in, to show a
			message or go back to the right page after a step, and to remember your theme, whether you look at
			electronics, vehicles or both, and that you asked us not to remind you about your profile for a
			while. We do not use third-party tracking cookies.
		</p>
		<p>
			So that nothing is lost without a connection, your browser keeps on your device what a09f does
			not have yet: logbook text, and photos and quick logs on their way. Each is removed from the
			device once it is sent, or when you remove it. While you are logged in the browser also keeps a
			page to write on without a connection (nothing of yours is in it), and your handle and the names
			of the workshops you write in, which are removed when you log out. On a shared device, send or remove what is waiting before you
			log out: only you can send it, but it stays in that browser until then.
		</p>
	</section>

	<section id="retention" class="space-y-3">
		<h2 class="text-2xl font-semibold">5. Retention and deletion</h2>
		<p>
			You can edit or delete your entries, photos, attachments, posts, and profile information at any
			time. As described in our <a href="/terms#workshops" class="underline">Terms</a>, deleting a
			workshop removes the workshop itself while keeping member-contributed knowledge unless you
			remove your own items or request deletion.
		</p>
	</section>

	<section id="contact" class="space-y-3">
		<h2 class="text-2xl font-semibold">6. Contact</h2>
		<p>
			If you have questions about this policy or want to request account or data deletion, please
			reach out via <a href="/contact" class="underline">Contact</a> or email
			<a href="mailto:hello@a09f.com" class="underline">hello@a09f.com</a>.
		</p>
	</section>
</article>
