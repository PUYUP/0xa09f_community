<!--
  A post: who shared it and where (their profile, or a workshop), its photos
  (swipe, tap to open large), ❤, the caption (#tags and links work) and its
  comments. Its author edits the caption or deletes it; the workshop's admins
  may delete it too; others report it. Every removal asks first.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import PostPhotos from '#lib/components/post-photos.svelte';
	import PostLike from '#lib/components/post-like.svelte';
	import RichText from '#lib/components/rich-text.svelte';
	import CommentThread from '#lib/components/comment-thread.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { timeAgo } from '#lib/format.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const p = $derived(data.post);
	const me = $derived(page.data.me);
	const who = $derived(p.author.name || p.author.handle);
	const origin = $derived(siteOrigin(page.url.origin));
	const path = $derived(`/p/${p.id}`);
	const title = $derived(p.caption ? summarize(p.caption, 60) : `Photos by ${who}`);
	const description = $derived(p.caption ? summarize(p.caption) : `${p.photos.length} photo${p.photos.length === 1 ? '' : 's'} shared by ${who}${p.workshop ? ` in ${p.workshop.name}` : ''}.`);
	const postError = $derived((form as { postError?: string } | null)?.postError ?? '');

	let editing = $state(false);
	let deleting = $state(false);
	let reporting = $state(false);
	let saving = $state(false);
	const done = () => {
		saving = true;
		return async ({ update, result }: { update: (o?: { reset?: boolean }) => Promise<void>; result: { type: string } }) => {
			saving = false;
			if (result.type === 'success') {
				editing = false;
				reporting = false;
			}
			await update({ reset: false });
		};
	};
</script>

<Seo
	{title}
	{description}
	{path}
	image={p.photos[0]?.url}
	imageAlt={p.photos[0]?.caption || undefined}
	noindex={!!p.workshop}
	schema={[
		{
			'@type': 'SocialMediaPosting',
			headline: title,
			articleBody: p.caption || undefined,
			datePublished: p.created_at,
			dateModified: p.edited_at ?? p.created_at,
			url: `${origin}${path}`,
			image: p.photos.map((x) => x.url),
			author: { '@type': 'Person', name: who, url: `${origin}/u/${p.author.handle}` },
			interactionStatistic: [
				{ '@type': 'InteractionCounter', interactionType: 'https://schema.org/LikeAction', userInteractionCount: p.likes },
				{ '@type': 'InteractionCounter', interactionType: 'https://schema.org/CommentAction', userInteractionCount: p.comments }
			]
		},
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: who, path: `/u/${p.author.handle}` },
			{ name: title, path }
		])
	]}
/>

<article class="mx-auto max-w-2xl space-y-4">
	<header class="flex items-start gap-3">
		<div class="min-w-0 flex-1">
			<p class="text-base">
				<a href={`/u/${p.author.handle}`} class="text-foreground font-semibold">{who}</a>
				{#if p.workshop}<span class="text-muted-foreground"> in </span><a href={`/w/${p.workshop.slug}`} class="font-medium">{p.workshop.name}</a>{/if}
			</p>
			<p class="text-muted-foreground text-sm">
				<time datetime={p.created_at}>{timeAgo(p.created_at)}</time>{#if p.edited_at}<span> · edited</span>{/if}
				{#if !p.workshop}<span> · on their profile</span>{/if}
			</p>
		</div>
		{#if p.can_edit || p.can_delete || me}
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<button {...props} type="button" class="text-muted-foreground hover:bg-muted grid size-10 place-items-center rounded-full" aria-label="More for this post"><Icon.More class="size-5" aria-hidden="true" /></button>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end" class="min-w-52">
					{#if p.can_edit}
						<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => (editing = true)}><Icon.Edit class="size-5" aria-hidden="true" />Edit caption</DropdownMenu.Item>
					{/if}
					{#if me && !p.can_edit}
						<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => (reporting = true)}><Icon.Flag class="size-5" aria-hidden="true" />Report</DropdownMenu.Item>
					{/if}
					{#if p.can_delete}
						<DropdownMenu.Separator />
						<DropdownMenu.Item class="text-destructive py-2.5 text-base" onSelect={() => (deleting = true)}><Icon.Delete class="size-5" aria-hidden="true" />Delete post</DropdownMenu.Item>
					{/if}
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{/if}
	</header>

	<PostPhotos photos={p.photos} label={title} eager />

	<div class="flex items-center gap-1">
		<PostLike post={p} canLike={!!me} />
		<a href="#comments" class="text-muted-foreground hover:bg-muted inline-flex h-10 items-center gap-1.5 rounded-full px-3 text-sm font-medium no-underline">
			<Icon.Comment class="size-5" aria-hidden="true" />{p.comments || 'Comment'}
		</a>
	</div>

	{#if postError && !editing && !reporting}<Alert variant="destructive"><AlertDescription>{postError}</AlertDescription></Alert>{/if}

	{#if editing}
		<form method="POST" action="?/editPost" use:enhance={done} class="space-y-2">
			<Label for="caption" class="text-base" optional>Caption</Label>
			<Textarea id="caption" name="caption" rows={4} maxlength={2200} value={(form as { caption?: string } | null)?.caption ?? p.caption} class="text-base" />
			{#if postError}<p class="text-destructive text-sm" role="alert">{postError}</p>{/if}
			<div class="flex gap-2">
				<Button type="submit" class="h-10 text-base" disabled={saving}><Icon.Save data-icon="inline-start" class="size-4" aria-hidden="true" /> {saving ? 'Saving…' : 'Save'}</Button>
				<Button type="button" variant="ghost" class="h-10 text-base" onclick={() => (editing = false)}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
			</div>
		</form>
	{:else if p.caption}
		<div class="text-base leading-relaxed break-words"><RichText text={p.caption} /></div>
	{/if}

	<div id="comments" class="scroll-mt-20 border-t pt-4">
		<CommentThread thread={p.thread} assetId={0} postId={p.id} {form} title="Comments" placeholder="Say something about it, ask how it was done…" />
	</div>
</article>

<AlertDialog.Root bind:open={deleting}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>Delete this post?</AlertDialog.Title>
			<AlertDialog.Description>Its photos and comments go too. This cannot be undone.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-10 text-base"><Icon.Cancel class="size-4" aria-hidden="true" /> Keep it</AlertDialog.Cancel>
			<form method="POST" action="?/deletePost" use:enhance={done}>
				<Button type="submit" variant="destructive" class="h-10 w-full text-base" disabled={saving}><Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> {saving ? 'Deleting…' : 'Delete'}</Button>
			</form>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<Dialog.Root bind:open={reporting}>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>Report this post</Dialog.Title>
			<Dialog.Description>The a09f team reads every report. The author is not told who sent it.</Dialog.Description>
		</Dialog.Header>
		<form method="POST" action="?/reportPost" use:enhance={done} class="space-y-3">
			<Label for="reason" class="text-base" optional>What is wrong with it?</Label>
			<Textarea id="reason" name="reason" rows={3} maxlength={500} placeholder="Spam, someone else's photos, unsafe advice…" class="text-base" />
			<Dialog.Footer>
				<Button type="button" variant="ghost" class="h-10 text-base" onclick={() => (reporting = false)}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
				<Button type="submit" class="h-10 text-base" disabled={saving}><Icon.Flag data-icon="inline-start" class="size-4" aria-hidden="true" /> {saving ? 'Sending…' : 'Send report'}</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
