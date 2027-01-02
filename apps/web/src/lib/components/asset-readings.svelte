<!--
  The Readings tab of a repair, project or tool: its sheets ("Tube voltages",
  "Rails"), each a table of what was measured before the work and after (a tool: as found, as left), with
  the limits; a value out of them is marked. Those who can edit fill a sheet
  in (reading-editor.svelte), use one again, remove it (asks first), and add
  one: from a ready sheet, from one used before, or their own.
-->
<script lang="ts">
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PickedTools from '#lib/components/picked-tools.svelte';
	import ReadingEditor from '#lib/components/reading-editor.svelte';
	import ToolsPicker, { type PickedTool } from '#lib/components/tools-picker.svelte';
	import { itemHref, itemWord } from '#lib/assets.js';
	import { openFirst } from '#lib/jobs.js';
	import { byPlace, columnsOf, limitsText, STATE_TEXT } from '#lib/readings.js';
	import { boughtOn } from '#lib/receipts.js';
	import type { Asset, ReadingSheet, ReadingStarts, ReadingState } from '#lib/server/api.js';
	import { examples } from '#lib/examples.js';

	let { asset: a, sheets, starts, slug, self, form, folded = false }: { asset: Asset; sheets: ReadingSheet[]; starts: ReadingStarts | null; slug: string; /** the item's address */ self: string; form: Record<string, unknown> | null; /** every sheet closed at first */ folded?: boolean } = $props();

	const eg = examples();
	const word = $derived(itemWord(a.kind, a.vehicle_type));
	const cols = $derived(columnsOf(a.kind));
	const jobs = $derived(a.jobs ?? []);
	const error = $derived(String(form?.sheetError ?? ''));

	let editing = $state(0);
	let loaded = $state(0); // another copy of the sheet being edited was loaded
	async function edit(id: number) {
		editing = id;
		await tick();
		document.getElementById(`sheet-${id}`)?.scrollIntoView({ block: 'start', behavior: 'smooth' });
	}

	// A new sheet: what it starts from.
	let chosen = $state('');
	const start = $derived(chosen || (starts?.templates[0] ? `ready:${starts.templates[0].id}` : starts?.own[0] ? `own:${starts.own[0].id}` : 'empty'));
	const heading = (t: { group?: string }) => t.group ?? 'Ready sheets';
	const groups = $derived([...new Set((starts?.templates ?? []).map(heading))].map((h) => [h, starts!.templates.filter((t) => heading(t) === h)] as const));
	const ready = $derived(starts?.templates.find((t) => start === `ready:${t.id}`));
	const own = $derived(starts?.own.find((o) => start === `own:${o.id}`));
	let tool = $state<PickedTool[]>([]);
	let addOpen = $state(false);

	// A link to one sheet (#sheet-<id>) opens it.
	$effect(() => {
		const d = page.url.hash.startsWith('#sheet-') ? document.getElementById(page.url.hash.slice(1)) : null;
		if (d instanceof HTMLDetailsElement) d.open = true;
	});

	const counted = (s: ReadingSheet) => {
		const judged = s.rows.filter((r) => (r.after ? r.after_state : r.before_state)).length;
		return s.out ? { text: `${s.out} out of limits`, dot: 'bg-red-600' } : judged ? { text: 'All within limits', dot: 'bg-green-600' } : undefined;
	};
</script>

