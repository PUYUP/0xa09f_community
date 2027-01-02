<!--
  What the odometer showed, and whether it counts kilometers or miles.
  Editing the vehicle itself asks only the unit. `last` is the latest reading
  in the logbook: one that does not fit it gets a hint, nothing is refused.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { DISTANCE_UNITS, odometerHint, parseOdometer, type Distance } from '#lib/vehicle/types.js';

	let {
		id,
		value = $bindable(''),
		unit = $bindable('km'),
		unitName = 'odometer_unit',
		onlyUnit = false,
		last,
		day = ''
	}: {
		/** tells its fields apart on a page with several entries */
		id: string;
		value?: string;
		unit?: string;
		/** the name the unit is sent under */
		unitName?: string;
		onlyUnit?: boolean;
		last?: Distance & { on: string };
		/** the day of the work (YYYY-MM-DD; '' today) */
		day?: string;
	} = $props();
	const typed = $derived(parseOdometer(value));
	const hint = $derived(Number.isNaN(typed) ? 'A whole number, as it shows: 82400.' : odometerHint(typed, unit, day, last));
</script>

<div class="space-y-1.5">
	<Label for={onlyUnit ? `odometer-unit-${id}` : `odometer-${id}`} class="gap-1.5 text-base" optional={!onlyUnit}>{onlyUnit ? 'Its odometer counts' : 'Odometer'}</Label>
	<div class="flex max-w-sm items-center gap-2">
		<Icon.Odometer class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
		{#if !onlyUnit}
			<Input id={`odometer-${id}`} name="odometer" inputmode="numeric" maxlength={12} bind:value placeholder={last ? last.value.toLocaleString('en-US') : '82,400'} autocomplete="off" aria-describedby={hint ? `odometer-hint-${id}` : undefined} class="h-11 min-w-0 flex-1 font-mono text-base" />
		{/if}
		<select id={`odometer-unit-${id}`} name={unitName} aria-label={onlyUnit ? undefined : 'Kilometers or miles'} bind:value={unit} class="border-input bg-background focus-visible:ring-ring/50 h-11 rounded-md border px-3 text-base focus-visible:ring-3 focus-visible:outline-none">
			{#each DISTANCE_UNITS as u (u.value)}<option value={u.value}>{onlyUnit ? u.label : u.value}</option>{/each}
		</select>
	</div>
	<p id={`odometer-hint-${id}`} class="text-muted-foreground text-sm empty:hidden" aria-live="polite">{hint}</p>
</div>
