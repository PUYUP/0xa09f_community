<!--
  The parts a job needs (members only): a project's BOM tab, a repair's
  "Parts needed". On top, what to buy for it (the parts short), each with
  Bought (the stock dialog, Add, how many already filled in) and Copy list.
  Then the parts still to go in, each with how many it needs, how many went
  in already (Used), the stock and its next step: Use (what the stock has,
  up to what is still to go in; asks first) or Bought (the stock dialog).
  Those all in are folded below ("3 all in"). Those who can edit change how
  many ([-] n [+], saved by itself), update a part's stock (In stock's - n +,
  which open a dialog), remove a part (⋯, asking first) and add parts. The part's link opens
  its page with "Used for" set to this job. What all open jobs need is on
  the workshop's shopping list.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PartsPicker from '#lib/components/parts-picker.svelte';
	import type { PickedPart } from '#lib/picked-parts.js';
	import { countText, quantityText, round3 } from '#lib/units.js';
	import PickedParts from '#lib/components/picked-parts.svelte';
	import BomQuantity from '#lib/components/bom-quantity.svelte';
	import StockDialog, { type StockPart } from '#lib/components/stock-dialog.svelte';
	import type { Asset, BomLine } from '#lib/server/api.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { toast } from 'svelte-sonner';
	import { sectionOf } from '#lib/assets.js';
	import { openFirst } from '#lib/jobs.js';
	import { money, sum, unpriced } from '#lib/money.js';
	import { examples } from '#lib/examples.js';

	let { asset: a, form }: { asset: Asset; form: Record<string, unknown> | null } = $props();

	const eg = examples();
	const lines = $derived(a.bom ?? []);
	const slug = $derived(a.workshop?.slug ?? '');
	const missingParts = $derived(lines.filter((l) => l.missing > 0).length);
	const allInCount = $derived(lines.filter((l) => l.used >= l.needed).length);
	let picked = $state<PickedPart[]>([]);
	let forJob = $state(0);
	let adding = $state(false);
	let stockPart = $state<StockPart | null>(null);
	let removing = $state<BomLine | null>(null);
	const active = $derived(lines.filter((l) => l.used < l.needed));
	const allIn = $derived(lines.filter((l) => l.used >= l.needed));
	const job = $derived(a.kind === 'project' ? 'project' : 'repair');
	const jobs = $derived(a.jobs ?? []);
	const jobName = (id: number | undefined) => jobs.find((j) => j.id === id)?.name;
	const toBuy = $derived(lines.filter((l) => l.missing > 0));
	const partHref = (id: number) => `/w/${slug}/parts/${id}?for=${a.id}`; // "Used for" set to this job
	async function copyList() {
		const text = [`To buy for ${a.name}:`, ...toBuy.map((l) => `${countText(l.missing, l.unit)} ${l.part_name}${l.part_number ? ` ${l.part_number}` : ''}${l.note ? ` (${l.note})` : ''}`)].join('\n');
		try {
			await navigator.clipboard.writeText(text);
			toast.success('List copied.');
		} catch {
			toast.error('Copying did not work here. Select the list and copy it instead.');
		}
	}
</script>

