<!--
  The marks for a vehicle's drawing, above the picture: choose one, then tap
  a spot, or draw along a seam or around an area. Tools puts them down: the
  editor's own tools again (pen, text, pick and move). Each chip has the letter the mark gets, and how
  many there are. On a phone the row scrolls sideways.
-->
<script lang="ts">
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Icon from '#lib/icons.js';
	import { BODY_MARKS } from '#lib/vehicle/marks.js';
	import type { Armed } from '#lib/vehicle/marking.js';

	let {
		armed,
		kinds,
		note = $bindable(''),
		onarm,
		onundo
	}: {
		armed: Armed;
		/** the marks on the drawing, one each */
		kinds: string[];
		note?: string;
		onarm: (what: Armed) => void;
		onundo: () => void;
	} = $props();

	let box: HTMLInputElement | undefined = $state();
	/** A note was to be placed without words. */
	export const askNote = () => box?.focus();

	const chip = 'inline-flex h-11 shrink-0 items-center gap-2 border px-3 text-base whitespace-nowrap aria-pressed:border-primary aria-pressed:bg-primary/10 aria-pressed:font-medium focus-visible:ring-ring/50 outline-none focus-visible:ring-[3px]';
	const count = (k: string) => kinds.filter((x) => x === k).length;
</script>

<div class="bg-background border-b">
	<div class="flex [scrollbar-width:none] gap-2 overflow-x-auto px-3 py-2" role="group" aria-label="What to mark">
		<button type="button" class={chip} aria-pressed={armed === ''} onclick={() => onarm('')}><Icon.Draw class="size-5" aria-hidden="true" /> Tools</button>
		{#each BODY_MARKS as m (m.value)}
			{@const n = count(m.value)}
			<button type="button" class={chip} aria-pressed={armed === m.value} onclick={() => onarm(m.value)}>
				<span class="grid size-6 place-items-center rounded-full font-mono text-sm font-semibold text-white" style:background={m.color} aria-hidden="true">{m.letter}</span>
				{m.label}{#if n}<span class="text-muted-foreground font-mono text-sm tabular-nums">{n}</span>{/if}
			</button>
		{/each}
		<button type="button" class={chip} aria-pressed={armed === 'note'} onclick={() => onarm('note')}><Icon.Note class="size-5" aria-hidden="true" /> Note</button>
	</div>
	{#if armed}
		<div class="flex items-start gap-3 px-3 pb-2">
			{#if armed === 'note'}
				<div class="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
					<label for="mark-note" class="sr-only">What the note says</label>
					<input
						bind:this={box}
						id="mark-note"
						bind:value={note}
						maxlength={60}
						autocomplete="off"
						enterkeyhint="done"
						placeholder="310 µm, seam opened up…"
						class="border-input bg-background focus-visible:ring-ring/50 h-11 w-64 max-w-full border px-3 text-base outline-none focus-visible:ring-[3px]"
						onfocus={(e) => e.currentTarget.select()}
						onkeydown={(e) => e.key === 'Enter' && (e.preventDefault(), e.currentTarget.blur())}
					/>
					<p class="text-muted-foreground text-sm">Write it, then tap where it goes.</p>
				</div>
			{:else}
				<p class="text-muted-foreground min-w-0 flex-1 self-center text-sm">Tap a spot, or draw along or around it. <span class="pointer-coarse:hidden">Scroll to move the picture.</span><span class="hidden pointer-coarse:inline">Two fingers move the picture.</span></p>
			{/if}
			<Button type="button" variant="outline" class="h-11 shrink-0 px-3 text-base" onclick={onundo}><Icon.Undo data-icon="inline-start" class="size-4" aria-hidden="true" /> Undo</Button>
		</div>
	{/if}
</div>
