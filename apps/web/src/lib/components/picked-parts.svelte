<!--
  Parts picked as needed (a logbook entry's "Parts needed", a job's list of
  parts; see <PartsPicker>): each once, with how many, where it goes (`where`)
  and Remove (asks first). Nothing comes off the stock. Sends <field>_id and
  <field>_qty pairs, and <field>_note with `where`.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import QuantityBox from '#lib/components/quantity-box.svelte';
	import type { PickedPart } from '#lib/picked-parts.js';
	import { quantityText } from '#lib/units.js';
	import { examples } from '#lib/examples.js';

	let {
		picked = $bindable([]),
		field = 'part',
		where = false,
		label = 'Parts needed'
	}: {
		picked: PickedPart[];
		/** the form fields' prefix: part or needed */
		field?: string;
		/** a "Where" box for each (C12, C13) */
		where?: boolean;
		label?: string;
	} = $props();

	const eg = examples();

	let removing = $state<PickedPart | null>(null);
	function remove() {
		picked = picked.filter((p) => p.key !== removing?.key);
		removing = null;
	}
</script>

{#if picked.length}
	<ul class="divide-y rounded-lg border" aria-label={label}>
		{#each picked as p (p.key)}
			<!-- Name with the stock just under it on the left; how many and Remove on the right. -->
			<li class="flex items-start justify-between gap-3 p-3">
				<input type="hidden" name={`${field}_id`} value={p.id} />
				<div class="min-w-0 flex-1 space-y-0.5">
					<p class="text-base font-medium break-words">{p.name}</p>
					<span class="text-muted-foreground block text-sm">{quantityText(p.stock, p.unit)} in stock</span>
					{#if where}
						<label for={`${field}-where-${p.key}`} class="sr-only">Where {p.name} goes</label>
						<input id={`${field}-where-${p.key}`} name={`${field}_note`} bind:value={p.note} maxlength="200" placeholder={`Where: ${eg.is.place} (optional)`} autocomplete="off" class="border-input mt-1 h-9 w-full max-w-60 rounded-md border bg-transparent px-2.5 text-sm" />
					{/if}
				</div>
				<div class="flex shrink-0 flex-col items-end gap-1">
					<QuantityBox name={`${field}_qty`} bind:value={p.qty} unit={p.unit} label={`How many ${p.name}`} of={p.name} />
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
			<AlertDialog.Description class="text-base">It is taken off this list; nothing has been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
