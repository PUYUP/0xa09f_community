<!--
  Where a repair (or build) is now, in one line beside the item's badges
  (no box of its own): the step, since when, and how far along as small
  segments (one per step, filled up to this one):
    ● In repair  since Dec 6, 2026  ▰▰▰▰▱▱
  Still going: a soft pulsing dot (amber while awaiting parts). Finished
  (done, working): green, with a check; a repair that ended otherwise, or
  without saying how, says that instead and is not green. The steps themselves stay out of
  the way; their count and this one's place are in the segments.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { NOT_RECORDED, outcomeOf } from '#lib/outcomes.js';

	let {
		steps,
		status,
		since,
		title = 'Status',
		outcome: how,
		repair = false
	}: {
		steps: { value: string; label: string }[];
		status: string;
		/** when it got to this step (its logbook entry) */
		since?: string;
		/** "Repair status" or "Build status", for screen readers */
		title?: string;
		/** how the repair ended */
		outcome?: string;
		/** it is a repair: done alone does not mean fixed */
		repair?: boolean;
	} = $props();

	const at = $derived(steps.findIndex((s) => s.value === status));
	const ended = $derived(repair && status === 'done');
	const outcome = $derived(ended ? outcomeOf(how) : undefined);
	const label = $derived(ended ? (outcome?.label ?? `${steps[at]?.label ?? status} · ${NOT_RECORDED.toLowerCase()}`) : (steps[at]?.label ?? status));
	const finished = $derived(status === 'working' || outcome?.value === 'fixed' || (status === 'done' && !repair));
	const waiting = $derived(status === 'waiting_parts');
	const date = (iso: string) => new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC' });
	const tone = $derived(finished ? 'text-green-800 dark:text-green-300' : waiting ? 'text-amber-800 dark:text-amber-300' : 'text-foreground');
	const fill = $derived(finished ? 'bg-green-600' : ended ? (outcome?.dot ?? 'bg-zinc-400') : waiting ? 'bg-amber-500' : 'bg-primary');
</script>

<span class="inline-flex max-w-full flex-wrap items-center gap-x-2 gap-y-1 text-sm {tone}">
	{#if finished}
		<Icon.Selected class="size-4 shrink-0 text-green-700 dark:text-green-400" aria-hidden="true" />
	{:else if ended}
		<span class="size-2.5 shrink-0 rounded-full {fill}" aria-hidden="true"></span>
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
