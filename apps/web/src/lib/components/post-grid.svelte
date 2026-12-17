<!--
  Someone's posts as a grid of squares (their covers), newest first; several
  photos show a stack mark. "Show more" adds the next ones in place (a link
  to them without JavaScript).
-->
<script lang="ts">
	import { thumbSrcset } from '#lib/photo-sizes.js';
	import * as Icon from '#lib/icons.js';
	import ShowOlder from '#lib/components/show-older.svelte';
	import type { PostTile, PostTiles } from '#lib/server/api.js';

	let {
		first,
		more,
		page
	}: {
		first: PostTiles;
		/** where the next page comes from as JSON (gets ?before=) */
		more: string;
		/** the page itself, for the link without JavaScript (gets ?before=): a page, not JSON, for anyone following the link, search engines too */
		page: string;
	} = $props();

	let older = $state<PostTile[]>([]);
	let next = $state<{ hasMore: boolean; before?: number } | null>(null);
	let loading = $state(false);
	let error = $state('');
	$effect(() => {
		void first;
		older = [];
		next = null;
	});
	const posts = $derived.by(() => {
		const seen = new Set(first.posts.map((p) => p.id));
		return [...first.posts, ...older.filter((p) => !seen.has(p.id))];
	});
	const hasMore = $derived(next ? next.hasMore : first.has_more);
	const before = $derived(next ? next.before : first.before);

	async function loadMore(e: MouseEvent) {
		if (!before) return;
		e.preventDefault();
		loading = true;
		error = '';
		try {
			const res = await fetch(`${more}?before=${before}`);
			const p = (await res.json()) as PostTiles & { message?: string };
			if (!res.ok) throw new Error(p.message ?? 'Could not load more.');
			older = [...older, ...p.posts];
			next = { hasMore: p.has_more, before: p.before };
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			loading = false;
		}
	}
</script>

<ul class="grid grid-cols-3 gap-1 sm:gap-2">
	{#each posts as p (p.id)}
		<li>
			<a href={`/p/${p.id}`} class="group bg-muted relative block aspect-square overflow-hidden rounded-md no-underline" aria-label={`${p.caption || 'Photos'}${p.photos > 1 ? ` (${p.photos} photos)` : ''}`}>
				{#if p.cover_thumb_url}<img src={p.cover_thumb_url} srcset={thumbSrcset(p.cover_thumb_url)} sizes="auto, (min-width: 1024px) 20rem, 33vw" alt="" loading="lazy" class="size-full object-cover transition-transform duration-300 group-hover:scale-105" />{/if}
				{#if p.photos > 1}<Icon.Image class="absolute top-1.5 right-1.5 size-5 text-white drop-shadow" aria-hidden="true" />{/if}
				<span class="absolute inset-0 hidden items-center justify-center gap-4 bg-black/45 text-sm font-semibold text-white group-hover:flex" aria-hidden="true">
					<span class="inline-flex items-center gap-1"><Icon.Heart class="size-4 fill-current" />{p.likes}</span>
					<span class="inline-flex items-center gap-1"><Icon.Comment class="size-4 fill-current" />{p.comments}</span>
				</span>
			</a>
		</li>
	{/each}
</ul>
{#if hasMore && before}
	<div class="mt-3"><ShowOlder href={`${page}?before=${before}`} label="Show more posts" {loading} {error} onclick={loadMore} /></div>
{/if}
