<!--
  A post in a list (the Feed, a tag's page): its photos (swipe, tap to open
  large), ❤, its comments and the caption (a few lines, #tags work). The
  post's own page has the conversation.
-->
<script lang="ts">
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import PostPhotos from '#lib/components/post-photos.svelte';
	import PostLike from '#lib/components/post-like.svelte';
	import RichText from '#lib/components/rich-text.svelte';
	import type { PostCard } from '#lib/server/api.js';

	let { post: p, label }: { post: PostCard; label: string } = $props();
	const href = $derived(`/p/${p.id}`);
</script>

<div class="max-w-xl space-y-2">
	<PostPhotos photos={p.photos} {label} />
	<div class="flex items-center gap-1">
		<PostLike post={p} canLike={!!page.data.me} />
		<a href={`${href}#comments`} class="text-muted-foreground hover:bg-muted inline-flex h-10 items-center gap-1.5 rounded-full px-3 text-sm font-medium no-underline">
			<Icon.Comment class="size-5" aria-hidden="true" />{p.comments || 'Comment'}
		</a>
		<a href={href} class="text-muted-foreground hover:bg-muted ml-auto inline-flex h-10 items-center gap-1.5 rounded-full px-3 text-sm font-medium no-underline">
			Open<Icon.Continue class="size-4" aria-hidden="true" />
		</a>
	</div>
	{#if p.caption}<div class="line-clamp-4 text-base leading-snug break-words"><RichText text={p.caption} /></div>{/if}
</div>
