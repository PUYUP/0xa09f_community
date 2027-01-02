<!--
  The Costs tab of a repair or project (the workshop's people only): what it
  cost in all, against its budget; by kind (parts used from the stock are
  counted there by themselves) and by job, with the hours; then every cost
  entered by hand (added, changed, removed here; removing asks first) and the
  receipts bought for it.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import AmountField from '#lib/components/amount-field.svelte';
	import { jobLabel } from '#lib/assets.js';
	import { COST_KINDS, costKindOf, hoursText, openFirst, spentOf } from '#lib/jobs.js';
	import { money, sum, unpriced } from '#lib/money.js';
	import { boughtOn, localDay } from '#lib/receipts.js';
	import type { Asset, CostLine } from '#lib/server/api.js';
	import { examples } from '#lib/examples.js';

	let { asset: a, slug, self, form }: { asset: Asset; slug: string; /** the item's address */ self: string; form: Record<string, unknown> | null } = $props();

	const eg = examples();
	const c = $derived(a.costs!);
	const jobs = $derived(a.jobs ?? []);
	const word = $derived(jobLabel(a.kind).toLowerCase());
	const b = $derived(c.budget ? spentOf(c.budget, c.total) : undefined);
	const jobName = (id: number | undefined) => jobs.find((j) => j.id === id)?.name;
	const byJob = $derived(jobs.filter((j) => j.cost?.totals.length || j.cost?.unpriced || j.budget || j.minutes));
	const today = localDay();
	let editing = $state<CostLine | null>(null);
	let budgetOpen = $state(false);
	const error = $derived(String(form?.costError ?? ''));
	const errorFor = $derived(Number(form?.costFor ?? -1)); // 0: the new one

	type Sent = { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> };
	const closing = (close: () => void) => () => async ({ result, update }: Sent) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') close();
	};
</script>

