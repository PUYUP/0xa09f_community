<!--
  Which job of the item a logbook entry was for (a link to that job's entries
  when `href` is given), whether it finished it, and the time it took.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { hoursText } from '#lib/jobs.js';
	import type { LogEntry } from '#lib/server/api.js';

	let { entry: e, href = '' }: { entry: Pick<LogEntry, 'job' | 'finished_job' | 'minutes'>; href?: string } = $props();
</script>

{#if e.job}
	<span class="inline-flex max-w-full items-center gap-1 text-sm {e.finished_job ? 'font-medium text-green-800 dark:text-green-300' : 'text-muted-foreground'}">
		{#if e.finished_job}<Icon.Selected class="size-4 shrink-0" aria-hidden="true" />{:else}<Icon.Jobs class="size-4 shrink-0" aria-hidden="true" />{/if}
		<span class="min-w-0 break-words"><span class="sr-only">Job: </span>{#if href}<a {href} class="underline">{e.job.name}</a>{:else}{e.job.name}{/if}{e.finished_job ? ' finished' : ''}</span>
	</span>
{/if}
{#if e.minutes}<span class="text-muted-foreground inline-flex items-center gap-1 text-sm tabular-nums"><Icon.Clock class="size-4 shrink-0" aria-hidden="true" /><span class="sr-only">Time spent: </span>{hoursText(e.minutes)}</span>{/if}
