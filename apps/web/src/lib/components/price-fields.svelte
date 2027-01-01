<!--
  What parts cost, in a form that adds them to the stock: the total paid for
  all of them, as on the receipt (with what that makes each, as it is typed),
  and the shop. The workshop's currency; while it has none, the first price
  chooses it here. Sends price, shop and (then) currency.
-->
<script lang="ts">
	import { page } from '$app/state';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { currencies, each, money, parseAmount } from '#lib/money.js';
	import { perUnit, quantityText } from '#lib/units.js';

	let {
		id,
		quantity,
		unit = 'pcs',
		price = $bindable(''),
		shop = $bindable(''),
		currency = '',
		note = '',
		required = false
	}: {
		/** makes the fields' ids unique on the page */
		id: string;
		/** how many the price is for; 0 when not known */
		quantity: number;
		unit?: string;
		price?: string;
		shop?: string;
		/** what was picked before (a refusal), or the currency a price already has */
		currency?: string;
		note?: string;
		/** the price must be said (correcting one) */
		required?: boolean;
	} = $props();

	const own = $derived<string>(page.data.workshop?.currency ?? '');
	let picked = $derived(currency);
	const code = $derived(own || picked);
	const amount = $derived(parseAmount(price));
</script>

<div class="space-y-1.5">
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for={`${id}-price`} class="text-sm" {required} optional={!required}>Total paid{own ? ` (${own})` : ''}</Label>
			<div class="flex gap-2">
				{#if !own}
					<select name="currency" aria-label="Currency" bind:value={picked} class="border-input bg-background h-11 w-24 shrink-0 rounded-md border px-2 text-base">
						<option value="">Currency</option>
						{#each currencies() as c (c.code)}<option value={c.code}>{c.label}</option>{/each}
					</select>
				{/if}
				<Input id={`${id}-price`} name="price" {required} bind:value={price} inputmode="decimal" autocomplete="off" maxlength={24} aria-describedby={`${id}-price-note`} class="h-11 min-w-0 text-base tabular-nums" />
			</div>
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-shop`} class="text-sm" optional>Shop</Label>
			<Input id={`${id}-shop`} name="shop" bind:value={shop} maxlength={120} autocomplete="off" class="h-11 text-base" />
		</div>
	</div>
	<p id={`${id}-price-note`} class="text-muted-foreground text-sm" aria-live="polite">
		{#if amount !== null && Number.isNaN(amount)}
			<span class="text-destructive">Enter an amount, like 20000 or 2.50.</span>
		{:else if amount !== null && code}
			<span class="text-foreground font-medium tabular-nums">{money({ amount, currency: code })}</span>{#if quantity > 0 && quantity !== 1}{' '}for {quantityText(quantity, unit)}: <span class="tabular-nums">{each(amount, quantity, code)}</span> {perUnit(unit)}{/if}
		{:else if amount !== null}
			Choose the currency. The workshop keeps it for the next prices.
		{:else}
			For all of them together, as on the receipt.{note ? ` ${note}` : ''}
		{/if}
	</p>
</div>
