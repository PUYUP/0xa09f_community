<!--
  One amount of money in a form, in the workshop's currency; while it has
  none, the first amount chooses it here (the workshop keeps it). Sends the
  amount as `name`, and currency then. What is typed is read back below.
-->
<script lang="ts">
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { currencies, money, parseAmount } from '#lib/money.js';
	import type { Money } from '#lib/server/api.js';

	let {
		id,
		name = 'amount',
		label,
		amount,
		required = false
	}: { id: string; name?: string; label: string; /** as it is now */ amount?: Money; required?: boolean } = $props();

	// An amount already there keeps its currency when it is changed.
	const own = $derived<string>(amount?.currency ?? page.data.workshop?.currency ?? '');
	let picked = $state('');
	const code = $derived(own || picked);
	let typed = $state(untrack(() => (amount ? String(amount.amount / 100) : '')));
	const value = $derived(parseAmount(typed));
</script>

<div class="space-y-1.5">
	<Label for={id} class="text-base" {required} optional={!required}>{label}{own ? ` (${own})` : ''}</Label>
	<div class="flex gap-2">
		{#if own}
			{#if amount}<input type="hidden" name="currency" value={amount.currency} />{/if}
		{:else}
			<select name="currency" aria-label="Currency" bind:value={picked} required={required || value !== null} class="border-input bg-background h-11 w-28 shrink-0 rounded-md border px-2 text-base">
				<option value="">Currency</option>
				{#each currencies() as c (c.code)}<option value={c.code}>{c.label}</option>{/each}
			</select>
		{/if}
		<Input {id} {name} {required} bind:value={typed} inputmode="decimal" autocomplete="off" maxlength={24} aria-describedby={`${id}-note`} class="h-11 min-w-0 text-base tabular-nums sm:max-w-60" />
	</div>
	<p id={`${id}-note`} class="text-sm {Number.isNaN(value) ? 'text-destructive' : 'text-muted-foreground tabular-nums'}" aria-live="polite">
		{#if Number.isNaN(value)}Enter an amount, like 20000 or 2.50.{:else if value !== null && code}{money({ amount: value!, currency: code })}{:else if value !== null}Choose the currency. The workshop keeps it for the next prices.{/if}
	</p>
</div>
