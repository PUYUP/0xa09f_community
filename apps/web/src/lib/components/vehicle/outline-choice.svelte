<!--
  A new drawing of a vehicle starts from its outline (to mark rust, filler
  and damage on), or from an empty page (a sketch, a wiring diagram).
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { outlineIcon, OUTLINES, type OutlineKind } from '#lib/vehicle/body-map.js';

	let { type = '', onpick }: { /** a car or a motorcycle: only its own outline is offered */ type?: string; onpick: (outline?: OutlineKind) => void } = $props();

	const fitting = $derived(OUTLINES.some((o) => o.value === type) ? OUTLINES.filter((o) => o.value === type) : OUTLINES);
	const choice = 'bg-card hover:border-primary focus-visible:ring-ring/50 flex w-full items-center gap-4 border p-4 text-left outline-none focus-visible:ring-[3px]';
</script>

<div class="mx-auto flex max-w-xl flex-col gap-3 p-4 pt-8 sm:pt-16">
	<h3 class="text-xl font-semibold">What do you start from?</h3>
	{#each fitting as o (o.value)}
		<button type="button" class={choice} onclick={() => onpick(o.value)}>
			<svg viewBox={o.value === 'car' ? '0 0 402 118' : '24 36 348 194'} class="text-foreground h-20 w-32 shrink-0 sm:w-44" fill="none" stroke="currentColor" stroke-width="3" aria-hidden="true"><path d={outlineIcon(o.value)} /></svg>
			<span class="min-w-0">
				<span class="block text-base font-medium">{o.label}</span>
				<span class="text-muted-foreground block text-sm">{o.value === 'car' ? 'Every side, the top, the floor and frame' : 'Both sides, the frame and the tank'}. Mark rust, filler, dents and welds on it.</span>
			</span>
		</button>
	{/each}
	<button type="button" class={choice} onclick={() => onpick()}>
		<span class="grid h-20 w-32 shrink-0 place-items-center sm:w-44"><Icon.Draw class="size-10" strokeWidth={1.25} aria-hidden="true" /></span>
		<span class="min-w-0">
			<span class="block text-base font-medium">An empty page</span>
			<span class="text-muted-foreground block text-sm">A sketch, a wiring diagram, where to measure.</span>
		</span>
	</button>
</div>