{#snippet line(l: BomLine)}
	{@const done = l.used >= l.needed}
	{@const go = round3(l.needed - l.used)}
	<!-- Use: what the stock has, up to what is still to go in. -->
	{@const use = Math.min(go, Math.max(l.stock, 0))}
	<li class="space-y-2 p-3">
		<div class="flex items-start justify-between gap-3">
			<div class="min-w-0 flex-1">
				<a href={partHref(l.part_id)} class="text-base font-medium break-words underline">{l.part_name}</a>{#if l.part_number}{' '}<span class="text-muted-foreground font-mono text-sm">{l.part_number}</span>{/if}
				<!-- Where it goes (C12, C13): saved when it changes (Enter without JavaScript). -->
				{#if a.can_edit}
					<form method="POST" action="?tab=parts&/setBom" use:enhance={() => async ({ update }) => update({ reset: false })}>
						<input type="hidden" name="line_id" value={l.id} />
						<label for={`where-${l.id}`} class="sr-only">Where {l.part_name} goes</label>
						<input
							id={`where-${l.id}`}
							name="note"
							value={l.note}
							maxlength="200"
							placeholder={`Where: ${eg.is.place}`}
							autocomplete="off"
							onchange={(e) => e.currentTarget.form?.requestSubmit()}
							class="text-muted-foreground hover:border-input focus:border-input focus:text-foreground -ml-1.5 h-8 w-full max-w-60 rounded-md border border-transparent bg-transparent px-1.5 text-sm"
						/>
					</form>
				{:else if l.note}<p class="text-muted-foreground text-sm">{l.note}</p>{/if}
				<!-- Which job of the item it is for: saved when it changes. -->
				{#if jobs.length && a.can_edit}
					<form method="POST" action="?tab=parts&/setBom" use:enhance={() => async ({ update }) => update({ reset: false })} class="flex items-center gap-1">
						<input type="hidden" name="line_id" value={l.id} />
						<label for={`bom-job-${l.id}`} class="sr-only">Job {l.part_name} is for</label>
						<select id={`bom-job-${l.id}`} name="job_id" value={l.job_id ?? 0} onchange={(e) => e.currentTarget.form?.requestSubmit()} class="text-muted-foreground hover:border-input focus:border-input focus:text-foreground -ml-1.5 h-8 max-w-full rounded-md border border-transparent bg-transparent px-0.5 text-sm">
							<option value={0}>No job in particular</option>
							{#each openFirst(jobs) as j (j.id)}<option value={j.id}>{j.name}</option>{/each}
						</select>
						<noscript><Button type="submit" variant="outline" class="h-8 px-2 text-sm"><Icon.Save class="size-4" aria-hidden="true" /> Save</Button></noscript>
					</form>
				{:else if jobName(l.job_id)}<p class="text-muted-foreground inline-flex items-center gap-1 text-sm"><Icon.Jobs class="size-3.5" aria-hidden="true" />{jobName(l.job_id)}</p>{/if}
			</div>
			<div class="flex shrink-0 items-start gap-1">
				<!-- Used and where the part stands, in one box coloured by the status. -->
				<div
					class="grid min-w-[5rem] grid-cols-[1fr_auto] items-center gap-x-2 rounded-md px-2 py-0.5 text-xs leading-4 font-medium whitespace-nowrap {done
						? 'bg-green-600/10 text-green-700 dark:text-green-400'
						: l.missing > 0
							? 'bg-amber-500/15 text-amber-800 dark:text-amber-300'
							: 'bg-muted'}"
				>
					<p>Used</p>
					<p class="text-right tabular-nums">{quantityText(l.used, l.unit)}</p>
					{#if done}
						<p>All in</p>
						<p class="flex justify-end"><Icon.Selected class="size-3" aria-label="yes" /></p>
					{:else if l.missing > 0}
						<p>Missing</p>
						<p class="text-right tabular-nums">{quantityText(l.missing, l.unit)}</p>
					{:else}
						<p>In stock</p>
						<p class="flex justify-end"><Icon.Selected class="size-3" aria-label="yes" /></p>
					{/if}
				</div>
				{#if a.can_edit}
					<DropdownMenu.Root>
						<DropdownMenu.Trigger>
							{#snippet child({ props })}
								<Button {...props} variant="ghost" class="-mr-2 size-9 p-0" aria-label={`More for ${l.part_name}`}><Icon.More class="size-5" aria-hidden="true" /></Button>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="min-w-44">
							<DropdownMenu.Item class="text-destructive py-2.5 text-base" onSelect={() => (removing = l)}><Icon.Delete class="size-5" aria-hidden="true" />Remove</DropdownMenu.Item>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				{/if}
			</div>
		</div>
		<div class="flex flex-wrap items-end justify-between gap-x-2 gap-y-2 sm:gap-x-4">
			<dl class="text-muted-foreground grid grid-cols-[auto_auto] gap-x-3 gap-y-1 text-sm sm:gap-x-8">
				<div>
					<dt>Needed</dt>
					<dd class="text-foreground text-base font-semibold tabular-nums">
						{#if a.can_edit}<BomQuantity lineId={l.id} needed={l.needed} unit={l.unit} name={l.part_name} />{:else}{quantityText(l.needed, l.unit)}{/if}
					</dd>
				</div>
				<div>
					<dt>In stock</dt>
					<dd class="text-base font-semibold tabular-nums {l.stock < 0 ? 'text-destructive' : 'text-foreground'}">
						{#if a.can_edit}
							<!-- Opens the stock dialog (- : Take out, + : Add); without JavaScript, the part's page. -->
							{@const open = (e: MouseEvent, direction?: 'in' | 'out') => {
								e.preventDefault();
								stockPart = { id: l.part_id, name: l.part_name, stock: l.stock, unit: l.unit, direction };
							}}
							{@const stockHref = partHref(l.part_id)}
							<div class="border-input flex h-10 w-fit items-center rounded-full border px-1">
								<a href={stockHref} class="hover:bg-muted grid size-7 shrink-0 place-items-center rounded-full sm:size-8" aria-label={`Take out ${l.part_name} from the stock`} onclick={(e) => open(e, 'out')}>
									<Icon.StockOut class="size-4" aria-hidden="true" />
								</a>
								<a href={stockHref} class="hover:bg-muted grid h-8 min-w-9 place-items-center rounded-full px-1 sm:min-w-12" aria-label={`Update the stock of ${l.part_name}: ${quantityText(l.stock, l.unit)}`} onclick={(e) => open(e)}>{quantityText(l.stock, l.unit)}</a>
								<a href={stockHref} class="hover:bg-muted grid size-7 shrink-0 place-items-center rounded-full sm:size-8" aria-label={`Add ${l.part_name} to the stock`} onclick={(e) => open(e, 'in')}>
									<Icon.Create class="size-4" aria-hidden="true" />
								</a>
							</div>
						{:else}{quantityText(l.stock, l.unit)}{/if}
					</dd>
				</div>
			</dl>
			<!-- The next step: Use what the stock has, else Bought; nothing once all in. -->
			{#if a.can_edit && !done}
				{#if use > 0}
					<form method="POST" action="?tab=parts&/usePart" use:enhance={() => async ({ update }) => update({ reset: false })} class="ml-auto">
						<input type="hidden" name="part_id" value={l.part_id} />
						<input type="hidden" name="job_id" value={l.job_id ?? 0} />
						<input type="hidden" name="amount" value={use} />
						<input type="hidden" name="unit" value={l.unit} />
						<ConfirmSubmit
							title={`Use ${countText(use, l.unit)} ${l.part_name}?`}
							description={`${quantityText(use, l.unit)} ${use === 1 && l.unit === 'pcs' ? 'is' : 'are'} taken from the stock (${quantityText(l.stock, l.unit)} now) and counted for ${a.name}.${use < go ? ` ${quantityText(round3(go - use), l.unit)} more still to buy.` : ''} To tell where they went and what came out, write a logbook entry instead.`}
							confirmLabel={`Use ${quantityText(use, l.unit)}`}
							confirmIcon={Icon.Accept}
							variant="default"
							class="h-10 w-24 justify-center px-2 text-sm sm:w-32 sm:px-3 sm:text-base"
						>
							<Icon.Accept data-icon="inline-start" class="size-4" aria-hidden="true" /> Use {quantityText(use, l.unit)}
						</ConfirmSubmit>
					</form>
				{:else}
					<Button type="button" variant="outline" class="ml-auto h-10 w-24 justify-center px-2 text-sm sm:w-32 sm:px-3 sm:text-base" onclick={() => (stockPart = { id: l.part_id, name: l.part_name, stock: l.stock, unit: l.unit, direction: 'in', amount: l.missing || 1 })}>
						<Icon.Shopping data-icon="inline-start" class="size-4" aria-hidden="true" /> Bought
					</Button>
				{/if}
			{/if}
		</div>
	</li>
{/snippet}

<!-- Removing a part from the list: asks first. -->
<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove {removing?.part_name}?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off the {a.kind === 'project' ? 'bill of materials' : 'parts needed'}. Parts already used stay used.</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action="?tab=parts&/deleteBom" use:enhance={() => async ({ update }) => { removing = null; await update(); }}>
			<input type="hidden" name="line_id" value={removing?.id ?? ''} />
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" variant="destructive" class="h-11 text-base"><Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" />Remove</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>

<section class="space-y-4" aria-label={a.kind === 'project' ? 'Bill of materials' : 'Parts needed'}>
	<!-- What to buy for this job: the parts short, each one tap from "Bought". -->
	{#if lines.length}
		{#if toBuy.length}
			<section class="space-y-2 rounded-lg border border-amber-500/40 bg-amber-500/5 p-3" aria-labelledby="to-buy-title">
				<h3 id="to-buy-title" class="flex items-center gap-2 text-base font-semibold"><Icon.Shopping class="size-5 text-amber-700 dark:text-amber-400" aria-hidden="true" />To buy for this {job} <span class="text-muted-foreground font-normal">{toBuy.length}</span></h3>
				<ul class="divide-y divide-amber-500/20">
					{#each toBuy as l (l.id)}
						<li class="flex items-center justify-between gap-3 py-1.5">
							<span class="min-w-0 text-base break-words"><span class="font-semibold tabular-nums">{countText(l.missing, l.unit)}</span> {l.part_name}{#if l.part_number}{' '}<span class="text-muted-foreground font-mono text-sm">{l.part_number}</span>{/if}{#if l.note}<span class="text-muted-foreground text-sm">{' · '}{l.note}</span>{/if}{#if l.estimate}<span class="text-muted-foreground text-sm tabular-nums">{' · '}about {money(l.estimate)}</span>{/if}</span>
							{#if a.can_edit}
								<Button type="button" variant="outline" class="h-9 shrink-0 bg-background px-2.5 text-sm" onclick={() => (stockPart = { id: l.part_id, name: l.part_name, stock: l.stock, unit: l.unit, direction: 'in', amount: l.missing })}>
									<Icon.Restock data-icon="inline-start" class="size-4" aria-hidden="true" /> Bought
								</Button>
							{/if}
						</li>
					{/each}
				</ul>
				{#if a.bom_estimate?.totals.length}
					<p class="text-sm">About <strong class="tabular-nums">{sum(a.bom_estimate)}</strong> at the last prices{#if a.bom_estimate.unpriced}<span class="text-muted-foreground">{' · '}{unpriced(a.bom_estimate)}</span>{/if}</p>
				{/if}
				<div class="flex flex-wrap items-center justify-between gap-2 pt-1">
					<Button type="button" variant="outline" class="h-9 bg-background px-2.5 text-sm" onclick={copyList}><Icon.Copy data-icon="inline-start" class="size-4" aria-hidden="true" /> Copy list</Button>
					<a href={`/w/${slug}/shopping?from=${sectionOf(a.kind)}`} class="text-muted-foreground inline-flex h-9 items-center gap-1 text-sm underline">Shopping list for all jobs<Icon.Next class="size-4" aria-hidden="true" /></a>
				</div>
			</section>
		{:else}
			<p class="flex items-center gap-2 rounded-lg bg-green-600/10 px-3 py-2 text-sm font-medium text-green-700 dark:text-green-400"><Icon.Selected class="size-4" aria-hidden="true" />Nothing to buy: every part is in stock or already used.</p>
		{/if}
	{/if}

	<h3 class="flex flex-wrap items-baseline gap-x-2 text-lg font-semibold">
		{a.kind === 'project' ? 'Bill of materials' : 'Parts needed'}
		{#if lines.length}<span class="text-base font-normal {allInCount === lines.length ? 'text-green-700 dark:text-green-400' : 'text-muted-foreground'}">{allInCount} of {lines.length} in{#if missingParts}{' '}· <span class="font-medium text-amber-700 dark:text-amber-400">{missingParts} short</span>{/if}</span>{/if}
	</h3>
	<StockDialog bind:part={stockPart} />
	{#if form?.bomError}<Alert variant="destructive"><AlertDescription>{form.bomError}</AlertDescription></Alert>{/if}

	{#if lines.length}
		<!-- Still to go in first, each with its next step; those all in folded below. -->
		{#if active.length}
			<ul class="divide-y rounded-lg border">
				{#each active as l (l.id)}{@render line(l)}{/each}
			</ul>
		{:else}
			<p class="flex items-center gap-2 rounded-lg border border-green-600/30 bg-green-600/5 px-3 py-2.5 text-base font-medium text-green-700 dark:text-green-400"><Icon.Selected class="size-5" aria-hidden="true" />All {lines.length} {lines.length === 1 ? 'part is' : 'parts are'} in.</p>
		{/if}
		{#if allIn.length}
			<!-- Those all in: an accordion like "What can each role do?". -->
			<details class="group rounded-lg border text-base" open={!active.length}>
				<summary class="hover:bg-muted flex cursor-pointer list-none items-center gap-3 rounded-lg p-4 font-medium group-open:rounded-b-none [&::-webkit-details-marker]:hidden">
					<Icon.Selected class="size-5 shrink-0 text-green-700 dark:text-green-400" aria-hidden="true" />
					<span class="flex-1">{allIn.length} {allIn.length === 1 ? 'part' : 'parts'} all in</span>
					<span class="hidden font-medium underline underline-offset-4 group-open:hidden sm:inline">Show</span>
					<span class="hidden font-medium underline underline-offset-4 sm:group-open:inline">Hide</span>
					<Icon.Expand class="size-5 shrink-0 transition-transform group-open:rotate-180" aria-hidden="true" />
				</summary>
				<ul class="divide-y border-t">
					{#each allIn as l (l.id)}{@render line(l)}{/each}
				</ul>
			</details>
		{/if}
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.BOM class="mx-auto size-10" aria-hidden="true" />
			<p>No parts listed yet. List what the {job} needs: what is missing goes on the shopping list.</p>
		</div>
	{/if}

	{#if a.can_edit && slug}
		<form
			method="POST"
			action="?tab=parts&/addBom"
			use:enhance={() => {
				adding = true;
				return async ({ result, update }) => {
					await update({ reset: false });
					adding = false;
					if (result.type === 'success') picked = [];
				};
			}}
			class="bg-muted/40 space-y-3 rounded-lg border p-4"
		>
			<p class="text-base font-medium">Add parts it needs</p>
			<PartsPicker {slug} field={a.field} bind:picked buttonId="bom-parts-select" />
			<PickedParts bind:picked />
			{#if picked.length && jobs.length}
				<div class="space-y-1.5">
					<Label for="bom-job" class="text-base" optional>For which job</Label>
					<select id="bom-job" name="job_id" bind:value={forJob} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
						<option value={0}>No job in particular</option>
						{#each openFirst(jobs) as j (j.id)}<option value={j.id}>{j.name}</option>{/each}
					</select>
				</div>
			{/if}
			{#if picked.length}
				<Button type="submit" class="h-11 w-full text-base sm:w-auto" disabled={adding}>
					<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {adding ? 'Saving…' : 'Add to the list'}
				</Button>
			{/if}
			<noscript><p class="text-muted-foreground text-sm">Choosing parts needs JavaScript.</p></noscript>
		</form>
	{/if}
</section>
