<!--
  The part of the item form that only vehicles have: what kind of vehicle it
  is, its generation and engine code, and what its odometer counts (adding:
  also what it shows now).
-->
<script lang="ts">
	import { untrack } from 'svelte';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import OdometerField from '#lib/components/vehicle/odometer-field.svelte';
	import { VEHICLE_TYPES, type VehicleType } from '#lib/vehicle/types.js';

	let {
		type = $bindable(''),
		value,
		adding,
		odometer = ''
	}: {
		type: VehicleType | '';
		/** a field as typed after a refusal, or as saved */
		value: (key: string, fallback?: unknown) => string;
		adding: boolean;
		/** adding: the reading as typed, after a refusal */
		odometer?: string;
	} = $props();
	let unit = $state(untrack(() => value('distance_unit', 'km') || 'km'));
	let reading = $state(untrack(() => odometer));
	const example = $derived(
		type === 'motorcycle' ? { generation: 'K1', engine: 'CB750E' } : type === 'other' ? { generation: 'Series II', engine: 'AD3.152' } : { generation: 'E30, Mk1, Series II', engine: 'M20B25' }
	);
</script>

<fieldset class="space-y-3">
	<legend class="text-base font-medium">What kind of vehicle? <span class="text-destructive" aria-hidden="true">*</span></legend>
	<div class="grid gap-3 sm:grid-cols-3">
		{#each VEHICLE_TYPES as t (t.value)}
			<label class="has-checked:border-primary has-checked:bg-primary/5 flex cursor-pointer items-start gap-3 rounded-lg border p-3">
				<input type="radio" name="vehicle_type" value={t.value} bind:group={type} required class="mt-1 size-5 shrink-0" />
				<span>
					<span class="flex items-center gap-1.5 text-base font-medium"><t.icon class="size-4" aria-hidden="true" />{t.label}</span>
					<span class="text-muted-foreground block text-sm">{t.hint}</span>
				</span>
			</label>
		{/each}
	</div>
</fieldset>

<div class="grid gap-4 sm:grid-cols-2">
	<div class="space-y-2">
		<Label for="generation" class="text-base" optional>Generation</Label>
		<Input id="generation" name="generation" maxlength={60} value={value('generation')} placeholder={example.generation} autocomplete="off" class="h-11 text-base" />
		<p class="text-muted-foreground text-sm">Keeps it apart from others with the same model name.</p>
	</div>
	<div class="space-y-2">
		<Label for="engine_code" class="text-base" optional>Engine code</Label>
		<Input id="engine_code" name="engine_code" maxlength={40} value={value('engine_code')} placeholder={example.engine} autocomplete="off" class="h-11 font-mono text-base" />
		<p class="text-muted-foreground text-sm">The type of engine, not its own number. Everyone who sees this vehicle sees it.</p>
	</div>
</div>

<OdometerField id="new" bind:value={reading} bind:unit unitName="distance_unit" onlyUnit={!adding} />
