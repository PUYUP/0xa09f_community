<!--
  Under a logbook entry in a list: ❤ (likes), 💬 how many comments (to the
  entry's page, where they are read and written) and the comment worth
  showing (pinned, helped, most liked or first), shortened.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import EntryLike from '#lib/components/entry-like.svelte';
	import type { LogEntry } from '#lib/server/api.js';

	let { entry: e, assetId, href, canLike }: { entry: LogEntry; assetId: number; /** the entry's page */ href: string; canLike: boolean } = $props();
	const n = $derived(e.comments ?? 0);
	const short = (s: string) => (s.length > 140 ? `${s.slice(0, 140).trimEnd()}…` : s);
</script>

<div class="space-y-1.5">
	<div class="-ml-2.5 flex items-center gap-1">
		<EntryLike entry={e} {assetId} {canLike} action={href} />
		<a {href} class="hover:bg-muted text-muted-foreground inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm no-underline">
			<Icon.Comment class="size-4" aria-hidden="true" />{n ? `${n} ${n === 1 ? 'comment' : 'comments'}` : 'Comment'}
		</a>
	</div>
	{#if e.top_comment}
		{@const t = e.top_comment}
		<a href={`${href}#comment-${t.id}`} class="bg-muted/40 hover:bg-muted/70 block rounded-md border px-3 py-2 text-sm no-underline">
			<span class="text-foreground font-semibold">{t.author?.name || (t.author ? `@${t.author.handle}` : 'Someone')}</span>
			{#if t.helped}<span class="ml-1 inline-flex items-center gap-0.5 text-xs font-medium text-green-700 dark:text-green-400"><Icon.Selected class="size-3" aria-hidden="true" />Helped</span>{:else if t.pinned}<span class="text-muted-foreground ml-1 inline-flex items-center gap-0.5 text-xs"><Icon.Pin class="size-3" aria-hidden="true" />Pinned</span>{/if}
			<span class="text-muted-foreground block break-words">{short(t.body)}</span>
		</a>
	{/if}
</div>
