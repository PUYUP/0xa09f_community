<!--
  Update a part's stock without leaving the page (from a project's BOM): how
  many, an optional price and reason, then Add (bought, found) or Take out (lost, given
  away); opened from - or + the matching button leads. Parts used for the project go in a logbook entry instead, so the BOM
  counts them. Posts ?tab=parts&/partStock; closes and the page reloads its data
  on success (the toast says the new stock).
-->
<script lang="ts" module>
	export type StockPart = { id: number; name: string; stock: number; unit?: string; direction?: 'in' | 'out'; /** how many to start with (1) */ amount?: number };
</script>

<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import PriceFields from '#lib/components/price-fields.svelte';
	import QuantityBox from '#lib/components/quantity-box.svelte';
	import { quantityText, round3 } from '#lib/units.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';

	let { part = $bindable(null), action = '?tab=parts&/partStock' }: { part: StockPart | null; /** the form action that updates the stock */ action?: string } = $props();

	const MAX = 100000;
	let open = $state(false);
	let amount = $state(1);
	let reason = $state('');
	let price = $state('');
	let shop = $state('');
	let busy = $state(false);
	let error = $state('');
	// The last part shown, so the dialog keeps its text while it closes.
	let shown = $state<StockPart | null>(null);

	$effect(() => {
		if (part) {
			shown = part;
			amount = part.amount ?? 1;
			reason = price = shop = '';
			error = '';
			open = true;
		}
	});
	$effect(() => {
		if (!open) part = null;
	});
	// Opened from the stock's - : Take out is the main button (and Add from + ).
	const out = $derived(shown?.direction === 'out');
	const after = (dir: 1 | -1) => (shown ? round3(shown.stock + dir * (amount || 0)) : 0);
	const unit = $derived(shown?.unit ?? 'pcs');
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="gap-4 p-4 sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Update stock</Dialog.Title>
			<Dialog.Description class="text-base break-words">{shown?.name}: <span class="text-foreground font-semibold tabular-nums">{quantityText(shown?.stock ?? 0, unit)}</span> in stock</Dialog.Description>
		</Dialog.Header>
		<form
			method="POST"
			{action}
			class="space-y-4"
			use:enhance={() => {
				busy = true;
				error = '';
				return async ({ result, update }) => {
					busy = false;
					if (result.type === 'failure') error = String(result.data?.stockError ?? 'That did not work. Please try again.');
					else {
						open = false;
						await update({ reset: false });
					}
				};
			}}
		>
			<input type="hidden" name="part_id" value={shown?.id ?? ''} />
			<input type="hidden" name="unit" value={unit} />
			{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
			<div class="space-y-1.5">
				<Label for="stock-amount" class="text-sm">How many</Label>
				<QuantityBox id="stock-amount" name="amount" bind:value={amount} {unit} max={MAX} size="lg" />
			</div>
			<!-- Taking out has no price: the fields are there for Add. -->
			{#if !out}<PriceFields id="stock" quantity={amount || 0} {unit} bind:price bind:shop />{/if}
			<div class="space-y-1.5">
				<Label for="stock-reason" class="text-sm" optional>Why</Label>
				<input id="stock-reason" name="reason" maxlength="200" bind:value={reason} placeholder={out ? 'Lost one' : 'Spares for the shelf'} class="border-input focus-visible:ring-ring/50 h-11 w-full rounded-md border bg-transparent px-3 text-base focus-visible:ring-3 focus-visible:outline-none" />
			</div>
			<div class="grid grid-cols-2 gap-2">
				<Button type="submit" name="direction" value="in" variant={out ? 'outline' : 'default'} class="h-11 text-base" disabled={busy}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add</Button>
				<Button type="submit" name="direction" value="out" variant={out ? 'default' : 'outline'} class="h-11 text-base" disabled={busy}><Icon.StockOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Take out</Button>
			</div>
			<p class="text-muted-foreground text-sm">
				Add makes it <span class="text-foreground font-medium tabular-nums">{quantityText(after(1), unit)}</span>, Take out <span class="font-medium tabular-nums {after(-1) < 0 ? 'text-destructive' : 'text-foreground'}">{quantityText(after(-1), unit)}</span>. Parts used for a repair or project go in a logbook entry (or “Used for” on the part's page), so its list counts them.
			</p>
		</form>
	</Dialog.Content>
</Dialog.Root>
