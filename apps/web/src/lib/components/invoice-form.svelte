<!--
  An invoice for a repair, or an estimate of what it is going to cost, added
  or changed: the customer and the device, the work, the parts (each with how
  many and the price for one), a discount and a note; an estimate's last day,
  an invoice's warranty. A new one starts from the repair: its owner, its
  service or jobs and its parts, at what they cost the workshop, which only
  this form shows; or an invoice from the approved estimate, as it says.
  Without JavaScript there are a few empty rows to fill in.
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
	import DayPicks from '#lib/components/day-picks.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import { MAX_INVOICE_LINES } from '#lib/limits.js';
	import { currencies, money, parseAmount } from '#lib/money.js';
	import { parseQuantity, perUnit, quantityText, timesPrice, UNIT_GROUPS } from '#lib/units.js';
	import { dayAfter, localDay } from '#lib/receipts.js';
	import type { Estimate, EstimateDraft, Invoice, InvoiceDraft } from '#lib/server/api.js';
	import type { InvoiceValues } from '#lib/server/invoice.js';
	import { examplesOf } from '#lib/examples.js';

	let {
		kind: what = 'invoice',
		invoice,
		draft,
		today = '',
		values,
		error = '',
		submitLabel,
		cancelHref
	}: {
		kind?: 'invoice' | 'estimate';
		/** changing this one; absent when adding */
		invoice?: Invoice | Estimate;
		/** adding: what the repair fills in */
		draft?: InvoiceDraft | EstimateDraft;
		/** adding: the day to start with */
		today?: string;
		/** what was typed, after a refusal */
		values?: InvoiceValues;
		error?: string;
		submitLabel: string;
		cancelHref: string;
	} = $props();

	/** How long a new estimate stands, unless another day is chosen. */
	const VALID_DAYS = 30;
	type Row = { key: number; kind: 'work' | 'part'; text: string; qty: string | number; unit: string; price: string; cost: number | null };
	let nextKey = 0;
	const typed = (amount: number | null) => (amount === null ? '' : String(amount / 100));
	const row = (kind: Row['kind'], text = '', qty: number | string = 1, unit = '', price = '', cost: number | null = null): Row => ({ key: nextKey++, kind, text, qty, unit, price, cost });

	const start = untrack(() => {
		const c = invoice?.customer ?? draft?.customer;
		const agreed: Partial<InvoiceDraft> = draft && 'estimate' in draft ? draft : {}; // the estimate an invoice is made from
		const discount = invoice?.discount ?? agreed.discount;
		return (
			values ?? {
				name: c?.name ?? '',
				contact: c?.contact ?? '',
				address: c?.address ?? '',
				item: invoice?.item ?? draft?.item ?? '',
				issued_on: invoice?.issued_on ?? today,
				currency: '',
				discount: discount ? typed(discount) : '',
				note: invoice?.note ?? agreed.note ?? '',
				valid_until: invoice && 'valid_until' in invoice ? invoice.valid_until : invoice ? '' : dayAfter(today, { days: VALID_DAYS }),
				warranty_until: (invoice && 'warranty_until' in invoice && invoice.warranty_until) || '',
				warranty_note: (invoice && 'warranty_note' in invoice && invoice.warranty_note) || ''
			}
		);
	});
	let issuedOn = $state(start.issued_on);
	let validUntil = $state(start.valid_until);
	let warrantyUntil = $state(start.warranty_until);
	let picked = $state(start.currency);
	let discount = $state(start.discount);
	let rows = $state<Row[]>(
		untrack(() => {
			const from = values
				? values.lines.map((l) => row(l.kind, l.text, l.qty, l.unit, l.price, /^\d+$/.test(l.cost) ? Number(l.cost) : null))
				: invoice
					? invoice.lines.map((l) => row(l.kind, l.description, l.quantity, l.unit, typed(l.unit_price)))
					: (draft?.lines ?? []).map((l) => row(l.kind, l.description, l.quantity, l.unit, typed(l.unit_price ?? l.cost_each), l.cost_each));
			// A new one has a line for the work, to fill in.
			if (!invoice && !from.some((r) => r.kind === 'work')) from.unshift(row('work'));
			return from;
		})
	);
	let saving = $state(false);

	// The day where the reader is (the server only knows its own).
	onMount(() => {
		if (invoice || values) return;
		issuedOn = localDay();
		validUntil = dayAfter(issuedOn, { days: VALID_DAYS });
	});

	// The hours in the logbook, to bill by the hour: a line for each job.
	const hours = $derived((draft && 'hours' in draft && draft.hours) || []);
	const worked = $derived(Math.round(hours.reduce((n, h) => n + h.hours, 0) * 100) / 100);
	let hoursAdded = $state(false);
	// Agreed beforehand: the hours are only said, or the same work is charged twice.
	const agreedOn = $derived(!!draft && 'estimate' in draft && !!draft.estimate);
	const offerHours = $derived(worked > 0 && !hoursAdded && !agreedOn);
	function addHours() {
		hoursAdded = true;
		const room = MAX_INVOICE_LINES - rows.length;
		// A line for the work left empty makes place for them.
		rows = [...rows.filter((r) => r.kind !== 'work' || r.text.trim() || r.price.trim()), ...hours.slice(0, room).map((h) => row('work', h.job || 'Work', h.hours, 'h'))];
	}

	const own = $derived<string>(invoice?.currency || page.data.workshop?.currency || '');
	const code = $derived(own || picked);
	const amountOf = (r: Row) => {
		const price = parseAmount(r.price);
		const n = parseQuantity(r.qty);
		return price === null || Number.isNaN(price) || !n ? null : timesPrice(price, n);
	};
	const subtotal = $derived(rows.reduce((n, r) => n + (amountOf(r) ?? 0), 0));
	const off = $derived(parseAmount(discount));
	const total = $derived(subtotal - (off || 0));
	const GROUPS = $derived([
		{ kind: 'work', title: 'Work', hint: what === 'estimate' ? 'What you are going to do, for example recapping or calibration.' : 'What you did, for example recapping or calibration.', add: 'Add work', label: what === 'estimate' ? 'What will be done' : 'What was done', icon: Icon.Service },
		{ kind: 'part', title: 'Parts', hint: `Your price to the customer. What a part cost you is shown here only, never on the ${what}.`, add: 'Add a part', label: 'Part', icon: Icon.Part }
	] as const);

	const unitClass = 'border-input bg-background h-11 w-full rounded-md border px-2 text-base';
	let removing = $state<Row | null>(null);
	const drop = (r: Row | null) => (rows = rows.filter((x) => x.key !== r?.key));
	// A row with nothing in it just goes; anything typed asks first.
	const remove = (r: Row) => (r.text.trim() || r.price.trim() ? (removing = r) : drop(r));
