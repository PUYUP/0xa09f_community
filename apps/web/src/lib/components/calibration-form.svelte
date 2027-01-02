<!--
  The fields of one calibration of a tool's unit: a new one (the next date as
  long after it as last time) or a saved one being corrected.
-->
<script lang="ts">
	import { untrack } from 'svelte';
	import DayPicks from '#lib/components/day-picks.svelte';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { CALIBRATION_LENGTHS, FOUND, nextDue } from '#lib/calibrations.js';
	import { localDay } from '#lib/receipts.js';
	import type { Calibration } from '#lib/server/api.js';

	let {
		id,
		saved,
		last,
		sheets
	}: {
		id: string;
		/** the one being corrected */
		saved?: Calibration;
		/** the latest one of this unit: who did it and how long it held are the same again, mostly */
		last?: Calibration;
		sheets: { id: number; name: string }[];
	} = $props();

	let on = $state(untrack(() => saved?.calibrated_on ?? localDay()));
	let due = $state(untrack(() => (saved ? (saved.due_on ?? '') : nextDue(on, last))));
	function moved(day: string) {
		if (!saved && due === nextDue(on, last)) due = nextDue(day, last);
		on = day;
	}
	const select = 'border-input bg-background h-11 w-full rounded-md border px-3 text-base';
</script>

<div class="space-y-4">
	<div class="grid items-start gap-4 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for={`${id}-on`} class="text-base" required>Calibrated on</Label>
			<Input id={`${id}-on`} name="calibrated_on" type="date" required max={localDay()} bind:value={() => on, moved} class="h-11 text-base sm:max-w-56" />
		</div>
		<DayPicks id={`${id}-due`} name="due_on" label="Next one due" from={on} bind:value={due} lengths={CALIBRATION_LENGTHS} />
	</div>
	<div class="grid gap-4 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for={`${id}-by`} class="text-base" optional>Done by</Label>
			<Input id={`${id}-by`} name="by" maxlength={120} value={saved?.by ?? last?.by ?? ''} placeholder="A laboratory, or yourself" autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-reference`} class="text-base" optional>Held against</Label>
			<Input id={`${id}-reference`} name="reference" maxlength={200} value={saved?.reference ?? last?.reference ?? ''} placeholder="10 V reference, 1 kΩ 0.01% resistor" autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-found`} class="text-base" optional>How it was found</Label>
			<select id={`${id}-found`} name="found" class={select}>
				<option value="" selected={!saved?.found}>Not said</option>
				{#each FOUND as f (f.value)}<option value={f.value} selected={saved?.found === f.value}>{f.label}</option>{/each}
			</select>
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-certificate`} class="text-base" optional>Certificate number</Label>
			<Input id={`${id}-certificate`} name="certificate" maxlength={80} value={saved?.certificate ?? ''} autocomplete="off" class="h-11 text-base" />
		</div>
	</div>
	<label class="flex min-h-10 items-center gap-2.5 text-base"><input type="checkbox" name="adjusted" value="1" checked={saved?.adjusted ?? false} class="accent-primary size-5" /> It was adjusted</label>
	{#if sheets.length}
		<div class="space-y-1.5">
			<Label for={`${id}-sheet`} class="text-base" optional>What was measured</Label>
			<select id={`${id}-sheet`} name="sheet_id" class={select}>
				<option value="0" selected={!saved?.sheet}>No readings</option>
				{#each sheets as s (s.id)}<option value={s.id} selected={saved?.sheet?.id === s.id}>{s.name}</option>{/each}
			</select>
		</div>
	{/if}
	<div class="space-y-1.5">
		<Label for={`${id}-note`} class="text-base" optional>Note</Label>
		<Textarea id={`${id}-note`} name="note" rows={2} maxlength={1000} value={saved?.note ?? ''} placeholder="DC ranges only, the 10 A range was left out" class="text-base" />
	</div>
	{#if !saved}
		<label class="flex min-h-10 items-center gap-2.5 text-base"><input type="checkbox" name="log" value="1" checked class="accent-primary size-5" /> Write it in the logbook too</label>
	{/if}
	<p class="text-muted-foreground text-sm">The certificate itself goes under Documents, what was measured under Readings.</p>
</div>
