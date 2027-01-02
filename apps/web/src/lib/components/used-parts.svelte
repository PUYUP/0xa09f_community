<!--
  The parts of a logbook entry while it is written: a line per place, each
  with how many (or how much), where it went and what came out there. Parts
  picked from the stock (<PartsPicker>, same `picked`) say what that leaves;
  using more than there is, is allowed (someone forgot to add them). "Not
  from the stock" adds a line for a part that never was in it, or for
  something only taken out. Removing a line asks first.
  Sends part_id, part_name, part_qty, part_unit, part_place, part_removed and
  part_origin, one of each per line.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import QuantityBox from '#lib/components/quantity-box.svelte';
	import { pickedPart, type PickedPart } from '#lib/picked-parts.js';
	import { ORIGINS, quantityText, round3, UNIT_GROUPS } from '#lib/units.js';
	import { MAX_ENTRY_PARTS } from '#lib/limits.js';
	import { examples } from '#lib/examples.js';

	let { picked = $bindable([]), id = 'new' }: { picked: PickedPart[]; /** makes the fields' ids unique on the page */ id?: string } = $props();

	const eg = examples();

	const selectClass = 'border-input bg-background h-10 w-full rounded-md border px-2 text-base';
	// What the stock has after all lines of that part.
	const left = (p: PickedPart) => round3(p.stock - picked.reduce((n, x) => (x.id === p.id ? n + (Number(x.qty) || 0) : n), 0));
	const full = $derived(picked.length >= MAX_ENTRY_PARTS);

	let removing = $state<PickedPart | null>(null);
	function remove() {
		picked = picked.filter((p) => p.key !== removing?.key);
		removing = null;
	}
	function anotherPlace(p: PickedPart) {
		const at = picked.findIndex((x) => x.key === p.key);
		picked.splice(at + 1, 0, pickedPart({ id: p.id, name: p.name, part_number: p.part_number, stock: p.stock, unit: p.unit, origin: p.origin }));
	}
</script>

{#if picked.length}
	<ul class="divide-y rounded-lg border" aria-label="Parts used">
		{#each picked as p (p.key)}
			{@const f = `${id}-part-${p.key}`}
			<li class="space-y-3 p-3">
				<input type="hidden" name="part_id" value={p.id} />
				{#if p.id}
					<input type="hidden" name="part_name" value="" />
					<input type="hidden" name="part_unit" value={p.unit} />
					<input type="hidden" name="part_origin" value={p.origin ?? ''} />
					<div class="flex flex-wrap items-start justify-between gap-x-3 gap-y-2">
						<div class="min-w-0 flex-1 basis-40 space-y-0.5">
							<p class="text-base font-medium break-words">{p.name}{#if p.part_number}{' '}<span class="text-muted-foreground font-mono text-sm font-normal">{p.part_number}</span>{/if}</p>
							{#if left(p) < 0}
								<p class="text-sm text-amber-700 dark:text-amber-400">{p.stock > 0 ? `Only ${quantityText(p.stock, p.unit)} in stock` : 'None in stock'}: the stock will show {quantityText(left(p), p.unit)}.</p>
							{:else}
								<p class="text-muted-foreground text-sm">{quantityText(left(p), p.unit)} left in stock after this</p>
							{/if}
						</div>
						<QuantityBox name="part_qty" bind:value={p.qty} unit={p.unit} label={`How many ${p.name}`} of={p.name} />
					</div>
				{:else}
					<div class="space-y-1.5">
						<Label for={`${f}-name`} class="text-sm" required={!p.removed?.trim()} optional={!!p.removed?.trim()}>Part that went in</Label>
						<Input id={`${f}-name`} name="part_name" bind:value={p.name} required={!p.removed?.trim()} maxlength={120} placeholder={eg.is.looseIn} autocomplete="off" aria-describedby={`${f}-hint`} class="h-10 text-base" />
						<p id={`${f}-hint`} class="text-muted-foreground text-sm">Not from the stock. Only taking something out? Leave this empty and fill in Taken out.</p>
					</div>
					<div class="grid grid-cols-2 gap-3 sm:grid-cols-[auto_8rem_1fr]">
						<div class="space-y-1.5">
							<Label for={`${f}-qty`} class="text-sm">How many</Label>
							<QuantityBox id={`${f}-qty`} name="part_qty" bind:value={p.qty} unit={p.unit} of={p.name} />
						</div>
						<div class="space-y-1.5">
							<Label for={`${f}-unit`} class="text-sm">Unit</Label>
							<select id={`${f}-unit`} name="part_unit" bind:value={p.unit} class={selectClass}>
								{#each UNIT_GROUPS as g (g.title)}<optgroup label={g.title}>{#each g.units as u (u.value)}<option value={u.value}>{u.label}</option>{/each}</optgroup>{/each}
							</select>
						</div>
						<div class="col-span-2 space-y-1.5 sm:col-span-1">
							<Label for={`${f}-origin`} class="text-sm" optional>Where it comes from</Label>
							<select id={`${f}-origin`} name="part_origin" bind:value={p.origin} class={selectClass}>
								<option value="">Not said</option>
								{#each ORIGINS as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
							</select>
						</div>
					</div>
				{/if}
				<div class="grid gap-3 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for={`${f}-place`} class="text-sm" optional>Where it goes</Label>
						<Input id={`${f}-place`} name="part_place" bind:value={p.place} maxlength={200} placeholder={eg.is.place} autocomplete="off" class="h-10 text-base" />
					</div>
					<div class="space-y-1.5">
						<Label for={`${f}-removed`} class="text-sm" optional={!!p.id || !!p.name.trim()} required={!p.id && !p.name.trim()}>Taken out</Label>
						<Input id={`${f}-removed`} name="part_removed" bind:value={p.removed} maxlength={200} placeholder={eg.is.takenOut} autocomplete="off" class="h-10 text-base" />
					</div>
				</div>
				<div class="flex flex-wrap items-center justify-between gap-2">
					{#if p.id}
						<Button type="button" variant="ghost" class="-ml-2 h-8 px-2 text-sm" disabled={full} onclick={() => anotherPlace(p)}>
							<Icon.Address data-icon="inline-start" class="size-4" aria-hidden="true" /> Another place
						</Button>
					{:else}<span></span>{/if}
					<Button type="button" variant="ghost" class="text-destructive -mr-2 h-8 px-2 text-sm" onclick={() => (removing = p)}>
						<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
					</Button>
				</div>
			</li>
		{/each}
	</ul>
{/if}
<Button type="button" variant="ghost" class="-ml-2 h-9 px-2 text-sm" disabled={full} onclick={() => picked.push(pickedPart({}))}>
	<Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Not from the stock, or only taken out
</Button>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.name || 'this part'}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">This line is taken off the entry; nothing has been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
