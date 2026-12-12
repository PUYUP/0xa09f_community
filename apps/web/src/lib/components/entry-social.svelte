<!--
  Under a logbook entry in a list: ❤ (likes) and 💬 comments, right there.
  "Comment" opens the entry's comments under it (read, write, reply, like)
  without leaving the list, so one can go through every entry; closed, it
  shows the comment worth showing (pinned, helped, most liked or first).
  The forms go to this page's actions (it spreads commentActions), so the
  page stays put. Without JavaScript "Comment" is a link to the entry's page.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import EntryLike from '#lib/components/entry-like.svelte';
	import CommentThread from '#lib/components/comment-thread.svelte';
	import type { LogEntry, Thread } from '#lib/server/api.js';

	let { entry: e, assetId, href, canLike }: { entry: LogEntry; assetId: number; /** the entry's page */ href: string; canLike: boolean } = $props();
	let open = $state(false);
	let thread = $state<Thread | null>(null);
	let failed = $state('');
	let count = $derived(e.comments ?? 0);
	const short = (s: string) => (s.length > 140 ? `${s.slice(0, 140).trimEnd()}…` : s);

	async function load() {
		failed = '';
		try {
			const res = await fetch(`${href}/thread`);
			const data = (await res.json()) as Thread & { message?: string };
			if (!res.ok) throw new Error(data.message ?? 'The comments did not load.');
			thread = data;
			count = data.total;
		} catch (err) {
			failed = err instanceof Error ? err.message : String(err);
		}
	}
	function toggle(ev: MouseEvent) {
		ev.preventDefault();
		open = !open;
		if (open) load();
	}
</script>

<div class="space-y-2">
	<div class="-ml-2.5 flex items-center gap-1">
		<EntryLike entry={e} {assetId} {canLike} />
		<a {href} onclick={toggle} class="hover:bg-muted inline-flex h-9 items-center gap-1.5 rounded-full px-2.5 text-sm no-underline {open ? 'text-foreground bg-muted' : 'text-muted-foreground'}" aria-expanded={open}>
			<Icon.Comment class="size-4" aria-hidden="true" />{count ? `${count} ${count === 1 ? 'comment' : 'comments'}` : 'Comment'}
		</a>
		{#if open}
			<a {href} class="text-muted-foreground hover:bg-muted ml-auto inline-flex h-9 items-center gap-1 rounded-full px-2.5 text-sm no-underline" title="The entry on its own page, to share">
				<Icon.External class="size-4" aria-hidden="true" />Open
			</a>
		{/if}
	</div>
	{#if open}
		<div class="bg-muted/20 rounded-lg border p-3 sm:p-4">
			{#if failed}
				<p class="text-destructive text-sm">{failed}</p>
			{:else if !thread}
				<p class="text-muted-foreground text-sm">Loading the comments…</p>
			{:else}
				<CommentThread {thread} {assetId} entryId={e.id} onchanged={load} title="Comments" sortable={false} />
			{/if}
		</div>
	{:else if e.top_comment}
		{@const t = e.top_comment}
		<a {href} onclick={toggle} class="bg-muted/40 hover:bg-muted/70 block rounded-md border px-3 py-2 text-sm no-underline">
			<span class="text-foreground font-semibold">{t.author?.name || (t.author ? `@${t.author.handle}` : 'Someone')}</span>
			{#if t.helped}<span class="ml-1 inline-flex items-center gap-0.5 text-xs font-medium text-green-700 dark:text-green-400"><Icon.Selected class="size-3" aria-hidden="true" />Helped</span>{:else if t.pinned}<span class="text-muted-foreground ml-1 inline-flex items-center gap-0.5 text-xs"><Icon.Pin class="size-3" aria-hidden="true" />Pinned</span>{/if}
			<span class="text-muted-foreground block break-words">{#if t.body}{short(t.body)}{:else}<Icon.Image class="mr-1 inline size-4 align-text-bottom" aria-hidden="true" />Photo{/if}</span>
		</a>
	{/if}
</div>
