<!--
  What goes to a specialist: who has it, what they do, until when, and every
  part that went, so that each can be ticked off when it is back. Bags are
  ticked; what is in no bag (the crankcase itself) is a line of its own.
-->
<script lang="ts">
	import { untrack } from 'svelte';
	import AmountField from '#lib/components/amount-field.svelte';
	import DayPicks from '#lib/components/day-picks.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { openFirst } from '#lib/jobs.js';
	import { localDay } from '#lib/receipts.js';
	import { whereOn, type Bag, type SentOut } from '#lib/vehicle/bags.js';
	import type { Asset } from '#lib/server/api.js';

	let {
		asset: a,
		sent,
		bags,
		shops = [],
		chosen = [],
		error = ''
	}: {
		asset: Asset;
		/** the one being changed */
		sent?: SentOut;
		/** the bags that could go: off the vehicle, and not out */
		bags: Bag[];
		/** who had something before: name and how to reach them */
		shops?: { shop: string; contact: string }[];
		/** ticked from the start */
		chosen?: number[];
		error?: string;
	} = $props();

	type Line = { key: number; id: number; bag: number; number?: number; name: string; quantity: string };
	let next = 0;
	const line = (o: Partial<Line> = {}): Line => ({ key: next++, id: 0, bag: 0, name: '', quantity: '1', ...o });
	let lines = $state<Line[]>(untrack(() => (sent ? sent.parts.map((p) => line({ id: p.id, bag: p.bag_id ?? 0, number: p.bag, name: p.name, quantity: String(p.quantity) })) : [])));
	let ticked = $state<number[]>(untrack(() => chosen));
	let q = $state('');
	const words = $derived(q.toLowerCase().split(/\s+/).filter(Boolean));
	// Those ticked always stay in the list: otherwise the form would not send them.
	const shown = $derived(bags.filter((b) => ticked.includes(b.id) || words.every((w) => `${b.number} ${b.name} ${whereOn(b)} ${b.stored_at ?? ''}`.toLowerCase().includes(w))));
	let sentOn = $state(untrack(() => sent?.sent_on ?? localDay()));
	let promised = $state(untrack(() => sent?.promised_on ?? ''));
	let shop = $state(untrack(() => sent?.shop ?? ''));
	let contact = $state(untrack(() => sent?.contact ?? ''));
	const jobs = $derived(openFirst(a.jobs));
	// Someone who had parts before: how to reach them is known.
	function known() {
		const k = shops.find((s) => s.shop.toLowerCase() === shop.trim().toLowerCase());
		if (k && !contact.trim()) contact = k.contact;
	}
	const none = $derived(!ticked.length && !lines.some((l) => l.name.trim()));
</script>

