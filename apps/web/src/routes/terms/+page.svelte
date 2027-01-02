<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import { TERMS_STATUS, TERMS_VERSION } from '#lib/terms.js';

	const sections = [
		{ id: 'account', title: '1. Your account' },
		{ id: 'content', title: '2. Your content and our licence' },
		{ id: 'workshops', title: '3. Workshops and your content' },
		{ id: 'roles', title: '4. Roles inside a workshop' },
		{ id: 'community', title: '5. Community rules' },
		{ id: 'safety', title: '6. Safety' },
		{ id: 'liability', title: '7. No warranty and limits of liability' },
		{ id: 'ending', title: '8. Ending your account' },
		{ id: 'changes', title: '9. Changes to these Terms' }
	];
	const origin = $derived(siteOrigin(page.url.origin));
</script>

<Seo
	title="Terms"
	description="The rules for using a09f, including what happens to content when a workshop is deleted."
	type="article"
	schema={[breadcrumbs(origin, [{ name: 'a09f', path: '/' }, { name: 'Terms', path: '/terms' }])]}
/>

<article class="mx-auto max-w-3xl space-y-8 text-lg leading-relaxed">
	<header class="space-y-2">
		<h1 class="text-3xl font-bold sm:text-4xl">Terms of use</h1>
		<p class="text-muted-foreground text-base">Version {TERMS_VERSION}</p>
		<p class="rounded-lg border border-amber-500/40 bg-amber-50 px-4 py-3 text-base text-amber-900 dark:bg-amber-950 dark:text-amber-100">
			{TERMS_STATUS}
		</p>
		<p>
			a09f is a community for people who repair, restore and build electronics. These Terms explain
			what you can expect from us and what we expect from you. By creating an account you agree to
			them.
		</p>
	</header>

	<nav aria-label="Contents" class="rounded-lg border p-4 text-base">
		<p class="mb-2 font-semibold">Contents</p>
		<ol class="space-y-1">
			{#each sections as s (s.id)}<li><a class="underline" href={`#${s.id}`}>{s.title}</a></li>{/each}
		</ol>
	</nav>

	<section id="account" class="space-y-3">
		<h2 class="text-2xl font-semibold">1. Your account</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>You need to be old enough to agree to these Terms where you live, and at least 16.</li>
			<li>Keep your password and email account safe. You are responsible for what happens under your account.</li>
			<li>One person, one account. Do not pretend to be someone else.</li>
		</ul>
	</section>

	<section id="content" class="space-y-3">
		<h2 class="text-2xl font-semibold">2. Your content and our licence</h2>
		<p>
			"Content" means what members add to a09f: workshop details, assets and their history, log books
			and their steps, photos, measurements, comments and messages.
		</p>
		<ul class="list-disc space-y-2 pl-6">
			<li><strong>You keep ownership</strong> of the content you create.</li>
			<li>
				You give a09f a worldwide, non-exclusive, royalty-free licence to store, display, copy and
				share your content on a09f and its apps, for as long as it is on a09f. We need this to run
				the service; it does not let us sell your content.
			</li>
			<li>Only post content you have the right to post. Do not upload other people's photos, manuals or schematics unless you may.</li>
			<li>
				Content you share in a public or "a09f members" workshop is community knowledge: other
				members may read it, learn from it and refer to it.
			</li>
		</ul>
	</section>

	<section id="workshops" class="space-y-3">
		<h2 class="text-2xl font-semibold">3. Workshops and your content</h2>
		<p>
			A workshop is a shared space that holds equipment, parts and log books. The content inside it
			is the work of its members and part of the community's knowledge, so it outlives the workshop.
		</p>
		<ul class="list-disc space-y-2 pl-6">
			<li>
				<strong>Deleting a workshop does not delete its content.</strong> When the owner deletes a
				workshop, the workshop itself, its member list, its invitations, its purchase receipts,
				its estimates and its invoices are removed. Assets, log
				books, photos, comments and other content made in it stay on a09f. They are no longer part of
				any workshop and stay credited to the members who made them.
			</li>
			<li>
				<strong>Leaving or being removed from a workshop does not delete your content.</strong> What
				you made there stays, credited to you.
			</li>
			<li>
				<strong>An item can go to another workshop with its history.</strong> An admin, or the member
				who added it, can hand it over to someone else, who accepts it into a workshop of their own.
				Its photos, logbook and discussion go along, still credited to the members who made them, and
				what was written before the handover stays as it was written. It cannot be taken back once it
				is accepted.
			</li>
			<li>Members of a deleted workshop are told that it was deleted.</li>
			<li>
				If you want something you created taken down, you can delete that item yourself or ask us
				to. Some information may be kept where the law requires it.
			</li>
		</ul>
	</section>

	<section id="roles" class="space-y-3">
		<h2 class="text-2xl font-semibold">4. Roles inside a workshop</h2>
		<p>Every workshop has exactly one owner, and may have admins, members and viewers.</p>
		<ul class="list-disc space-y-2 pl-6">
			<li><strong>Owner</strong>: full control, including deleting the workshop and giving ownership to someone else.</li>
			<li><strong>Admin</strong>: edits the workshop's settings and manages members and viewers.</li>
			<li><strong>Member</strong>: adds and edits the workshop's content.</li>
			<li><strong>Viewer</strong>: can look, but cannot change anything.</li>
		</ul>
		<p>
			People can only manage those ranked below them. Owners and admins are responsible for who they
			invite and for the content they allow in their workshop. Anyone may leave a workshop at any time;
			the owner first gives ownership to someone else.
		</p>
	</section>

	<section id="community" class="space-y-3">
		<h2 class="text-2xl font-semibold">5. Community rules</h2>
		<ul class="list-disc space-y-2 pl-6">
			<li>Be respectful. No harassment, hate, threats or spam.</li>
			<li>Be honest about the condition and history of equipment you show or pass on.</li>
			<li>No illegal content, and nothing that helps people break the law or harm others.</li>
			<li>Do not share other people's personal information without their permission.</li>
		</ul>
		<p>We may remove content or limit accounts that break these rules.</p>
	</section>

	<section id="safety" class="space-y-3">
		<h2 class="text-2xl font-semibold">6. Safety</h2>
		<p>
			Electronics can be dangerous. Mains voltage, charged capacitors, CRTs, valve amplifiers,
			batteries and hot tools can cause serious injury, fire or death.
		</p>
		<ul class="list-disc space-y-2 pl-6">
			<li>Log books and advice on a09f are shared by members. They are not checked by professionals and may be wrong.</li>
			<li>You decide whether to follow them and you do so at your own risk. If in doubt, ask a qualified technician.</li>
			<li>When you share a repair that involves dangerous voltages, say so clearly.</li>
		</ul>
	</section>

	<section id="liability" class="space-y-3">
		<h2 class="text-2xl font-semibold">7. No warranty and limits of liability</h2>
		<p>
			a09f is provided "as is". We work to keep it available and your content safe, but we cannot
			promise it will always be available or free of errors. To the extent the law allows, a09f is not
			liable for losses that come from using the service or from following content posted by members.
			Nothing in these Terms limits rights you have under consumer law that cannot be limited.
		</p>
	</section>

	<section id="ending" class="space-y-3">
		<h2 class="text-2xl font-semibold">8. Ending your account</h2>
		<p>
			You can stop using a09f at any time. If you close your account, workshops you own must first be
			given to someone else or deleted. Content you contributed to the community may remain on a09f,
			as described in section 3, unless you ask us to remove it. We may suspend or close accounts
			that seriously or repeatedly break these Terms.
		</p>
	</section>

	<section id="changes" class="space-y-3">
		<h2 class="text-2xl font-semibold">9. Changes to these Terms</h2>
		<p>
			We may update these Terms. For important changes we will tell you in a09f or by email before
			they take effect. The version date at the top always shows which Terms apply.
		</p>
	</section>
</article>
