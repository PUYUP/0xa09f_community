<!--
  How many, or how much: [−] value [+], with its unit beside it. Typing takes
  decimals (3.5) for units that have them; − and + go by whole ones.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { isWhole, numberBox, stepped, unitLabel } from '#lib/units.js';

	let {
		value = $bindable(1),
		unit = 'pcs',
		name = undefined,
		id = undefined,
		label,
		of = '',
		max = 10_000,
		size = 'sm'
	}: {
		value: number;
		unit?: string;
		/** the form field's name */
		name?: string;
		id?: string;
		/** what the box is, for screen readers (when no <Label> points at it) */
		label?: string;
		/** what is counted, for the buttons: "One more ECC83" */
		of?: string;
		max?: number;
		size?: 'sm' | 'lg';
	} = $props();

	const box = $derived(numberBox(unit));
	const button = $derived(`hover:bg-muted grid shrink-0 place-items-center rounded-full disabled:opacity-40 ${size === 'lg' ? 'size-9' : 'size-8'}`);
</script>

<div class="flex items-center gap-2">
	<div class="border-input flex w-fit shrink-0 items-center rounded-full border px-1 {size === 'lg' ? 'h-11' : 'h-10'}">
		<button type="button" class={button} aria-label={`One fewer ${of}`.trim()} disabled={!(value > box.min)} onclick={() => (value = stepped(value, -1, unit, max))}>
			<Icon.StockOut class="size-4" aria-hidden="true" />
		</button>
		<input
			{id}
			{name}
			type="number"
			inputmode={box.inputmode}
			min={box.min}
			step={box.step}
			{max}
			required
			bind:value
			aria-label={label}
			class="[appearance:textfield] rounded bg-transparent text-center text-base font-semibold tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-ring [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none {isWhole(unit) ? 'w-10' : 'w-16'}"
		/>
		<button type="button" class={button} aria-label={`One more ${of}`.trim()} disabled={value >= max} onclick={() => (value = stepped(value, 1, unit, max))}>
			<Icon.Create class="size-4" aria-hidden="true" />
		</button>
	</div>
	{#if unit && unit !== 'pcs'}<span class="text-muted-foreground text-sm">{unitLabel(unit)}</span>{/if}
</div>
