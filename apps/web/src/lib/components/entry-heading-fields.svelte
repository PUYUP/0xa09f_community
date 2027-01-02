<!--
  What a logbook entry is headed with, when writing and when editing one: an
  optional title, the day the work was done (a restoration of years ago can
  be written down today) and whether it is a milestone. Sends title,
  worked_on, milestone and tz.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import TzField from '#lib/components/tz-field.svelte';
	import { dayOf } from '#lib/work-date.js';
	import { examples } from '#lib/examples.js';

	let {
		id,
		title = $bindable(''),
		workedOn = $bindable(''),
		milestone = $bindable(false)
	}: {
		/** tells its fields apart on a page with several entries */
		id: string;
		title?: string;
		/** "2019-06-01"; empty: today */
		workedOn?: string;
		milestone?: boolean;
	} = $props();

	const eg = examples();

	let today = $state('');
	onMount(() => (today = dayOf(new Date())));
</script>

<div class="space-y-3">
	<TzField />
	<div class="space-y-1.5">
		<Label for={`title-${id}`} class="text-base" optional>Title</Label>
		<Input id={`title-${id}`} name="title" maxlength={120} bind:value={title} placeholder={eg.is.entryTitle} autocomplete="off" class="h-11 text-base" />
	</div>
	<div class="grid items-end gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for={`worked-${id}`} class="text-base" optional>Date of the work</Label>
			<Input id={`worked-${id}`} name="worked_on" type="date" max={today || undefined} bind:value={workedOn} class="h-11 text-base" />
		</div>
		<label class="flex h-11 cursor-pointer items-center gap-3 rounded-md border px-3 text-base has-checked:border-primary has-checked:bg-primary/5">
			<input type="checkbox" name="milestone" value="1" bind:checked={milestone} class="size-5" />
			<span class="inline-flex items-center gap-1.5"><Icon.Milestone class="size-4" aria-hidden="true" />Milestone</span>
		</label>
	</div>
	<p class="text-muted-foreground text-sm">No date means today. An older date puts the entry in its place in the logbook.</p>
</div>
