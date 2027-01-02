<!--
  What a service is for (asked in a workshop that does both) and its kind: the
  trades of a vehicle are offered for vehicles only. Without JavaScript every
  kind is listed and the API says when one does not fit.
-->
<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { fieldOf, worksOnBoth, type Field } from '#lib/fields.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { serviceCategoriesFor } from '#lib/services.js';

	let { id, fields, field: startField = '', category: startCategory = '' }: { id: string | number; /** what the workshop works on */ fields: string[]; field?: string; category?: string } = $props();

	const both = $derived(worksOnBoth(fields));
	let field = $state(untrack(() => startField));
	let mounted = $state(false);
	onMount(() => (mounted = true));
	const FOR: Field[] = ['electronics', 'vehicle', 'both'];
	// For both: a kind either has. Nothing said yet: all of them.
	const kinds = $derived(!both ? serviceCategoriesFor(fields[0]) : serviceCategoriesFor(mounted && field && field !== 'vehicle' ? 'electronics' : ''));
	let category = $state(untrack(() => startCategory || serviceCategoriesFor(fields.length === 1 ? fields[0] : 'electronics')[0].value));
	$effect(() => {
		if (!kinds.some((k) => k.value === category)) category = kinds[0].value;
	});
</script>

{#if both}
	<fieldset class="space-y-2">
		<legend class="text-base font-medium">What is it for? <span class="text-destructive" aria-hidden="true">*</span></legend>
		<div class="flex flex-wrap gap-2">
			{#each FOR as f (f)}
				{@const F = fieldOf(f)}
				<label class="has-checked:border-primary has-checked:bg-primary/5 flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-base">
					<input type="radio" name="field" value={f} bind:group={field} required class="size-5" /><F.icon class="size-4" aria-hidden="true" />{F.label}
				</label>
			{/each}
		</div>
	</fieldset>
{/if}
<div class="space-y-2">
	<Label for={`category-${id}`} class="text-base" required>Kind</Label>
	<select id={`category-${id}`} name="category" required bind:value={category} class="border-input bg-background focus-visible:ring-ring/50 h-11 w-full rounded-md border px-3 text-base focus-visible:ring-3 focus-visible:outline-none">
		{#each kinds as c (c.value)}<option value={c.value}>{c.label}</option>{/each}
	</select>
</div>
