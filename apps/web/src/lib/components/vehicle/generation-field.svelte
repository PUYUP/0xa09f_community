<!--
  Which generation of its model a vehicle is: typed, or chosen from those
  others wrote for the same brand and model, so one generation stays one page.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { yearsText } from '#lib/models.js';

	let { value = $bindable(''), placeholder }: { value?: string; placeholder: string } = $props();

	type Known = { generation: string; year_from?: number; year_to?: number };
	let box: HTMLInputElement | null = $state(null);
	let known = $state<Known[]>([]);
	let asked = '';

	const typed = (name: string) => ((box?.form?.elements.namedItem(name) as HTMLInputElement | null)?.value ?? '').trim();
	// Asked when one gets here: the brand and model come before it in the form.
	async function look() {
		const qs = new URLSearchParams({ brand: typed('brand'), model: typed('model') }).toString();
		if (qs === asked) return;
		asked = qs;
		known = [];
		if (!typed('brand') || !typed('model')) return;
		try {
			const r = await fetch(`/models/vehicles/generations?${qs}`);
			if (r.ok && qs === asked) known = ((await r.json()) as { generations: Known[] }).generations;
		} catch {
			asked = ''; // offline: it is typed
		}
	}
	$effect(() => {
		const form = box?.form;
		const changed = (e: Event) => {
			if (['brand', 'model'].includes((e.target as HTMLInputElement).name)) void look();
		};
		void look();
		form?.addEventListener('change', changed);
		return () => form?.removeEventListener('change', changed);
	});
</script>

<div class="space-y-2">
	<Label for="generation" class="text-base" optional>Generation</Label>
	<Input id="generation" name="generation" maxlength={60} bind:value bind:ref={box} onfocus={look} {placeholder} autocomplete="off" class="h-11 text-base" />
	{#if known.length}
		<div class="flex flex-wrap items-center gap-2" role="group" aria-label="Generations others wrote">
			{#each known as g (g.generation)}
				<button type="button" onclick={() => (value = g.generation)} aria-pressed={value === g.generation} class="aria-pressed:border-primary aria-pressed:bg-primary/5 hover:bg-muted inline-flex min-h-9 items-center gap-1.5 rounded-md border px-2.5 py-1 text-sm">
					{#if value === g.generation}<Icon.Selected class="text-primary size-4" aria-hidden="true" />{:else}<Icon.Create class="size-4" aria-hidden="true" />{/if}<span class="font-medium">{g.generation}</span>{#if yearsText(g)}{' '}<span class="text-muted-foreground tabular-nums">{yearsText(g)}</span>{/if}
				</button>
			{/each}
		</div>
	{/if}
	<p class="text-muted-foreground text-sm">Each generation has its own page with what fails and what fits. Without it, yours is not counted there.</p>
</div>
