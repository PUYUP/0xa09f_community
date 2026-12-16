<!--
  Phones (signed in): the main places at the bottom, in reach of a thumb,
  like the apps people know. Always shown (the header above hides while
  scrolling down). Home · Search · New entry · Workshops · Profile.
  From md up the header carries all of them instead.
-->
<script lang="ts">
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import { openNewEntry } from '#lib/new-entry.js';

	let { me }: { me: { handle: string; display_name: string; avatar_small_url?: string } } = $props();

	const path = $derived(page.url.pathname);
	const profile = $derived(`/u/${me.handle}`);
	const active = $derived({
		home: path === '/',
		search: path.startsWith('/search'),
		workshops: path.startsWith('/workshops') || path.startsWith('/w/'),
		profile: path === profile || path.startsWith('/settings')
	});
	const tab = 'flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5 pt-1.5 pb-1 text-xs no-underline';
	const colour = (on: boolean) => (on ? 'text-primary font-semibold' : 'text-muted-foreground font-medium');
</script>

<nav
	class="bg-background/95 supports-[backdrop-filter]:bg-background/85 fixed inset-x-0 bottom-0 z-40 flex h-(--bottom-nav-h) border-t pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden print:hidden"
	aria-label="Main"
>
	<a href="/" class="{tab} {colour(active.home)}" aria-current={active.home ? 'page' : undefined}>
		<Icon.Home class="size-6" aria-hidden="true" />Home
	</a>
	<a href="/search" class="{tab} {colour(active.search)}" aria-current={active.search ? 'page' : undefined}>
		<Icon.Search class="size-6" aria-hidden="true" />Search
	</a>
	<button type="button" class="{tab} text-foreground font-medium" onclick={openNewEntry} aria-keyshortcuts="N">
		<Icon.NewEntry class="size-6" aria-hidden="true" />New
	</button>
	<a href="/workshops" class="{tab} {colour(active.workshops)}" aria-current={active.workshops ? 'page' : undefined}>
		<Icon.Workshop class="size-6" aria-hidden="true" />Workshops
	</a>
	<a href={profile} class="{tab} {colour(active.profile)}" aria-current={active.profile ? 'page' : undefined}>
		<PersonAvatar
			person={{ handle: me.handle, display_name: me.display_name, avatar_url: me.avatar_small_url }}
			class="size-6 text-[0.625rem] {active.profile ? 'ring-primary ring-2 ring-offset-1 ring-offset-background' : ''}"
			eager
		/>Profile
	</a>
</nav>
