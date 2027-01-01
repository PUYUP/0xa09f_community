<!--
  Which job of the repair or project an entry was for, whether the job is done
  with it, and the time it took; when writing an entry and when editing one.
  Without jobs only the time is asked. Sends job_id, finished_job, spent_hours
  and spent_minutes.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { jobStatusOf, openFirst } from '#lib/jobs.js';
	import type { Job } from '#lib/server/api.js';

	let {
		id,
		jobs = [],
		job = $bindable(0),
		finished = $bindable(false),
		hours = $bindable(''),
		minutes = $bindable('')
	}: {
		/** tells its fields apart on a page with several entries */
		id: string;
		jobs?: Job[];
		/** 0: none */
		job?: number;
		finished?: boolean;
		hours?: string | number;
		minutes?: string | number;
	} = $props();
</script>

<div class="grid items-end gap-3 {jobs.length ? 'sm:grid-cols-2' : ''}">
	{#if jobs.length}
		<div class="space-y-1.5">
			<Label for={`job-${id}`} class="text-base" optional>Job</Label>
			<select id={`job-${id}`} name="job_id" bind:value={job} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
				<option value={0}>No job in particular</option>
				{#each openFirst(jobs) as j (j.id)}<option value={j.id}>{j.name}{j.status === 'todo' || j.status === 'in_progress' ? '' : ` (${jobStatusOf(j.status).label.toLowerCase()})`}</option>{/each}
			</select>
		</div>
	{/if}
	<fieldset class="space-y-1.5">
		<legend class="mb-1.5 text-base font-medium">Time spent <span class="text-muted-foreground font-normal">(optional)</span></legend>
		<div class="flex items-center gap-2">
			<Input id={`hours-${id}`} name="spent_hours" type="number" min={0} max={1000} step="any" inputmode="decimal" bind:value={hours} aria-label="Hours" class="h-11 w-20 text-base tabular-nums" />
			<span class="text-base" aria-hidden="true">h</span>
			<Input id={`minutes-${id}`} name="spent_minutes" type="number" min={0} max={59} step={1} inputmode="numeric" bind:value={minutes} aria-label="Minutes" class="h-11 w-20 text-base tabular-nums" />
			<span class="text-base" aria-hidden="true">min</span>
		</div>
	</fieldset>
	{#if jobs.length && job}
		<label class="flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2 text-base has-checked:border-primary has-checked:bg-primary/5 sm:col-span-2">
			<input type="checkbox" name="finished_job" value="1" bind:checked={finished} class="size-5 shrink-0" />
			<span class="inline-flex items-center gap-1.5"><Icon.Selected class="size-4 shrink-0" aria-hidden="true" />This finishes the job</span>
		</label>
	{/if}
</div>