{#snippet value(v: string | undefined, st: ReadingState | undefined, unit: string | undefined)}
	<td class="px-2 py-2 text-right align-top tabular-nums sm:px-3 {st === 'low' || st === 'high' ? 'text-destructive font-semibold' : ''}">
		{#if v}<span class="font-mono break-words">{v}</span><span class="whitespace-nowrap">{#if unit}<span class="text-sm font-normal">&nbsp;{unit}</span>{/if}{#if st}<span class="ml-1 inline-block size-2 rounded-full {st === 'ok' ? 'bg-green-600' : 'bg-red-600'}" aria-hidden="true"></span>{/if}</span>
			{#if st === 'ok'}<span class="sr-only"> ({STATE_TEXT.ok})</span>{:else if st}<span class="block text-xs font-normal">{STATE_TEXT[st]}</span>{/if}
		{:else}<span class="text-muted-foreground" aria-hidden="true">–</span><span class="sr-only">not measured</span>{/if}
	</td>
{/snippet}

{#snippet table(s: ReadingSheet)}
	{@const places = byPlace(s.rows)}
	<!-- One value a place (a clearance per valve): the place on the line itself, not a heading over each. -->
	{@const flat = places.length > 1 && places.every((g) => g.place && g.rows.length === 1)}
	<!-- Nothing in a column, and nobody here to fill it in: left out. -->
	{@const before = a.can_edit || s.rows.some((r) => r.before) || !s.rows.some((r) => r.after)}
	{@const after = a.can_edit || s.rows.some((r) => r.after)}
	<div class="overflow-x-auto">
		<table class="w-full text-left text-base">
			<thead class="text-muted-foreground border-y text-sm">
				<tr>
					<th class="px-3 py-2 font-medium">Measured</th>
					{#if before}<th class="w-1/4 px-2 py-2 text-right font-medium sm:px-3">{cols.before}{#if s.before_on}<span class="block text-xs font-normal tabular-nums">{boughtOn(s.before_on)}</span>{/if}</th>{/if}
					{#if after}<th class="w-1/4 px-2 py-2 text-right font-medium sm:px-3">{cols.after}{#if s.after_on}<span class="block text-xs font-normal tabular-nums">{boughtOn(s.after_on)}</span>{/if}</th>{/if}
				</tr>
			</thead>
			{#each places as g, n (n)}
				<tbody class="divide-y border-b last:border-b-0">
					{#if g.place && !flat}<tr class="bg-muted"><th scope="rowgroup" colspan="3" class="px-3 py-1.5 font-semibold">{g.place}</th></tr>{/if}
					{#each g.rows as r, i (i)}
						<tr>
							<th scope="row" class="px-3 py-2 align-top font-normal">
								{#if flat}<span class="block font-medium break-words">{g.place}</span>{/if}
								<span class="break-words {flat ? 'text-muted-foreground text-sm' : ''}">{r.label}</span>
								{#if limitsText(r)}<span class="text-muted-foreground block text-sm tabular-nums">{limitsText(r)}</span>{/if}
								{#if r.reference}<span class="text-muted-foreground block text-sm">{r.reference}</span>{/if}
								{#if r.note}<span class="mt-0.5 block text-sm break-words">{r.note}</span>{/if}
							</th>
							{#if before}{@render value(r.before, r.before_state, r.unit)}{/if}
							{#if after}{@render value(r.after, r.after_state, r.unit)}{/if}
						</tr>
					{/each}
				</tbody>
			{/each}
		</table>
	</div>
{/snippet}

<section class="space-y-4" aria-labelledby="readings-title">
	<h3 id="readings-title" class="flex items-baseline gap-2 text-lg font-semibold">Readings {#if sheets.length}<span class="text-muted-foreground text-base font-normal">{sheets.length}</span>{/if}</h3>
	{#if error && form?.sheetFor === 0}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}

	{#each sheets as s, i (s.id)}
		{#if editing === s.id && a.can_edit}
			{#key loaded}<ReadingEditor sheet={s} {slug} item={a.id} itemField={a.field} {cols} {jobs} onclose={(reload) => (reload ? loaded++ : (editing = 0))} />{/key}
		{:else}
			{@const c = counted(s)}
			<details id={`sheet-${s.id}`} class="group scroll-mt-24 rounded-lg border" open={!folded && (i < 3 || sheets.length < 5)}>
				<summary class="flex cursor-pointer list-none items-start gap-2 p-3 [&::-webkit-details-marker]:hidden">
					<Icon.Expand class="mt-0.5 size-5 shrink-0 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />
					<span class="min-w-0 flex-1">
						<span class="flex flex-wrap items-baseline gap-x-3">
							<span class="text-base font-semibold break-words">{s.name}</span>
							{#if c}<span class="inline-flex items-center gap-1.5 text-sm"><span class="size-2.5 rounded-full {c.dot}" aria-hidden="true"></span>{c.text}</span>{/if}
						</span>
						<span class="text-muted-foreground block text-sm">{s.rows.length} {s.rows.length === 1 ? 'line' : 'lines'}{#if s.job}{' '}· {s.job.name}{/if}</span>
					</span>
				</summary>
				{#if s.note || s.tool}
					<div class="space-y-1 px-3 pb-3 text-base">
						{#if s.note}<p class="break-words whitespace-pre-line">{s.note}</p>{/if}
						{#if s.tool}<p class="text-muted-foreground flex flex-wrap items-center gap-1.5 text-sm"><Icon.Tool class="size-4 shrink-0" aria-hidden="true" />Measured with {#if s.tool.tool_id}<a href={itemHref(slug, 'tool', s.tool.tool_id)} class="underline">{s.tool.tool_name}</a>{:else}{s.tool.tool_name}{/if}</p>{/if}
					</div>
				{/if}
				{@render table(s)}
				{#if a.can_edit}
					<div class="flex flex-wrap items-center gap-1 border-t p-1.5">
						<Button type="button" variant="ghost" class="h-10 px-3 text-sm" onclick={() => edit(s.id)}><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Fill in</Button>
						<form method="POST" action="?tab=readings&/deleteSheet" use:enhance={() => async ({ update }) => update({ reset: false })}>
							<input type="hidden" name="sheet_id" value={s.id} />
							<ConfirmSubmit title={`Remove “${s.name}”?`} description={`Its ${s.rows.length} ${s.rows.length === 1 ? 'line goes' : 'lines go'}, with what was measured. This cannot be undone.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 px-3 text-sm">
								<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
							</ConfirmSubmit>
						</form>
					</div>
				{/if}
			</details>
		{/if}
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Readings class="mx-auto size-10" aria-hidden="true" />
			<p>{a.can_edit ? `Nothing measured yet. Keep voltages, resistances and levels of this ${word} here, ${a.kind === 'tool' ? 'as found and as left' : 'before the work and after'}, next to their limits.` : 'Nothing measured yet.'}</p>
		</div>
	{/each}

	{#if a.can_edit && starts}
		<details class="rounded-lg border border-dashed p-3" open={addOpen || form?.sheetFor === 'add' || !sheets.length} ontoggle={(e) => (addOpen = e.currentTarget.open)}>
			<summary class="flex min-h-8 cursor-pointer list-none items-center gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><Icon.Create class="size-5" aria-hidden="true" /> Add readings</summary>
			<form
				method="POST"
				action="?tab=readings&/addSheet"
				class="mt-3 space-y-3"
				use:enhance={() => async ({ result, update }) => {
					await update({ reset: result.type === 'success' });
					if (result.type !== 'success') return;
					addOpen = false;
					tool = [];
					edit(Number(result.data?.sheetAdded));
				}}
			>
				{#if error && form?.sheetFor === 'add'}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="sheet-start" class="text-base" required>Start from</Label>
					<select id="sheet-start" name="start" bind:value={() => start, (v) => (chosen = v)} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
						{#each groups as [name, list] (name)}<optgroup label={name}>{#each list as t (t.id)}<option value={`ready:${t.id}`}>{t.name}</option>{/each}</optgroup>{/each}
						{#if starts.own.length}<optgroup label="Used in this workshop">{#each starts.own as o (o.id)}<option value={`own:${o.id}`}>{o.name} ({o.rows} {o.rows === 1 ? 'line' : 'lines'}, {o.item})</option>{/each}</optgroup>{/if}
						<optgroup label="Your own"><option value="empty">A new sheet</option></optgroup>
					</select>
					{#if ready}<p class="text-muted-foreground text-sm">{ready.description} {ready.rows.map((r) => r.label).join(' · ')}</p>
					{:else if own}<p class="text-muted-foreground text-sm">The same lines and limits, without the values.</p>{/if}
				</div>
				{#if ready?.per}
					{#key ready.id}
						<div class="space-y-1.5">
							<Label for="sheet-places" class="text-base" required>{ready.per}: which ones, separated by commas</Label>
							<Input id="sheet-places" name="places" required maxlength={2000} value={ready.places?.join(', ')} autocomplete="off" class="h-11 text-base" />
							<p class="text-muted-foreground text-sm">The lines are repeated for each.</p>
						</div>
					{/key}
				{/if}
				{#key start}
					<div class="space-y-1.5">
						<Label for="sheet-name" class="text-base" required>Name</Label>
						<Input id="sheet-name" name="name" required maxlength={120} value={ready?.name ?? own?.name ?? ''} placeholder={eg.is.sheet} autocomplete="off" class="h-11 text-base" />
					</div>
				{/key}
				{#if start === 'empty'}
					<div class="space-y-1.5">
						<Label for="sheet-lines" class="text-base" required>What you measure, one per line, the unit in brackets</Label>
						<Textarea id="sheet-lines" name="lines" required rows={4} maxlength={20000} placeholder={eg.is.sheetLines} class="text-base" />
						<p class="text-muted-foreground text-sm">Limits and places are added while filling in.</p>
					</div>
				{/if}
				{#if jobs.length}
					<div class="space-y-1.5">
						<Label for="sheet-job" class="text-base" optional>Job</Label>
						<select id="sheet-job" name="job_id" class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
							<option value="0">No job in particular</option>
							{#each openFirst(jobs) as j (j.id)}<option value={j.id}>{j.name}</option>{/each}
						</select>
					</div>
				{/if}
				<div class="space-y-1.5">
					<p class="text-base font-medium">Measured with <span class="text-muted-foreground font-normal">(optional)</span></p>
					<PickedTools bind:picked={tool} label="Measured with" removal="The sheet will not say what it was measured with." />
					<ToolsPicker {slug} self={a.id} field={a.field} bind:picked={tool} max={1} title="Measured with" description="Which instrument do you measure with?" buttonId="sheet-tool" buttonLabel={tool.length ? 'Choose another tool' : 'Choose a tool'} buttonClass="h-11 text-base" />
				</div>
				<div class="flex justify-end"><Button type="submit" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add readings</Button></div>
			</form>
		</details>
	{/if}
	{#if a.can_edit && sheets.length && !editing}<p class="text-muted-foreground text-sm">Say what the numbers mean in the <a href={self} class="underline">logbook</a>: what they pointed to, and what you did about it.</p>{/if}
</section>
