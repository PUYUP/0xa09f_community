<!--
  ❤ on a post, with how many. Signed-in readers like it (a form to the page's
  likePost action: works without JavaScript, the page stays where it is);
  others see the same button with the count, disabled.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';

	let { post, canLike, action = '' }: { post: { id: number; likes: number; liked: boolean }; canLike: boolean; /** the page whose actions handle it ('' : this page) */ action?: string } = $props();
	let liked = $derived(!!post.liked);
	let likes = $derived(post.likes ?? 0);
</script>

{#if canLike}
	<form
		method="POST"
		action={`${action}?/likePost`}
		use:enhance={() => {
			const was = liked;
			liked = !was;
			likes += was ? -1 : 1;
			return async ({ result, update }) => {
				if (result.type !== 'success') {
					liked = was;
					likes += was ? 1 : -1;
				}
				await update({ reset: false, invalidateAll: false });
			};
		}}
		class="inline-flex"
	>
		<input type="hidden" name="post_id" value={post.id} />
		<input type="hidden" name="on" value={liked ? '0' : '1'} />
		<button type="submit" class="hover:bg-muted text-muted-foreground inline-flex h-10 items-center gap-1.5 rounded-full px-3 text-sm font-medium {liked ? 'text-rose-600' : ''}" aria-pressed={liked} aria-label={`${liked ? 'Unlike' : 'Like'} this post${likes ? `, ${likes} likes` : ''}`}>
			<Icon.Heart class="size-5 {liked ? 'fill-current' : ''}" aria-hidden="true" />{likes ? likes : 'Like'}
		</button>
	</form>
{:else}
	<!-- Signed out: the same button with its count, disabled (logging in likes it). -->
	<button type="button" disabled class="text-muted-foreground inline-flex h-10 cursor-not-allowed items-center gap-1.5 rounded-full px-3 text-sm font-medium opacity-60" title="Log in to like it" aria-label={`Log in to like this post${likes ? `, ${likes} likes` : ''}`}>
		<Icon.Heart class="size-5" aria-hidden="true" /><span class="tabular-nums">{likes ? likes : 'Like'}</span>
	</button>
{/if}
