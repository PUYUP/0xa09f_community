<!--
  A receipt, added or changed: the shop and the day, the parts (each with how
  many and what was paid for them together), shipping, and for a new one its
  photos and PDFs. The total follows as it is typed. Parts are picked in the
  dialog of the logbook (needs JavaScript); what is there already can be
  changed without it.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { onMount, untrack } from 'svelte';
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import DevicePicker from '#lib/components/device-picker.svelte';
	import PartsPicker from '#lib/components/parts-picker.svelte';
	import ReceiptFiles, { type ReceiptUpload } from '#lib/components/receipt-files.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import { MAX_RECEIPT_LINES } from '#lib/limits.js';
	import { localDay } from '#lib/receipts.js';
	import { pickedPart, type PickedPart } from '#lib/picked-parts.js';
	import { numberBox, perUnit, quantityText, round3, unitLabel } from '#lib/units.js';
	import { currencies, each, money, parseAmount } from '#lib/money.js';
	import type { Receipt, ShoppingItem } from '#lib/server/api.js';
	import type { BoughtFor, ReceiptValues } from '#lib/server/receipt-form.js';

	let {
		slug,
		receipt,
		values,
		error = '',
		toBuy = [],
		boughtFor = null,
		today = '',
		submitLabel,
		cancelHref
	}: {
		slug: string;
		/** changing this one; absent when adding */
		receipt?: Receipt;
		/** what was typed, after a refusal */
		values?: ReceiptValues;
		error?: string;
		/** the shopping list: its parts come first in the dialog */
		toBuy?: ShoppingItem[];
		/** adding: the repair or project it was opened from */
		boughtFor?: BoughtFor | null;
		/** adding: the day to start with */
		today?: string;
		submitLabel: string;
		cancelHref: string;
	} = $props();

	let item = $state(untrack(() => values?.for ?? (receipt?.for ? { ...receipt.for, status: '' } : boughtFor)));
	const typed = (amount?: number) => (amount === undefined ? '' : String(amount / 100));
	let shop = $state(untrack(() => values?.shop ?? receipt?.shop ?? ''));
	let boughtOn = $state(untrack(() => values?.bought_on ?? receipt?.bought_on ?? today));
	let note = $state(untrack(() => values?.note ?? receipt?.note ?? ''));
	let shipping = $state(untrack(() => values?.shipping ?? typed(receipt?.shipping?.amount)));
	let picked = $state(untrack(() => values?.currency ?? ''));
	let lines = $state<PickedPart[]>(
		untrack(() => values?.lines ?? receipt?.lines.map((l) => pickedPart({ id: l.part_id, name: l.part_name, stock: l.stock, unit: l.unit, was: l.quantity, qty: l.quantity, price: typed(l.cost?.amount) })) ?? [])
	);
	let uploads = $state<ReceiptUpload[]>(untrack(() => values?.files.map((f, i) => ({ id: -1 - i, name: f.name, size: 0, progress: 100, key: f.key })) ?? []));
	let saving = $state(false);

	// The day where the reader is (the server only knows its own).
	onMount(() => {
		if (receipt || values) return;
		boughtOn = localDay();
	});

	const own = $derived<string>(receipt?.currency || page.data.workshop?.currency || '');
	const code = $derived(own || picked);
	const amounts = $derived(lines.map((l) => parseAmount(l.price ?? '')));
	const ship = $derived(parseAmount(shipping));
	const priced = $derived(ship !== null || amounts.some((a) => a !== null));
	const total = $derived([...amounts, ship].reduce<number>((n, a) => n + (a || 0), receipt?.gone_cost?.amount ?? 0));
	const without = $derived(amounts.filter((a) => a === null).length);
	const uploading = $derived(uploads.some((u) => !u.key && !u.error));
	const needed = $derived(toBuy.map((i) => ({ part_id: i.part_id, part_name: i.part_name, needed: i.to_buy, used: 0, stock: i.stock, unit: i.unit })));

	let removing = $state<PickedPart | null>(null);
	function remove() {
		lines = lines.filter((l) => l.id !== removing?.id);
		removing = null;
	}
</script>

<form
	method="POST"
	action="?/save"
	class="space-y-6"
	use:enhance={() => {
		saving = true;
		return async ({ update }) => {
			await update({ reset: false });
			saving = false;
		};
	}}
