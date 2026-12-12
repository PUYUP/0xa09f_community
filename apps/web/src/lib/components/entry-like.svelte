<!--
  ❤ on a logbook entry, with how many. Signed-in readers who can see it like
  it (a form to this page's likeEntry action: works without JavaScript, and
  the page stays where it is); others see the count.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import type { LogEntry } from '#lib/server/api.js';

	let { entry: e, assetId, canLike }: { entry: Pick<LogEntry, 'id' | 'likes' | 'liked'>; assetId: number; canLike: boolean } = $props();
	// Shown at once (entries loaded by "Show older" are not reloaded with the page).
	let liked = $derived(!!e.liked);
	let likes = $derived(e.likes ?? 0);
</script>

{#if canLike}
	<form
		method="POST"
		action="?/likeEntry"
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
		<input type="hidden" name="asset_id" value={assetId} />
		<input type="hidden" name="entry_id" value={e.id} />
		<input type="hidden" name="on" value={liked ? '0' : '1'} />
		<button type="submit" class="hover:bg-muted text-muted-foreground inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm {liked ? 'text-rose-600' : ''}" aria-pressed={liked} aria-label={`${liked ? 'Unlike' : 'Like'} this entry${likes ? `, ${likes} likes` : ''}`}>
			<Icon.Heart class="size-4 {liked ? 'fill-current' : ''}" aria-hidden="true" />{#if likes}<span class="tabular-nums">{likes}</span>{/if}
		</button>
	</form>
{:else if likes}
	<span class="text-muted-foreground inline-flex h-9 items-center gap-1.5 px-2.5 text-sm" aria-label={`${likes} likes`}><Icon.Heart class="size-4" aria-hidden="true" /><span class="tabular-nums">{likes}</span></span>
{/if}
