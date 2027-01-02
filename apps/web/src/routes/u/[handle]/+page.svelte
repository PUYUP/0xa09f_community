<script lang="ts">
	import EmptyState from '#lib/components/empty-state.svelte';
	import FollowButton from '#lib/components/follow-button.svelte';
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import ProfileWorkshops from '#lib/components/profile-workshops.svelte';
	import ProfileReputation from '#lib/components/profile-reputation.svelte';
	import PostGrid from '#lib/components/post-grid.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import ThemePicker from '#lib/components/theme-picker.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const p = $derived(data.profile);
	const name = $derived(p.display_name || '@' + p.handle);
	const joined = $derived(new Date(p.joined_at).toLocaleDateString('en-US', { month: 'long', year: 'numeric', timeZone: 'UTC' }));
	const origin = $derived(siteOrigin(page.url.origin));
</script>

<!-- A profile with only a @handle on it is a thin page: kept out of results
     (the sitemap leaves it out too, see services/api ListSitemapProfiles). -->
<Seo
	title={name}
	description={p.bio ? summarize(p.bio) : `${name}${p.display_name ? ` (@${p.handle})` : ''} on a09f, the logbook for people who repair and restore electronics, cars and motorcycles.`}
	path={`/u/${p.handle}`}
	type="profile"
	image={p.avatar_url}
	imageAlt={p.avatar_url ? `Profile photo of ${name}` : undefined}
	imageSquare={!!p.avatar_url}
	noindex={!(p.display_name || p.bio || p.workshops.some((w) => w.visibility === 'public'))}
	schema={[
		{
			'@type': 'ProfilePage',
			url: `${origin}/u/${p.handle}`,
			dateCreated: p.joined_at,
			mainEntity: {
				'@type': 'Person',
				'@id': `${origin}/u/${p.handle}#person`,
				name: p.display_name || `@${p.handle}`,
				alternateName: `@${p.handle}`,
				identifier: p.handle,
				url: `${origin}/u/${p.handle}`,
				...(p.avatar_url ? { image: p.avatar_url } : {}),
				...(p.bio ? { description: p.bio } : {})
			}
		},
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name, path: `/u/${p.handle}` }
		])
	]}
/>

<div class="space-y-8">
	<!-- Who they are, and beside it (above the posts on a phone) their
	     workshops; a vertical line between, as tall as the profile info. -->
	<div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_20rem] lg:gap-0">
		<div class="space-y-6 lg:border-r lg:pr-8">
			<header class="space-y-4">
				<div class="flex items-center gap-4">
					<PersonAvatar person={p} letters={2} class="size-20 text-3xl" eager />
					<div class="min-w-0 space-y-1">
						<h1 class="text-2xl font-bold sm:text-3xl">{name}</h1>
						{#if p.display_name}<p class="text-muted-foreground text-base sm:text-lg">@{p.handle}</p>{/if}
					</div>
				</div>
				{#if p.bio}
					<p class="max-w-3xl text-base whitespace-pre-line sm:text-lg">{p.bio}</p>
				{/if}
				<p class="text-muted-foreground inline-flex items-center gap-1.5 text-base">
					<Icon.Joined class="size-5" aria-hidden="true" /> Joined {joined}
				</p>
				{#if p.is_me}
					{#if p.follow.followers}<FollowButton follow={p.follow} what={{ of: 'person', key: p.handle }} {name} own />{/if}
					<!-- On phones the header's account menu is gone (the bottom bar
					     leads here): its settings and Log out are here instead. -->
					<div class="flex flex-wrap gap-2">
						<Button href="/settings/profile" variant="outline" class="h-11 flex-1 text-base sm:flex-none">
							<Icon.EditProfile data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit profile
						</Button>
						<Button href="/following" variant="outline" class="h-11 flex-1 text-base sm:flex-none">
							<Icon.Following data-icon="inline-start" class="size-5" aria-hidden="true" /> Following
						</Button>
						<Button href="/settings/notifications" variant="outline" class="h-11 flex-1 text-base sm:flex-none md:hidden">
							<Icon.EmailSettings data-icon="inline-start" class="size-5" aria-hidden="true" /> Email settings
						</Button>
					</div>
					<ThemePicker />
					<form method="POST" action="/logout" class="md:hidden">
						<Button type="submit" variant="ghost" class="text-muted-foreground h-11 w-full text-base">
							<Icon.LogOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Log out
						</Button>
					</form>
				{:else}
					{@const target = `/messages/new?to=${encodeURIComponent(p.handle)}`}
					<div class="flex flex-wrap items-center gap-3">
						<Button
							href={page.data.me ? target : `/login?next=${encodeURIComponent(target)}`}
							variant="outline"
							class="h-11 text-base"
						>
							<Icon.Messages data-icon="inline-start" class="size-5" aria-hidden="true" /> Message
						</Button>
						<FollowButton follow={p.follow} what={{ of: 'person', key: p.handle }} {name} />
					</div>
				{/if}
			</header>

			<ProfileReputation profile={p} />
		</div>

		<aside class="space-y-3 border-t pt-6 lg:border-t-0 lg:pt-0 lg:pl-8" aria-labelledby="workshops-title">
			<h2 id="workshops-title" class="flex items-center gap-2 text-lg font-semibold"><Icon.Workshop class="text-muted-foreground size-5" aria-hidden="true" />Workshops{#if p.workshops.length}<span class="text-muted-foreground text-base font-normal">{p.workshops.length}</span>{/if}</h2>
			{#if p.workshops.length === 0}
				{#if p.is_me}
					<p class="text-muted-foreground text-sm">Only workshops others may see are listed here. Yours are private, or you have none yet.</p>
					<Button href="/workshops" variant="outline" class="h-10 w-full text-base"><Icon.Workshop data-icon="inline-start" class="size-4" aria-hidden="true" /> Your workshops</Button>
				{:else}
					<p class="text-muted-foreground text-sm">No workshops to show.</p>
				{/if}
			{:else}
				<ProfileWorkshops workshops={p.workshops} />
			{/if}
		</aside>
	</div>

	{#if data.posts.posts.length || p.is_me}
		<section class="space-y-4" aria-labelledby="posts-title">
			<div class="flex items-center justify-between gap-3">
				<h2 id="posts-title" class="flex items-center gap-2 text-lg font-semibold"><Icon.Image class="text-muted-foreground size-5" aria-hidden="true" />Posts{#if data.posts.posts.length}<span class="text-muted-foreground text-base font-normal">{data.posts.total ?? data.posts.posts.length}</span>{/if}</h2>
				{#if p.is_me && data.posts.posts.length}<Button href="/p/new" variant="outline" class="h-10 text-base"><Icon.AddPhotos data-icon="inline-start" class="size-4" aria-hidden="true" /> Share photos</Button>{/if}
			</div>
			{#if data.posts.posts.length}
				<PostGrid first={data.posts} more={`/u/${p.handle}/posts`} page={`/u/${p.handle}`} />
			{:else}
				<EmptyState compact icon={Icon.AddPhotos} title="Show what is on your bench" text="Share photos of a build, a find or a repair: no item needed.">
					<Button href="/p/new" class="h-11 text-base"><Icon.AddPhotos data-icon="inline-start" class="size-5" aria-hidden="true" /> Share photos</Button>
				</EmptyState>
			{/if}
		</section>
	{/if}

</div>