>
	{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
	<RequiredNote />

	<div class="grid gap-4 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for="receipt-shop" class="text-base" optional>Shop</Label>
			<Input id="receipt-shop" name="shop" bind:value={shop} maxlength={120} autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for="receipt-day" class="text-base" required>Bought on</Label>
			<Input id="receipt-day" name="bought_on" type="date" required bind:value={boughtOn} class="h-11 text-base" />
		</div>
		{#if !own}
			<div class="space-y-1.5 sm:col-span-2">
				<Label for="receipt-currency" class="text-base" required={priced} optional={!priced}>Currency</Label>
				<select id="receipt-currency" name="currency" bind:value={picked} required={priced} class="border-input bg-background h-11 w-full rounded-md border px-2 text-base sm:max-w-80">
					<option value="">Choose a currency</option>
					{#each currencies() as c (c.code)}<option value={c.code}>{c.label}</option>{/each}
				</select>
				<p class="text-muted-foreground text-sm">The workshop keeps it for the next prices.</p>
			</div>
		{/if}
	</div>

	<div class="space-y-1.5">
		<Label for="receipt-for" class="text-base" optional>Bought for</Label>
		<DevicePicker {slug} id="receipt-for" name="for_id" title="Bought for" description="Which repair or project was this bought for? Its costs then count the shipping; each part counts once it is used." bind:chosen={item} />
		<input type="hidden" name="for_name" value={item?.name ?? ''} />
		<input type="hidden" name="for_kind" value={item?.kind ?? ''} />
		<input type="hidden" name="for_vehicle" value={item?.vehicle_type ?? ''} />
	</div>

	<section class="space-y-3" aria-labelledby="receipt-parts-title">
		<div class="space-y-0.5">
			<h3 id="receipt-parts-title" class="text-base font-medium">Parts <span class="text-destructive" aria-hidden="true">*</span></h3>
			<p class="text-muted-foreground text-sm">{receipt ? '' : 'They go into the stock when you save. '}The price is for all of that part together, as on the receipt.</p>
		</div>
		{#if lines.length}
			<ul class="divide-y rounded-lg border" aria-label="Parts on this receipt">
				{#each lines as l, i (l.id)}
					{@const amount = amounts[i]}
					{@const box = numberBox(l.unit)}
					<li class="space-y-2 p-3">
						<input type="hidden" name="part_id" value={l.id} />
						<input type="hidden" name="part_name" value={l.name} />
						<input type="hidden" name="part_stock" value={l.stock} />
						<input type="hidden" name="part_was" value={l.was ?? 0} />
						<input type="hidden" name="part_unit" value={l.unit} />
						<div class="flex items-start justify-between gap-3">
							<div class="min-w-0">
								<p class="text-base font-medium break-words">{l.name}</p>
								<p class="text-muted-foreground text-sm tabular-nums">{quantityText(round3(l.stock - (l.was ?? 0) + (Number(l.qty) || 0)), l.unit)} in stock after this</p>
							</div>
							<Button type="button" variant="ghost" class="text-destructive -mr-2 h-9 shrink-0 px-2 text-sm" onclick={() => (removing = l)}>
								<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
							</Button>
						</div>
						<div class="grid grid-cols-[6rem_1fr] gap-3 sm:max-w-md">
							<div class="space-y-1">
								<Label for={`qty-${l.id}`} class="text-sm" required>Quantity{l.unit === 'pcs' ? '' : ` (${unitLabel(l.unit)})`}</Label>
								<Input id={`qty-${l.id}`} name="part_qty" type="number" required min={box.min} max={10000} step={box.step} inputmode={box.inputmode} bind:value={l.qty} class="h-11 text-base tabular-nums" />
							</div>
							<div class="space-y-1">
								<Label for={`price-${l.id}`} class="text-sm" optional>Total paid{code ? ` (${code})` : ''}</Label>
								<Input id={`price-${l.id}`} name="part_price" bind:value={l.price} inputmode="decimal" autocomplete="off" maxlength={24} class="h-11 text-base tabular-nums" />
							</div>
						</div>
						{#if amount !== null && Number.isNaN(amount)}
							<p class="text-destructive text-sm" aria-live="polite">Enter an amount, like 20000 or 2.50.</p>
						{:else if amount && code && l.qty > 0 && l.qty !== 1}
							<p class="text-muted-foreground text-sm tabular-nums" aria-live="polite">{each(amount, l.qty, code)} {perUnit(l.unit)}</p>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
		<PartsPicker {slug} bind:picked={lines} {needed} neededLabel="On the shopping list" purpose="bought" max={MAX_RECEIPT_LINES} buttonId="receipt-parts" buttonLabel={lines.length ? 'Add more parts' : 'Add parts'} />
		<noscript><p class="text-muted-foreground text-sm">Adding parts to a receipt needs JavaScript. Without it, add each part to the stock on its own page.</p></noscript>
	</section>

	<div class="space-y-1.5 sm:max-w-xs">
		<Label for="receipt-shipping" class="text-base" optional>Shipping and other costs{code ? ` (${code})` : ''}</Label>
		<Input id="receipt-shipping" name="shipping" bind:value={shipping} inputmode="decimal" autocomplete="off" maxlength={24} aria-describedby="receipt-shipping-note" class="h-11 text-base tabular-nums" />
		<p id="receipt-shipping-note" class="text-sm {Number.isNaN(ship) ? 'text-destructive' : 'text-muted-foreground'}">
			{Number.isNaN(ship) ? 'Enter an amount, like 20000 or 2.50.' : 'Counts in the total, not in what each part cost.'}
		</p>
	</div>

	{#if !receipt}
		<section class="space-y-2" aria-labelledby="receipt-files-title">
			<h3 id="receipt-files-title" class="text-base font-medium">Photo or PDF <span class="text-muted-foreground font-normal">(optional)</span></h3>
			<ReceiptFiles {slug} bind:uploads />
		</section>
	{/if}

	<div class="space-y-1.5">
		<Label for="receipt-note" class="text-base" optional>Note</Label>
		<Textarea id="receipt-note" name="note" rows={2} maxlength={2000} bind:value={note} class="text-base" />
	</div>

	{#if priced && code}
		<p class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 rounded-lg border px-3 py-2.5" aria-live="polite">
			<span class="text-base font-medium">Total</span>
			<span class="text-lg font-semibold tabular-nums">{money({ amount: total, currency: code })}</span>
			{#if without}<span class="text-muted-foreground w-full text-sm">Not counted: {without} {without === 1 ? 'part' : 'parts'} without a price.</span>{/if}
		</p>
	{/if}

	<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
		<Button href={cancelHref} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
		<Button type="submit" class="h-11 text-base" disabled={uploading || saving}><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {uploading ? 'Uploading…' : saving ? 'Saving…' : submitLabel}</Button>
	</div>
</form>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.name}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off this receipt; {removing?.was ? `when you save, its ${quantityText(removing.was, removing.unit)} leave the stock again.` : 'nothing has been saved yet.'}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
