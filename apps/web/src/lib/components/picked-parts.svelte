<!--
  The parts picked for a logbook entry (see <PartsPicker>): each with how
  many (− n +), what that leaves in stock (or a warning that the stock will
  go below zero) and Remove (asks first). Sends part_id / part_qty pairs
  (field="needed": needed_id / needed_qty, with needed_note from "Where").
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { PickedPart } from '#lib/components/parts-picker.svelte';

	// using: parts taken from stock now (the logbook); otherwise only listed (a BOM).
	let {
		picked = $bindable([]),
		using = true,
		field = 'part',
		where = false,
		label = 'Parts used'
	}: {
		picked: PickedPart[];
		using?: boolean;
		/** the form fields' prefix: part (used) or needed */
		field?: string;
		/** a "Where" box for each (C12, C13) */
		where?: boolean;
		label?: string;
	} = $props();

	// Removing a picked part asks first, like every removal.
	let removing = $state<PickedPart | null>(null);
	function remove() {
		if (removing) picked = picked.filter((p) => p.id !== removing!.id);
		removing = null;
	}
</script>

	{#if picked.length}
		<ul class="divide-y rounded-lg border" aria-label={label}>
			{#each picked as p (p.id)}
				<!-- Name with the stock just under it on the left; how many and Remove on the right. -->
				<li class="flex items-start justify-between gap-3 p-3">
					<input type="hidden" name={`${field}_id`} value={p.id} />
					<input type="hidden" name={`${field}_qty`} value={p.qty} />
					<div class="min-w-0 flex-1 space-y-0.5">
						<p class="text-base font-medium break-words">{p.name}</p>
						{#if !using}
							<span class="text-muted-foreground block text-sm">{p.stock} in stock</span>
						{:else if p.qty > p.stock}
							<span class="block text-sm text-amber-700 dark:text-amber-400">
								{p.stock > 0 ? `Only ${p.stock} in stock` : 'None in stock'}: the stock will show {p.stock - p.qty}.
							</span>
						{:else}
							<span class="text-muted-foreground block text-sm">{p.stock - p.qty} left in stock after this</span>
						{/if}
						{#if where}
							<label for={`${field}-where-${p.id}`} class="sr-only">Where {p.name} goes</label>
							<input id={`${field}-where-${p.id}`} name={`${field}_note`} bind:value={p.note} maxlength="200" placeholder="Where: C12, C13 (optional)" autocomplete="off" class="border-input mt-1 h-9 w-full max-w-60 rounded-md border bg-transparent px-2.5 text-sm" />
						{/if}
					</div>
					<div class="flex shrink-0 flex-col items-end gap-1">
						<div class="border-input flex h-10 shrink-0 items-center rounded-full border px-1">
								<button type="button" class="hover:bg-muted grid size-8 place-items-center rounded-full disabled:opacity-40" aria-label={`One fewer ${p.name}`} disabled={p.qty <= 1} onclick={() => (p.qty = Math.max(1, p.qty - 1))}>
									<Icon.StockOut class="size-4" aria-hidden="true" />
								</button>
								<span class="min-w-8 text-center text-base font-semibold tabular-nums" aria-live="polite">{p.qty}</span>
								<button type="button" class="hover:bg-muted grid size-8 place-items-center rounded-full" aria-label={`One more ${p.name}`} onclick={() => (p.qty = Math.min(10000, p.qty + 1))}>
									<Icon.Create class="size-4" aria-hidden="true" />
								</button>
							</div>
						<Button type="button" variant="ghost" class="text-destructive -mr-2 h-8 px-2 text-sm" onclick={() => (removing = p)}>
								<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
							</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.name}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off this entry; nothing has been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
