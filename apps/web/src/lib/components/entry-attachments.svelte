<!--
  Attachments on a logbook entry: PDFs, text/log files, archives, etc.
  Each opens in a new tab (or downloads for binary files) with its size.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import type { LogAttachment } from '#lib/server/api.js';

	let { attachments = [] }: { attachments?: LogAttachment[] } = $props();

	function formatSize(bytes: number): string {
		if (bytes < 1024) return `${bytes} B`;
		if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
		return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
	}
</script>

{#if attachments.length}
	<ul class="mt-2 max-w-md divide-y rounded-md border bg-muted/30" aria-label="Attachments">
		{#each attachments as a (a.id)}
			<li class="flex items-center gap-2.5 px-3 py-2 text-sm">
				<Icon.Attachment class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />
				<a href={a.url} target="_blank" rel="noopener noreferrer nofollow" class="relative min-w-0 flex-1 truncate underline">
					{a.name}<Icon.External class="ml-1 inline size-3 align-baseline" aria-hidden="true" /><span class="sr-only">(opens in a new tab)</span>
				</a>
				<span class="text-muted-foreground shrink-0 text-xs tabular-nums">{formatSize(a.size)}</span>
			</li>
		{/each}
	</ul>
{/if}