<div class="space-y-5">
	<RequiredNote />
	{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for="sent-shop" class="text-base" required>Who has it</Label>
			<Input id="sent-shop" name="shop" required maxlength={120} bind:value={shop} onchange={known} list="sent-shops" autocomplete="off" placeholder="Chrome Works" class="h-11 text-base" />
			<datalist id="sent-shops">{#each shops as s (s.shop)}<option value={s.shop}></option>{/each}</datalist>
		</div>
		<div class="space-y-1.5">
			<Label for="sent-contact" class="text-base" optional>Phone or email</Label>
			<Input id="sent-contact" name="contact" maxlength={200} bind:value={contact} autocomplete="off" class="h-11 text-base" />
		</div>
	</div>
	<div class="space-y-1.5">
		<Label for="sent-work" class="text-base" required>What they do with it</Label>
		<Input id="sent-work" name="work" required maxlength={500} value={sent?.work ?? ''} autocomplete="off" placeholder="Strip and chrome, three layers" class="h-11 text-base" />
	</div>

	<fieldset class="space-y-3">
		<legend class="mb-1 text-base font-medium">What went <span class="text-destructive font-semibold" aria-hidden="true">*</span><span class="sr-only">(required)</span></legend>
		<p class="text-muted-foreground text-sm">Everything that left: each is ticked off when it is back, so nothing is forgotten there.</p>
		{#if bags.length}
			{#if bags.length > 8}
				<div class="relative">
					<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
					<Input type="search" bind:value={q} maxlength={100} aria-label="Find a bag" placeholder="Number, name or place" class="h-11 pl-10 text-base" />
				</div>
			{/if}
			<ul class="max-h-80 divide-y overflow-y-auto rounded-lg border" aria-label="Bags">
				{#each shown as b (b.id)}
					<li>
						<label class="hover:bg-muted flex min-h-11 cursor-pointer items-center gap-3 px-3 py-2">
							<input type="checkbox" name="bag_id" value={b.id} bind:group={ticked} class="size-5 shrink-0" />
							<span class="min-w-0 text-base"><span class="font-mono font-semibold tabular-nums">{b.number}</span> <span class="break-words">{b.name}</span>{#if whereOn(b)}<span class="text-muted-foreground text-sm">{` · ${whereOn(b)}`}</span>{/if}</span>
						</label>
					</li>
				{:else}
					<li class="text-muted-foreground px-3 py-3 text-base">No bag like that.</li>
				{/each}
			</ul>
		{/if}
		{#if lines.length}
			<ul class="space-y-2" aria-label="Other parts">
				{#each lines as l, i (l.key)}
					<li class="flex items-center gap-2">
						<input type="hidden" name="line_id" value={l.id} /><input type="hidden" name="line_bag" value={l.bag} />
						{#if l.bag}
							<input type="hidden" name="line_name" value={l.name} />
							<span class="min-w-0 flex-1 text-base break-words"><span class="font-mono font-semibold tabular-nums">{l.number}</span> {l.name}</span>
							<input type="hidden" name="line_quantity" value={l.quantity} />
						{:else}
							<Input name="line_name" bind:value={l.name} maxlength={120} autocomplete="off" aria-label={`Part ${i + 1}`} placeholder="Cylinder block" class="h-11 min-w-0 flex-1 text-base" />
							<Input name="line_quantity" bind:value={l.quantity} inputmode="numeric" pattern={'[0-9]{1,5}'} maxlength={5} aria-label={`How many of part ${i + 1}`} class="h-11 w-16 text-center text-base tabular-nums" />
						{/if}
						<Button type="button" variant="ghost" class="text-destructive h-11 shrink-0 gap-1 px-2 text-sm" aria-label={`Take ${l.name || `part ${i + 1}`} off the list`} onclick={() => (lines = lines.filter((x) => x.key !== l.key))}><Icon.Delete class="size-5" aria-hidden="true" /><span class="max-sm:sr-only">Remove</span></Button>
					</li>
				{/each}
			</ul>
		{/if}
		<Button type="button" variant="outline" class="h-10 text-base" onclick={() => lines.push(line())}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {bags.length ? 'Add something that is in no bag' : 'Add a part'}</Button>
		{#if none}<p class="text-muted-foreground text-sm">Nothing chosen yet.</p>{/if}
	</fieldset>

	<div class="grid items-start gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for="sent-on" class="text-base" required>Went on</Label>
			<Input id="sent-on" name="sent_on" type="date" required max={localDay()} bind:value={sentOn} class="h-11 text-base sm:max-w-56" />
		</div>
		<DayPicks id="sent-promised" name="promised_on" label="Promised for" from={sentOn} bind:value={promised} lengths={[{ label: '1 week', days: 7 }, { label: '2 weeks', days: 14 }, { label: '1 month', months: 1 }, { label: '3 months', months: 3 }]} />
		<div class="space-y-1">
			<AmountField id="sent-amount" label="What it costs" amount={sent?.cost} />
			<p class="text-muted-foreground text-sm">Counts among the costs, as outside work. Add it later when the bill comes.</p>
		</div>
		{#if jobs.length}
			<div class="space-y-1.5">
				<Label for="sent-job" class="text-base" optional>Job</Label>
				<select id="sent-job" name="job_id" class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
					<option value="0">No job in particular</option>
					{#each jobs as j (j.id)}<option value={j.id} selected={j.id === sent?.job?.id}>{j.name}</option>{/each}
				</select>
			</div>
		{/if}
	</div>
	<div class="space-y-1.5">
		<Label for="sent-note" class="text-base" optional>Note</Label>
		<Textarea id="sent-note" name="note" rows={2} maxlength={1000} value={sent?.note ?? ''} placeholder="What was agreed, and the condition it went in" class="text-base" />
	</div>
</div>