</script>

<!-- Work is billed by the hour or as one job; parts in the units of the stock. -->
{#snippet units(kind: 'work' | 'part', now: string)}
	<option value="">{kind === 'work' ? 'job' : 'pcs'}</option>
	{#if kind === 'work' || now === 'h'}<option value="h">hours</option>{/if}
	{#if kind === 'part' || (now && now !== 'h')}
		{#each UNIT_GROUPS as g (g.title)}<optgroup label={g.title}>{#each g.units as u (u.value)}{#if u.value !== 'pcs'}<option value={u.value}>{u.label}</option>{/if}{/each}</optgroup>{/each}
	{/if}
{/snippet}

{#snippet fields(kind: 'work' | 'part', label: string, id: string, r?: Row)}
	<input type="hidden" name="line_kind" value={kind} />
	<input type="hidden" name="line_cost" value={r?.cost ?? ''} />
	<div class="space-y-1">
		<Label for={`text-${id}`} class="text-sm" required={!!r}>{label}</Label>
		{#if r}<Input id={`text-${id}`} name="line_text" bind:value={r.text} required={!!r.price.trim()} maxlength={200} autocomplete="off" class="h-11 text-base" />
		{:else}<Input id={`text-${id}`} name="line_text" maxlength={200} class="h-11 text-base" />{/if}
	</div>
	<!-- Phones: the price on a row of its own, with room for millions. -->
	<div class="grid grid-cols-2 gap-3 sm:max-w-lg sm:grid-cols-[6rem_6rem_1fr]">
		<div class="space-y-1">
			<Label for={`qty-${id}`} class="text-sm" required={!!r}>Quantity</Label>
			{#if r}<Input id={`qty-${id}`} name="line_qty" type="number" required min={0.001} max={10000} step={0.001} inputmode="decimal" bind:value={r.qty} class="h-11 text-base tabular-nums" />
			{:else}<Input id={`qty-${id}`} name="line_qty" type="number" min={0.001} max={10000} step={0.001} value="1" class="h-11 text-base tabular-nums" />{/if}
		</div>
		<div class="space-y-1">
			<Label for={`unit-${id}`} class="text-sm">Unit</Label>
			{#if r}<select id={`unit-${id}`} name="line_unit" bind:value={r.unit} class={unitClass}>{@render units(kind, r.unit)}</select>
			{:else}<select id={`unit-${id}`} name="line_unit" class={unitClass}>{@render units(kind, '')}</select>{/if}
		</div>
		<div class="col-span-2 space-y-1 sm:col-span-1">
			<Label for={`price-${id}`} class="text-sm" required={!!r}>{r?.unit ? `Price ${perUnit(r.unit)}` : 'Price for one'}{code ? ` (${code})` : ''}</Label>
			{#if r}<Input id={`price-${id}`} name="line_price" bind:value={r.price} required={!!r.text.trim()} inputmode="decimal" autocomplete="off" maxlength={24} class="h-11 text-base tabular-nums" />
			{:else}<Input id={`price-${id}`} name="line_price" inputmode="decimal" maxlength={24} class="h-11 text-base tabular-nums" />{/if}
		</div>
	</div>
{/snippet}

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
			<Label for="customer-name" class="text-base" required>Customer</Label>
			<Input id="customer-name" name="customer_name" required value={start.name} maxlength={120} autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for="customer-contact" class="text-base" optional>Phone or email</Label>
			<Input id="customer-contact" name="customer_contact" value={start.contact} maxlength={200} autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label for="customer-address" class="text-base" optional>Address</Label>
			<Textarea id="customer-address" name="customer_address" rows={2} maxlength={500} value={start.address} class="text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for="invoice-item" class="text-base" optional>{(invoice ?? draft)?.field === 'vehicle' ? 'Vehicle' : 'Device'}</Label>
			<Input id="invoice-item" name="item" value={start.item} maxlength={300} autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for="issued-on" class="text-base" required>Date</Label>
			<Input id="issued-on" name="issued_on" type="date" required bind:value={issuedOn} class="h-11 text-base" />
		</div>
		{#if !own}
			<div class="space-y-1.5 sm:col-span-2">
				<Label for="invoice-currency" class="text-base" required>Currency</Label>
				<select id="invoice-currency" name="currency" bind:value={picked} required class="border-input bg-background h-11 w-full rounded-md border px-2 text-base sm:max-w-80">
					<option value="">Choose a currency</option>
					{#each currencies() as c (c.code)}<option value={c.code}>{c.label}</option>{/each}
				</select>
				<p class="text-muted-foreground text-sm">The workshop keeps it for the next prices.</p>
			</div>
		{/if}
	</div>

	{#each GROUPS as g (g.kind)}
		{@const mine = rows.filter((r) => r.kind === g.kind)}
		<section class="space-y-3" aria-labelledby={`invoice-${g.kind}`}>
			<div class="space-y-0.5">
				<h3 id={`invoice-${g.kind}`} class="text-base font-medium">{g.title}</h3>
				<p class="text-muted-foreground text-sm">{g.hint}</p>
			</div>
			{#if mine.length}
				<ul class="divide-y rounded-lg border" aria-label={g.title}>
					{#each mine as r (r.key)}
						{@const amount = amountOf(r)}
						{@const wrong = Number.isNaN(parseAmount(r.price))}
						<li class="space-y-2 p-3">
							{@render fields(g.kind, g.label, String(r.key), r)}
							<div class="flex min-h-9 flex-wrap items-center justify-between gap-x-3">
								<p class="text-muted-foreground text-sm tabular-nums" aria-live="polite">
									{#if wrong}<span class="text-destructive">Enter an amount, like 20000 or 2.50.</span>
									{:else if amount !== null && code}<span class="text-foreground font-medium">{money({ amount, currency: code })}</span>{/if}
									{#if r.cost !== null && code}{!wrong && amount !== null ? ' · ' : ''}cost you {money({ amount: r.cost, currency: code })} {perUnit(r.unit)}{/if}
								</p>
								<Button type="button" variant="ghost" class="text-destructive -mr-2 h-9 shrink-0 px-2 text-sm" onclick={() => remove(r)}>
									<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
								</Button>
							</div>
						</li>
					{/each}
				</ul>
			{/if}
			{#if g.kind === 'work' && worked && agreedOn}<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Clock class="size-4 shrink-0" aria-hidden="true" />The logbook has {quantityText(worked, 'h')} on this repair.</p>{/if}
			<div class="grid gap-2 {g.kind === 'work' && offerHours ? 'sm:grid-cols-2' : ''}">
				<Button type="button" variant="outline" class="h-11 w-full text-base" disabled={rows.length >= MAX_INVOICE_LINES} onclick={() => rows.push(row(g.kind))}>
					<g.icon data-icon="inline-start" class="size-4" aria-hidden="true" /> {g.add}
				</Button>
				{#if g.kind === 'work' && offerHours}
					<Button type="button" variant="outline" class="h-11 w-full text-base" disabled={rows.length >= MAX_INVOICE_LINES} onclick={addHours}>
						<Icon.Clock data-icon="inline-start" class="size-4" aria-hidden="true" /> Add {quantityText(worked, 'h')} from the logbook
					</Button>
				{/if}
			</div>
			<noscript>
				<div class="space-y-3 rounded-lg border p-3">
					{#each [1, 2, 3] as n (n)}{@render fields(g.kind, `${g.label} (more, optional)`, `${g.kind}-more-${n}`)}{/each}
				</div>
			</noscript>
		</section>
	{/each}

	<div class="space-y-1.5 sm:max-w-xs">
		<Label for="invoice-discount" class="text-base" optional>Discount{code ? ` (${code})` : ''}</Label>
		<Input id="invoice-discount" name="discount" bind:value={discount} inputmode="decimal" autocomplete="off" maxlength={24} class="h-11 text-base tabular-nums" />
		{#if Number.isNaN(off)}<p class="text-destructive text-sm">Enter an amount, like 20000 or 2.50.</p>
		{:else if total < 0}<p class="text-destructive text-sm">That is more than the lines come to.</p>{/if}
	</div>

	{#if what === 'estimate'}
		<DayPicks id="valid-until" name="valid_until" label="Valid until" from={issuedOn} bind:value={validUntil} lengths={[{ label: '14 days', days: 14 }, { label: '30 days', days: 30 }, { label: '3 months', months: 3 }]} />
	{:else}
		<fieldset class="space-y-3 rounded-lg border p-3">
			<legend class="flex items-center gap-1.5 px-1 text-base font-medium"><Icon.Warranty class="text-muted-foreground size-5" aria-hidden="true" />Warranty</legend>
			<DayPicks id="warranty-until" name="warranty_until" label="Until" from={issuedOn} bind:value={warrantyUntil} lengths={[{ label: '30 days', days: 30 }, { label: '3 months', months: 3 }, { label: '6 months', months: 6 }, { label: '1 year', months: 12 }]} />
			<div class="space-y-1.5">
				<Label for="warranty-note" class="text-base" optional>What it covers</Label>
				<Textarea id="warranty-note" name="warranty_note" rows={2} maxlength={500} value={start.warranty_note} placeholder={examplesOf((invoice ?? draft)?.field).invoiceLeftOut} class="text-base" />
			</div>
		</fieldset>
	{/if}

	<div class="space-y-1.5">
		<Label for="invoice-note" class="text-base" optional>Note</Label>
		<Textarea id="invoice-note" name="note" rows={2} maxlength={2000} value={start.note} placeholder={what === 'estimate' ? 'How long it takes, what could still change…' : 'How to pay, when to pick it up…'} class="text-base" />
	</div>

	{#if code}
		<p class="flex items-baseline justify-between gap-4 rounded-lg border px-3 py-2.5" aria-live="polite">
			<span class="text-base font-medium">Total</span>
			<span class="text-lg font-semibold tabular-nums">{money({ amount: Math.max(total, 0), currency: code })}</span>
		</p>
	{/if}

	<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
		<Button href={cancelHref} variant="ghost" class="h-11 text-base"><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
		<Button type="submit" class="h-11 text-base" disabled={saving}><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {saving ? 'Saving…' : submitLabel}</Button>
	</div>
</form>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.text || 'this line'}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off this {what}; nothing has been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={() => { drop(removing); removing = null; }}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
