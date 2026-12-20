<!--
  The repair (or build) status of a logbook entry, as one row like the
  others: [Repair status]   [Change], and under it the status chosen, or
  that none is set (the item's status stays as it is). Change opens the
  statuses to pick from, and "No change". Sends `status` ("" = no change).
  When its form is reset, back to what it started with.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';

	let {
		statuses,
		title,
		current = '',
		value = '',
		id = 'log-status',
		buttonClass = 'h-9 shrink-0 px-3 text-sm',
		onchange
	}: {
		statuses: { value: string; label: string }[];
		/** "Repair status" or "Build status" */
		title: string;
		/** the item's status now (said when none is chosen) */
		current?: string;
		/** what it starts with ("" = no change) */
		value?: string;
		id?: string;
		buttonClass?: string;
		/** told when another is chosen ("" = no change) */
		onchange?: (value: string) => void;
	} = $props();

	// The choice (a copy: the form's reset puts back `value`).
	let chosen = $state('');
	let open = $state(false);
	let root: HTMLElement | undefined = $state();
	$effect.pre(() => {
		chosen = value;
	});
	const labelOf = (v: string) => statuses.find((s) => s.value === v)?.label ?? '';

	onMount(() => {
		const form = root?.closest('form');
		const reset = () => (chosen = value);
		form?.addEventListener('reset', reset);
		return () => form?.removeEventListener('reset', reset);
	});

	function pick(v: string) {
		chosen = v;
		open = false;
		onchange?.(v);
	}
</script>

<div bind:this={root} class="space-y-1.5">
	<div class="flex items-center justify-between gap-2">
		<span id={`${id}-label`} class="text-base font-medium">{title}</span>
		<Button {id} type="button" variant="outline" class={buttonClass} aria-describedby={`${id}-label`} onclick={() => (open = true)}>
			<Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Change
		</Button>
	</div>
	<input type="hidden" name="status" value={chosen} />
	{#if chosen}
		<p class="flex flex-wrap items-center gap-2 text-sm">
			<span class="look-tag bg-primary/10 text-primary inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 font-semibold"><Icon.Selected class="size-3.5" aria-hidden="true" />{labelOf(chosen)}</span>
			{#if chosen === current}<span class="text-muted-foreground">(as it is now)</span>{/if}
		</p>
	{:else}
		<p class="text-muted-foreground text-sm">Not set: it stays {current ? labelOf(current) : 'as it is'}.</p>
	{/if}
	{#if (chosen === 'done' || chosen === 'working') && chosen !== current}
		<!-- Finishing: a photo of it now goes beside its first one, before and after. -->
		<p class="flex items-start gap-1.5 rounded-md bg-green-600/10 px-2.5 py-1.5 text-sm text-green-800 dark:text-green-300">
			<Icon.AddPhotos class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Add a photo of it now: the Feed shows it beside its first one, before and after.
		</p>
	{/if}
</div>

<Dialog.Root bind:open>
	<Dialog.Content class="gap-3 p-4 sm:max-w-sm">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{title}</Dialog.Title>
			<Dialog.Description class="text-base">What this entry changes it to.</Dialog.Description>
		</Dialog.Header>
		<ul class="space-y-1.5" role="radiogroup" aria-label={title}>
			{#each statuses as st (st.value)}
				{@const on = chosen === st.value}
				<li>
					<button type="button" role="radio" aria-checked={on} onclick={() => pick(st.value)} class="flex h-12 w-full items-center justify-between rounded-lg border px-3 text-left text-base {on ? 'border-primary bg-primary/10 font-semibold' : 'hover:bg-muted'}">
						<span>{st.label}{#if st.value === current}<span class="text-muted-foreground text-sm font-normal"> · now</span>{/if}</span>
						{#if on}<Icon.Selected class="text-primary size-5" aria-hidden="true" />{/if}
					</button>
				</li>
			{/each}
			<li>
				<button type="button" role="radio" aria-checked={!chosen} onclick={() => pick('')} class="text-muted-foreground flex h-12 w-full items-center justify-between rounded-lg border border-dashed px-3 text-left text-base {!chosen ? 'border-primary font-semibold' : 'hover:bg-muted'}">
					No change
					{#if !chosen}<Icon.Selected class="text-primary size-5" aria-hidden="true" />{/if}
				</button>
			</li>
		</ul>
	</Dialog.Content>
</Dialog.Root>
