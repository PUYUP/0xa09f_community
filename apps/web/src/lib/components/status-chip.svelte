<!--
  Where a repair (or build) is now, in one chip: the step, since when, and
  how far along as small segments (one per step, filled up to this one):
    ( ● In repair · since Dec 6, 2026   ▰▰▰▰▱▱ )
  Still going: a soft pulsing dot (amber while awaiting parts). Finished
  (done, working): green, with a check. The steps themselves stay out of
  the way; their count and this one's place are in the segments.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';

	let {
		steps,
		status,
		since,
		title = 'Status'
	}: {
		steps: { value: string; label: string }[];
		status: string;
		/** when it got to this step (its logbook entry) */
		since?: string;
		/** "Repair status" or "Build status", for screen readers */
		title?: string;
	} = $props();

	const at = $derived(steps.findIndex((s) => s.value === status));
	const label = $derived(steps[at]?.label ?? status);
	const finished = $derived(status === 'done' || status === 'working');
	const waiting = $derived(status === 'waiting_parts');
	const date = (iso: string) => new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC' });
	const tone = $derived(
		finished
			? 'border-green-600/40 bg-green-600/10 text-green-900 dark:text-green-200'
			: waiting
				? 'border-amber-500/50 bg-amber-500/10 text-amber-900 dark:text-amber-200'
				: 'border-primary/30 bg-primary/10 text-foreground'
	);
	const fill = $derived(finished ? 'bg-green-600' : waiting ? 'bg-amber-500' : 'bg-primary');
</script>

<span class="inline-flex max-w-full flex-wrap items-center gap-x-2 gap-y-1 rounded-full border px-3 py-1 text-sm {tone}">
	{#if finished}
		<Icon.Selected class="size-4 shrink-0 text-green-700 dark:text-green-400" aria-hidden="true" />
	{:else}
		<span class="relative flex size-2.5 shrink-0" aria-hidden="true">
			<span class="absolute inline-flex size-full animate-ping rounded-full opacity-50 {fill}"></span>
			<span class="relative inline-flex size-2.5 rounded-full {fill}"></span>
		</span>
	{/if}
	<span class="font-semibold"><span class="sr-only">{title}: </span>{label}</span>
	{#if since}<span class="text-muted-foreground">since {date(since)}</span>{/if}
	{#if at >= 0}
		<span class="flex items-center gap-0.5" role="img" aria-label={`Step ${at + 1} of ${steps.length}`} title={`Step ${at + 1} of ${steps.length}: ${steps.map((s) => s.label).join(' → ')}`}>
			{#each steps as s, i (s.value)}
				<span class="h-1.5 w-2.5 rounded-full {i <= at ? fill : 'bg-foreground/15'}"></span>
			{/each}
		</span>
	{/if}
</span>
