<!--
  In the form of a repair or project: the vehicle it is a part of. What was
  saved goes along, so that only a change is sent.
-->
<script lang="ts">
	import { untrack } from 'svelte';
	import DevicePicker from '#lib/components/device-picker.svelte';
	import { Label } from '#lib/components/ui/label/index.js';

	type Vehicle = { id: number; name: string; kind?: string; vehicle_type?: string; status?: string };
	let { slug, saved, start, self = 0 }: { slug: string; /** the vehicle it is a part of now */ saved?: Vehicle; /** adding: the vehicle to start with */ start?: Vehicle; /** this item: not offered */ self?: number } = $props();
	let chosen = $state(untrack(() => ((v) => (v ? { ...v, status: v.status ?? '' } : null))(saved ?? start)));
</script>

<div class="space-y-2">
	<Label for="part-of" class="text-base" optional>Part of a vehicle</Label>
	<input type="hidden" name="vehicle_was" value={saved?.id ?? ''} />
	<DevicePicker {slug} id="part-of" name="vehicle_id" field="vehicle" none="No vehicle" leaveOut={self ? [self] : []} title="Part of a vehicle" description="Which vehicle did it come out of? The two pages then link to each other." bind:chosen />
	<p class="text-muted-foreground text-sm">A car radio, a speedometer, an engine: it keeps its own page and logbook, and the vehicle's page shows it.</p>
</div>