{#snippet fields(id: string, l?: CostLine)}
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5">
			<Label for={`${id}-kind`} class="text-base" required>Kind</Label>
			<select id={`${id}-kind`} name="kind" required class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
				{#each COST_KINDS.filter((k) => k.own) as k (k.value)}<option value={k.value} selected={k.value === (l?.kind ?? 'part')}>{k.label}: {k.hint}</option>{/each}
			</select>
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-what`} class="text-base" required>What for</Label>
			<Input id={`${id}-what`} name="description" required maxlength={200} value={l?.description ?? ''} autocomplete="off" placeholder={eg.is.cost} class="h-11 text-base" />
		</div>
		<AmountField id={`${id}-amount`} label="Amount" amount={l?.cost} required />
		<div class="space-y-1.5">
			<Label for={`${id}-vendor`} class="text-base" optional>Paid to</Label>
			<Input id={`${id}-vendor`} name="vendor" maxlength={120} value={l?.vendor ?? ''} autocomplete="off" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-day`} class="text-base" required>Paid on</Label>
			<Input id={`${id}-day`} name="paid_on" type="date" required value={l?.paid_on ?? today} class="h-11 text-base" />
		</div>
		{#if jobs.length}
			<div class="space-y-1.5">
				<Label for={`${id}-job`} class="text-base" optional>Job</Label>
				<select id={`${id}-job`} name="job_id" class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
					<option value="0">No job in particular</option>
					{#each openFirst(jobs) as j (j.id)}<option value={j.id} selected={j.id === l?.job_id}>{j.name}</option>{/each}
				</select>
			</div>
		{/if}
	</div>
{/snippet}

<div class="space-y-8">
	<section class="space-y-3" aria-labelledby="costs-title">
		<div class="space-y-1">
			<h3 id="costs-title" class="text-lg font-semibold">Costs</h3>
			<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Private class="size-4 shrink-0" aria-hidden="true" />Only people in this workshop see this.</p>
		</div>
		<div class="rounded-lg border">
			<div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 px-3 py-3">
				<span class="text-base font-medium">Total</span>
				<span class="text-2xl font-semibold tabular-nums">{sum(c.total) || 'Nothing yet'}</span>
				{#if c.total.unpriced}<span class="text-muted-foreground w-full text-sm">Not counted: {unpriced(c.total)}. Add what you paid in the part's stock history.</span>{/if}
			</div>
			{#if c.budget && b}
				<div class="space-y-1.5 border-t px-3 py-3">
					<div class="bg-foreground/10 h-2 overflow-hidden rounded-full" role="progressbar" aria-label="Spent of the budget" aria-valuemin={0} aria-valuemax={100} aria-valuenow={b.percent}>
						<div class="h-full {b.over ? 'bg-destructive' : b.percent >= 90 ? 'bg-amber-500' : 'bg-primary'}" style:width={`${b.percent}%`}></div>
					</div>
					<p class="flex flex-wrap items-baseline justify-between gap-x-4 text-base tabular-nums">
						<span>{money(b.spent)} of {money(c.budget)}</span>
						<span class={b.over ? 'text-destructive font-medium' : 'text-muted-foreground'}>{b.over ? `${money({ ...b.left, amount: -b.left.amount })} over the budget` : `${money(b.left)} left`}</span>
					</p>
					{#if b.other}<p class="text-muted-foreground text-sm">What was paid in another currency is not in this.</p>{/if}
				</div>
			{/if}
			{#if a.can_edit}
				<button type="button" class="text-muted-foreground hover:text-foreground flex h-10 w-full items-center gap-1.5 border-t px-3 text-sm underline" onclick={() => (budgetOpen = true)}>
					{#if c.budget}<Icon.Edit class="size-4" aria-hidden="true" />Change the budget{:else}<Icon.Create class="size-4" aria-hidden="true" />Set a budget{/if}
				</button>
			{/if}
		</div>
	</section>

	{#if c.kinds.length}
		<section class="space-y-3" aria-labelledby="cost-kinds-title">
			<h3 id="cost-kinds-title" class="text-lg font-semibold">By kind</h3>
			<dl class="divide-y rounded-lg border">
				{#each c.kinds as k (k.kind)}
					{@const kind = costKindOf(k.kind)}
					<div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5 px-3 py-2.5 text-base">
						<dt class="flex items-center gap-2"><kind.icon class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />{kind.label}</dt>
						<dd class="font-medium tabular-nums">{sum(k.total) || 'No price yet'}</dd>
						{#if k.total.unpriced && k.total.totals.length}<dd class="text-muted-foreground w-full text-sm">Not counted: {unpriced(k.total)}.</dd>{/if}
					</div>
				{/each}
			</dl>
		</section>
	{/if}

	{#if byJob.length}
		<section class="space-y-3" aria-labelledby="cost-jobs-title">
			<h3 id="cost-jobs-title" class="text-lg font-semibold">By job</h3>
			<div class="overflow-x-auto rounded-lg border">
				<table class="w-full text-left text-base">
					<thead class="text-muted-foreground border-b text-sm">
						<tr><th class="px-3 py-2 font-medium">Job</th><th class="px-3 py-2 text-right font-medium">Time</th><th class="px-3 py-2 text-right font-medium">Budget</th><th class="px-3 py-2 text-right font-medium">Cost</th></tr>
					</thead>
					<tbody class="divide-y tabular-nums">
						{#each byJob as j (j.id)}
							{@const over = j.budget && spentOf(j.budget, j.cost).over}
							<tr>
								<th scope="row" class="px-3 py-2 font-normal"><a href={`${self}?tab=jobs#job-${j.id}`} class="underline">{j.name}</a></th>
								<td class="text-muted-foreground px-3 py-2 text-right whitespace-nowrap">{j.minutes ? hoursText(j.minutes) : ''}</td>
								<td class="text-muted-foreground px-3 py-2 text-right whitespace-nowrap">{j.budget ? money(j.budget) : ''}</td>
								<td class="px-3 py-2 text-right font-medium {over ? 'text-destructive' : ''}">{sum(j.cost)}{#if over}<span class="sr-only"> (over the budget)</span>{/if}</td>
							</tr>
						{/each}
						{#if c.no_job?.totals.length}
							<tr><th scope="row" class="text-muted-foreground px-3 py-2 font-normal">In no job</th><td></td><td></td><td class="px-3 py-2 text-right font-medium">{sum(c.no_job)}</td></tr>
						{/if}
					</tbody>
				</table>
			</div>
		</section>
	{/if}

	<section class="space-y-3" aria-labelledby="cost-lines-title">
		<div class="space-y-1">
			<h3 id="cost-lines-title" class="flex items-baseline gap-2 text-lg font-semibold">Entered by hand <span class="text-muted-foreground text-base font-normal">{c.lines.length}</span></h3>
			<p class="text-muted-foreground text-sm">Parts from the stock count by themselves once a logbook entry uses them: do not enter those again.</p>
		</div>
		{#if error && errorFor < 0}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
		{#if c.lines.length}
			<ul class="divide-y rounded-lg border">
				{#each c.lines as l (l.id)}
					{@const kind = costKindOf(l.kind)}
					<li class="p-3">
						<div class="flex items-start justify-between gap-4">
							<div class="min-w-0">
								<p class="text-base font-medium break-words">{l.description}</p>
								<p class="text-muted-foreground text-sm">{kind.label} · <span class="tabular-nums">{boughtOn(l.paid_on)}</span>{l.vendor ? ` · ${l.vendor}` : ''}{jobName(l.job_id) ? ` · ${jobName(l.job_id)}` : ''}{l.by ? ` · ${l.by}` : ''}</p>
							</div>
							<span class="shrink-0 text-base font-semibold tabular-nums {l.kind === 'money_back' ? 'text-green-700 dark:text-green-400' : ''}">{l.kind === 'money_back' ? '−' : ''}{money(l.cost)}</span>
						</div>
						{#if a.can_edit}
							<div class="mt-1 -ml-2 flex gap-1">
								<Button type="button" variant="ghost" class="h-9 px-2 text-sm" onclick={() => (editing = l)}><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Edit</Button>
								<form method="POST" action="?tab=costs&/deleteCost" use:enhance={() => async ({ update }) => update({ reset: false })}>
									<input type="hidden" name="cost_id" value={l.id} />
									<ConfirmSubmit title={`Remove “${l.description}”?`} description={`${money(l.cost)} is taken out of what this ${word} cost. This cannot be undone.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-9 px-2 text-sm">
										<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
									</ConfirmSubmit>
								</form>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
		{#if a.can_edit}
			<details class="rounded-lg border border-dashed p-3" open={errorFor === 0 || (!c.lines.length && !c.kinds.length)}>
				<summary class="flex min-h-8 cursor-pointer list-none items-center gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><Icon.Create class="size-5" aria-hidden="true" /> Add a cost</summary>
				{#key c.lines.length}
					<form method="POST" action="?tab=costs&/addCost" use:enhance={() => async ({ update }) => update({ reset: false })} class="mt-3 space-y-3">
						{#if error && errorFor === 0}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
						{@render fields('cost-new')}
						<div class="flex justify-end"><Button type="submit" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add cost</Button></div>
					</form>
				{/key}
			</details>
		{/if}
	</section>

	{#if c.receipts.length || a.can_edit}
		<section class="space-y-3" aria-labelledby="cost-receipts-title">
			<div class="space-y-1">
				<h3 id="cost-receipts-title" class="flex items-baseline gap-2 text-lg font-semibold">Receipts <span class="text-muted-foreground text-base font-normal">{c.receipts.length}</span></h3>
				<p class="text-muted-foreground text-sm">Bought for this {word}: the shipping counts here at once, each part once it is used.</p>
			</div>
			{#if c.receipts.length}
				<ul class="divide-y rounded-lg border">
					{#each c.receipts as r (r.id)}
						<li><a href={`/w/${slug}/receipts/${r.id}`} class="hover:bg-muted flex flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5 px-3 py-2.5 text-base no-underline">
							<span class="min-w-0"><span class="font-medium break-words">{r.shop || 'Receipt'}</span> <span class="text-muted-foreground text-sm tabular-nums">{boughtOn(r.bought_on)} · {r.parts} {r.parts === 1 ? 'part' : 'parts'}</span></span>
							{#if r.shipping}<span class="text-muted-foreground text-sm tabular-nums">{money(r.shipping)} shipping</span>{/if}
						</a></li>
					{/each}
				</ul>
			{/if}
			{#if a.can_edit}<Button href={`/w/${slug}/receipts/new?for=${a.id}`} variant="outline" class="h-11 text-base"><Icon.Receipt data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a receipt</Button>{/if}
		</section>
	{/if}
</div>

<Dialog.Root open={editing !== null} onOpenChange={(o) => !o && (editing = null)}>
	<Dialog.Content showCloseButton={false} class="max-h-[85svh] overflow-y-auto p-4 sm:max-w-xl">
		<Dialog.Header><Dialog.Title class="text-xl">Edit cost</Dialog.Title></Dialog.Header>
		{#if editing}
			<form method="POST" action="?tab=costs&/setCost" use:enhance={closing(() => (editing = null))} class="space-y-3">
				<input type="hidden" name="cost_id" value={editing.id} />
				{#if error && errorFor === editing.id}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				{@render fields(`cost-${editing.id}`, editing)}
				<Dialog.Footer>
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (editing = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={budgetOpen}>
	<Dialog.Content showCloseButton={false} class="p-4 sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Budget</Dialog.Title>
			<Dialog.Description class="text-base">What this {word} may cost in all. Leave it empty for none.</Dialog.Description>
		</Dialog.Header>
		<form method="POST" action="?tab=costs&/setBudget" use:enhance={closing(() => (budgetOpen = false))} class="space-y-3">
			{#if form?.budgetError}<Alert variant="destructive"><AlertDescription>{form.budgetError}</AlertDescription></Alert>{/if}
			<AmountField id="item-budget" name="budget" label="Budget" amount={c.budget} />
			<Dialog.Footer>
				<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (budgetOpen = false)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
				<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
