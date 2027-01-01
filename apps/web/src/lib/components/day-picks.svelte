<!--
  An optional day some time after another (an estimate's last day, the end of
  a warranty): the field, and the usual lengths to choose with one press.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { dayAfter } from '#lib/receipts.js';

	let {
		id,
		name,
		label,
		from,
		value = $bindable(''),
		lengths
	}: {
		id: string;
		name: string;
		label: string;
		/** the day it counts from */
		from: string;
		value?: string;
		lengths: { label: string; days?: number; months?: number }[];
	} = $props();

	let ready = $state(false);
	$effect(() => {
		ready = true; // the buttons need JavaScript
	});
</script>

<div class="space-y-1.5">
	<Label for={id} class="text-base" optional>{label}</Label>
	<Input {id} {name} type="date" min={from || undefined} bind:value class="h-11 text-base sm:max-w-56" />
	{#if ready && from}
		<div class="flex flex-wrap gap-2" role="group" aria-label={`${label}: usual lengths`}>
			{#each lengths as l (l.label)}
				{@const day = dayAfter(from, l)}
				{@const on = !!value && value === day}
				<button type="button" aria-pressed={on} onclick={() => (value = on ? '' : day)} class="inline-flex h-9 items-center gap-1.5 rounded-full border px-3 text-sm font-medium {on ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}">
					{#if on}<Icon.Selected class="size-4" aria-hidden="true" />{:else}<Icon.Clock class="text-muted-foreground size-4" aria-hidden="true" />{/if}{l.label}
				</button>
			{/each}
		</div>
	{/if}
</div>
