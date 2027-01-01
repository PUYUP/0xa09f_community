<!--
  What was taken out and fitted, a line per place: how many of what went in
  (a link to the part, for the workshop's people), where, and what came out.
  For a logbook entry, and with `entryHref` for an item's whole list, where
  each line also leads to its entry.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { countText, originLabel } from '#lib/units.js';
	import type { FittedPart, LogPart } from '#lib/server/api.js';

	let {
		parts,
		partHref,
		entryHref
	}: {
		parts: (LogPart | FittedPart)[];
		/** a part's page (members: the lines say which part of the stock it was) */
		partHref: (id: number) => string;
		entryHref?: (entry: number) => string;
	} = $props();

	const day = (iso: string) => new Date(iso).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' });
</script>

<ul class={entryHref ? 'divide-y rounded-lg border' : 'mt-1 space-y-1.5 text-sm'}>
	{#each parts as p (p.id)}
		<li class="flex items-baseline gap-2 {entryHref ? 'p-3 text-base' : ''}">
			<span class="min-w-9 shrink-0 text-right font-semibold whitespace-nowrap tabular-nums">{p.part_name ? countText(p.quantity, p.unit) : '−'}</span>
			<div class="min-w-0 flex-1">
				<p class="break-words">
					{#if !p.part_name}<span class="text-muted-foreground">Taken out:</span> {p.removed}
					{:else if p.part_id}<a href={partHref(p.part_id)} class="underline">{p.part_name}</a>{:else}{p.part_name}{/if}{#if p.part_number}{' '}<span class="text-muted-foreground font-mono text-[0.9em]">{p.part_number}</span>{/if}
				</p>
				{#if p.place || (p.part_name && p.removed) || p.origin}
					<p class="text-muted-foreground flex flex-wrap gap-x-3 text-sm break-words">
						{#if p.place}<span class="inline-flex min-w-0 items-baseline gap-1"><Icon.Address class="size-3.5 shrink-0 translate-y-0.5" aria-hidden="true" /><span class="sr-only">Where:</span>{p.place}</span>{/if}
						{#if p.part_name && p.removed}<span class="min-w-0">Taken out: {p.removed}</span>{/if}
						{#if p.origin}<span>{originLabel(p.origin)}</span>{/if}
					</p>
				{/if}
			</div>
			{#if entryHref && 'entry_id' in p}
				<a href={entryHref(p.entry_id)} class="text-muted-foreground shrink-0 text-sm whitespace-nowrap underline" aria-label={`The logbook entry of ${day(p.worked_at)}`}>{day(p.worked_at)}</a>
			{/if}
		</li>
	{/each}
</ul>
