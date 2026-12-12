<!--
  ❤ on a logbook entry, with how many. Signed-in readers who can see it like
  it (a form: works without JavaScript); others see the count. `action`: the
  page whose likeEntry action takes it ('' : this page).
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import type { LogEntry } from '#lib/server/api.js';

	let { entry: e, assetId, canLike, action = '' }: { entry: Pick<LogEntry, 'id' | 'likes' | 'liked'>; assetId: number; canLike: boolean; action?: string } = $props();
	const likes = $derived(e.likes ?? 0);
</script>

{#if canLike}
	<form method="POST" action={`${action}?/likeEntry`} use:enhance={() => async ({ update }) => update({ reset: false })} class="inline-flex">
		<input type="hidden" name="asset_id" value={assetId} />
		<input type="hidden" name="entry_id" value={e.id} />
		<input type="hidden" name="on" value={e.liked ? '0' : '1'} />
		<button type="submit" class="hover:bg-muted text-muted-foreground inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm {e.liked ? 'text-rose-600' : ''}" aria-pressed={!!e.liked} aria-label={`${e.liked ? 'Unlike' : 'Like'} this entry${likes ? `, ${likes} likes` : ''}`}>
			<Icon.Heart class="size-4 {e.liked ? 'fill-current' : ''}" aria-hidden="true" />{#if likes}<span class="tabular-nums">{likes}</span>{/if}
		</button>
	</form>
{:else if likes}
	<span class="text-muted-foreground inline-flex h-9 items-center gap-1.5 px-2.5 text-sm" aria-label={`${likes} likes`}><Icon.Heart class="size-4" aria-hidden="true" /><span class="tabular-nums">{likes}</span></span>
{/if}
