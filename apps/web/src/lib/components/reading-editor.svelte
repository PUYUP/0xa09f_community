<!--
  Filling in a sheet of readings, and changing what is on it. "Values" is for
  the bench: every line with a box for before and after, Enter goes down the
  column, a value out of its limits says so at once. "Lines and limits"
  changes the sheet itself: lines, their limits, and the same lines for one
  more place (another tube, channel or cylinder). Everything is saved as it is
  typed, also when the page is left or the phone locks. Needs JavaScript.
-->
<script lang="ts">
	import { onMount, tick, untrack } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import PickedTools from '#lib/components/picked-tools.svelte';
	import ToolsPicker, { type PickedTool } from '#lib/components/tools-picker.svelte';
	import { openFirst } from '#lib/jobs.js';
	import { byPlace, limitOf, limitsText, STATE_TEXT, stateOf } from '#lib/readings.js';
	import { localDay } from '#lib/receipts.js';
	import type { Job, ReadingRow, ReadingSheet } from '#lib/server/api.js';
	import { examples } from '#lib/examples.js';

	let {
		sheet,
		slug,
		item,
		itemField,
		cols,
		jobs = [],
		onclose
	}: { sheet: ReadingSheet; slug: string; /** the item it is about */ item: number; /** its field of work: which tools are offered */ itemField: string; /** what its two columns are called */ cols: { before: string; after: string }; jobs?: Job[]; /** reload: the sheet as it is now, still open */ onclose: (reload?: boolean) => void } = $props();

	const eg = examples();

	// As typed: limits stay text until they are saved.
	type Row = { key: number; place: string; label: string; unit: string; min: string; max: string; expected: string; before: string; after: string; reference: string; note: string; noting: boolean };
	let next = 0;
	const toRow = (r: Partial<ReadingRow>): Row => ({
		key: next++, place: r.place ?? '', label: r.label ?? '', unit: r.unit ?? '', min: r.min === undefined ? '' : String(r.min), max: r.max === undefined ? '' : String(r.max),
		expected: r.expected ?? '', before: r.before ?? '', after: r.after ?? '', reference: r.reference ?? '', note: r.note ?? '', noting: !!r.note
	});
	let rows = $state<Row[]>(untrack(() => sheet.rows.map(toRow)));
	let head = $state(untrack(() => ({ name: sheet.name, note: sheet.note ?? '', job: sheet.job?.id ?? 0, before_on: sheet.before_on ?? '', after_on: sheet.after_on ?? '' })));
	let tool = $state<PickedTool[]>(untrack(() => (sheet.tool?.tool_id ? [{ id: sheet.tool.tool_id, name: sheet.tool.tool_name }] : [])));
	let mode = $state<'values' | 'lines'>('values');
	const id = $derived(`sheet-${sheet.id}`);
	const groups = $derived(byPlace(rows));
	const filled = $derived(rows.filter((r) => r.before || r.after).length);

	// ---- saving ------------------------------------------------------------------------------
	let version = untrack(() => sheet.version);
	let progress = $state<'saved' | 'waiting' | 'saving' | 'failed'>('saved');
	let message = $state('');
	let changed = $state(false); // by someone else: this copy can no longer be saved
	let timer: ReturnType<typeof setTimeout> | undefined;
	let running: Promise<void> | undefined;
	let lastSaved = '';

	const body = () => ({
		name: head.name, note: head.note, job_id: head.job, tool_id: tool[0]?.id ?? 0, before_on: head.before_on, after_on: head.after_on,
		rows: rows.map((r) => ({ place: r.place, label: r.label, unit: r.unit, min: limitOf(r.min), max: limitOf(r.max), expected: r.expected, before: r.before, after: r.after, reference: r.reference, note: r.note }))
	});
	/** What keeps it from being saved, for now. */
	function unfinished(): string {
		if (!head.name.trim()) return 'The sheet needs a name.';
		if (!rows.length) return 'The sheet needs at least one line.';
		for (const r of rows) {
			if (!r.label.trim()) return 'A line has no name yet.';
			if (Number.isNaN(limitOf(r.min)) || Number.isNaN(limitOf(r.max))) return `${r.label}: a limit is a number.`;
		}
		return '';
	}
	function touched() {
		if (changed) return;
		clearTimeout(timer);
		progress = 'waiting';
		message = unfinished();
		if (!message) timer = setTimeout(save, 900);
	}
	async function save(leaving = false): Promise<void> {
		clearTimeout(timer);
		if (running) await running; // one at a time: each needs the version the last one gave
		const now = body(), text = JSON.stringify(now);
		if (changed || text === lastSaved || unfinished()) {
			if (text === lastSaved) progress = 'saved';
			return;
		}
		progress = 'saving';
		const sent = (async () => {
			try {
				const res = await fetch(`/w/${slug}/inventory/${item}/readings/${sheet.id}`, {
					method: 'PUT', keepalive: leaving && text.length < 50_000, headers: { 'content-type': 'application/json', 'x-a09f-readings': '1' }, body: JSON.stringify({ ...now, version })
				});
				const r = (await res.json().catch(() => ({}))) as { version?: number; message?: string };
				if (!res.ok || !r.version) {
					changed = res.status === 409;
					throw new Error(r.message ?? 'That was not saved.');
				}
				version = r.version;
				lastSaved = text;
				message = '';
				progress = JSON.stringify(body()) === text ? 'saved' : 'waiting';
			} catch (e) {
				progress = 'failed';
				message = e instanceof TypeError ? 'No connection. It is tried again with the next change.' : e instanceof Error ? e.message : String(e);
			}
		})();
		running = sent;
		await sent;
		running = undefined;
	}
	onMount(() => {
		lastSaved = JSON.stringify(body());
		// The phone locked, the tab closed or another page opened: save what is there.
		const leave = () => document.visibilityState === 'hidden' && save(true);
		document.addEventListener('visibilitychange', leave);
		return () => {
			document.removeEventListener('visibilitychange', leave);
			save(true);
		};
	});
	async function done() {
		const why = unfinished();
		if (!why) await save();
		if (why || progress === 'failed') {
			message ||= why;
			return;
		}
		await invalidateAll();
		toast.success('Readings saved.');
		onclose();
	}

	// ---- values ------------------------------------------------------------------------------
	let root: HTMLElement | undefined = $state();
	/** The first value of a column says which day it was measured; changing the day stays possible. */
	function typed(which: 'before' | 'after') {
		if (which === 'before' && !head.before_on) head.before_on = localDay();
		if (which === 'after' && !head.after_on) head.after_on = localDay();
		touched();
	}
	function down(e: KeyboardEvent, which: 'before' | 'after') {
		if (e.key !== 'Enter') return;
		e.preventDefault();
		const all = [...(root?.querySelectorAll<HTMLInputElement>(`input[data-col="${which}"]`) ?? [])];
		const to = all[all.indexOf(e.currentTarget as HTMLInputElement) + (e.shiftKey ? -1 : 1)];
		to?.focus();
		to?.select();
	}

	// ---- lines -------------------------------------------------------------------------------
	let removing = $state<Row | null>(null);
	let repeating = $state<{ place: string; rows: Row[] } | null>(null);
	let places = $state('');
	async function addLine(at = rows.length) {
		const near = rows[at - 1];
		const row = toRow({ place: near?.place });
		rows.splice(at, 0, row);
		await tick();
		document.getElementById(`${id}-label-${row.key}`)?.focus();
	}
	function move(r: Row, by: number) {
		const at = rows.indexOf(r);
		rows.splice(at, 1);
		rows.splice(at + by, 0, r);
		touched();
	}
	function repeat() {
		const from = repeating;
		if (!from) return;
		const at = rows.indexOf(from.rows.at(-1)!) + 1;
		const fresh = places.split(/[,;]/).map((p) => p.trim()).filter(Boolean).flatMap((place) =>
			from.rows.map((r): Row => ({ ...r, key: next++, place, before: '', after: '', note: '', noting: false }))
		);
		rows.splice(at, 0, ...fresh);
		repeating = null;
		places = '';
		touched();
	}
</script>

{#snippet value(r: Row, which: 'before' | 'after')}
	{@const st = stateOf(r[which], limitOf(r.min), limitOf(r.max))}
	<div class="min-w-0">
		<label for={`${id}-${which}-${r.key}`} class="text-muted-foreground mb-1 block text-sm sm:sr-only">{cols[which]}<span class="sr-only">: {r.place} {r.label}{r.unit ? `, ${r.unit}` : ''}</span></label>
		<Input id={`${id}-${which}-${r.key}`} data-col={which} bind:value={r[which]} oninput={() => typed(which)} onkeydown={(e) => down(e, which)} maxlength={40} autocomplete="off" enterkeyhint="next"
			class="h-11 font-mono text-base {st === 'low' || st === 'high' ? 'border-destructive' : st === 'ok' ? 'border-green-600' : ''}" />
		{#if st === 'low' || st === 'high'}<p class="text-destructive mt-0.5 text-sm" role="status">{STATE_TEXT[st]}</p>{/if}
	</div>
{/snippet}

{#snippet field(r: Row, key: 'place' | 'label' | 'unit' | 'min' | 'max' | 'expected' | 'reference' | 'note', label: string, max: number, placeholder = '', cls = '')}
	<div class="min-w-0 space-y-1 {cls}">
		<Label for={`${id}-${key}-${r.key}`} class="text-sm" required={key === 'label'} optional={key !== 'label'}>{label}</Label>
		<Input id={`${id}-${key}-${r.key}`} bind:value={r[key]} oninput={touched} maxlength={max} {placeholder} autocomplete="off" required={key === 'label'}
			class="h-10 text-base {(key === 'min' || key === 'max') && Number.isNaN(limitOf(r[key])) ? 'border-destructive' : ''}" />
	</div>
{/snippet}

<section bind:this={root} {id} class="border-primary scroll-mt-24 space-y-4 rounded-lg border-2 p-3 sm:p-4" aria-label={`Editing ${sheet.name}`}>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h4 class="min-w-0 text-base font-semibold break-words">{head.name || 'Readings'} <span class="text-muted-foreground font-normal tabular-nums">{filled} of {rows.length} filled in</span></h4>
		<div class="grid w-full grid-cols-2 gap-1 sm:w-auto" role="group" aria-label="What to change">
			<Button type="button" variant={mode === 'values' ? 'secondary' : 'ghost'} aria-pressed={mode === 'values'} class="h-10 px-3 text-sm" onclick={() => (mode = 'values')}><Icon.Readings data-icon="inline-start" class="size-4" aria-hidden="true" /> Values</Button>
			<Button type="button" variant={mode === 'lines' ? 'secondary' : 'ghost'} aria-pressed={mode === 'lines'} class="h-10 px-3 text-sm" onclick={() => (mode = 'lines')}><Icon.List data-icon="inline-start" class="size-4" aria-hidden="true" /> Lines and limits</Button>
		</div>
	</div>

	{#if mode === 'values'}
		{#if sheet.note}<p class="text-muted-foreground text-base whitespace-pre-line">{sheet.note}</p>{/if}
		<div class="grid grid-cols-2 gap-3 sm:grid-cols-[1fr_9rem_9rem]">
			<p class="text-muted-foreground col-span-2 text-sm sm:col-span-1 sm:self-end">A number is held against its limits. Anything else is kept as written: OL, no signal.</p>
			{#each ['before', 'after'] as const as which (which)}
				<div class="space-y-1">
					<Label for={`${id}-${which}-on`} class="text-sm" optional>{cols[which]}, on</Label>
					<Input id={`${id}-${which}-on`} type="date" bind:value={head[`${which}_on`]} max={localDay()} onchange={touched} class="h-10 px-2 text-sm" />
				</div>
			{/each}
		</div>
		{#each groups as g, n (n)}
			<div class="rounded-lg border">
				{#if g.place}<h5 class="bg-muted px-3 py-2 text-base font-semibold">{g.place}</h5>{/if}
				<ul class="divide-y">
					{#each g.rows as r (r.key)}
						{@const limits = limitsText({ unit: r.unit, min: limitOf(r.min), max: limitOf(r.max), expected: r.expected })}
						<li class="grid grid-cols-2 gap-x-3 gap-y-2 p-3 sm:grid-cols-[1fr_9rem_9rem]">
							<div class="col-span-2 min-w-0 sm:col-span-1">
								<p class="text-base font-medium break-words">{r.label}{#if r.unit}<span class="text-muted-foreground font-normal">, {r.unit}</span>{/if}</p>
								<p class="text-muted-foreground flex flex-wrap items-center gap-x-2 text-sm">
									{#if limits}<span class="tabular-nums">{limits}</span>{/if}
									{#if r.reference}<span>{r.reference}</span>{/if}
									{#if !r.noting}<button type="button" class="hover:text-foreground inline-flex h-8 items-center gap-1 underline" onclick={async () => { r.noting = true; await tick(); document.getElementById(`${id}-fillnote-${r.key}`)?.focus(); }}><Icon.Note class="size-3.5" aria-hidden="true" />Add a note</button>{/if}
								</p>
							</div>
							{@render value(r, 'before')}
							{@render value(r, 'after')}
							{#if r.noting}
								<div class="col-span-full">
									<label for={`${id}-fillnote-${r.key}`} class="sr-only">Note on {r.place} {r.label}</label>
									<Input id={`${id}-fillnote-${r.key}`} bind:value={r.note} oninput={touched} maxlength={300} placeholder="Note: measured again after an hour" autocomplete="off" class="h-10 text-base" />
								</div>
							{/if}
						</li>
					{/each}
				</ul>
			</div>
		{/each}
	{:else}
		<div class="grid gap-3 sm:grid-cols-2">
			<div class="space-y-1.5">
				<Label for={`${id}-name`} class="text-base" required>Name</Label>
				<Input id={`${id}-name`} bind:value={head.name} oninput={touched} required maxlength={120} autocomplete="off" class="h-11 text-base" />
			</div>
			{#if jobs.length}
				<div class="space-y-1.5">
					<Label for={`${id}-job`} class="text-base" optional>Job</Label>
					<select id={`${id}-job`} bind:value={head.job} onchange={touched} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
						<option value={0}>No job in particular</option>
						{#each openFirst(jobs) as j (j.id)}<option value={j.id}>{j.name}</option>{/each}
					</select>
				</div>
			{/if}
			<div class="space-y-1.5 sm:col-span-2">
				<p class="text-base font-medium">Measured with <span class="text-muted-foreground font-normal">(optional)</span></p>
				<!-- A tool the workshop does not have any more stays named until another is chosen. -->
				{#if sheet.tool && !sheet.tool.tool_id && !tool.length}<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Tool class="size-4 shrink-0" aria-hidden="true" />Measured with {sheet.tool.tool_name}</p>{/if}
				<PickedTools bind:picked={() => tool, (v) => { tool = v; touched(); }} label="Measured with" removal="The sheet no longer says what it was measured with. The tool stays in your workshop." />
				<ToolsPicker {slug} self={item} field={itemField} bind:picked={() => tool, (v) => { tool = v; touched(); }} max={1} title="Measured with" description="Which instrument did you measure with?" buttonId={`${id}-tool`} buttonLabel={tool.length ? 'Choose another tool' : 'Choose a tool'} buttonClass="h-11 text-base" />
			</div>
			<div class="space-y-1.5 sm:col-span-2">
				<Label for={`${id}-note`} class="text-base" optional>Note</Label>
				<Textarea id={`${id}-note`} bind:value={head.note} oninput={touched} rows={1} maxlength={2000} placeholder={eg.is.sheetNote} class="min-h-11 text-base" />
			</div>
		</div>
		{#each groups as g, n (n)}
			<div class="rounded-lg border">
				<div class="bg-muted flex flex-wrap items-center justify-between gap-2 px-3 py-1.5">
					<h5 class="text-base font-semibold">{g.place || 'Lines'}</h5>
					<Button type="button" variant="ghost" class="h-9 px-2 text-sm" onclick={() => (repeating = g)}><Icon.Template data-icon="inline-start" class="size-4" aria-hidden="true" /> Same lines for another place</Button>
				</div>
				<ul class="divide-y">
					{#each g.rows as r (r.key)}
						{@const at = rows.indexOf(r)}
						<li class="flex items-start gap-1 p-3">
							<div class="grid min-w-0 flex-1 grid-cols-12 gap-x-3 gap-y-2">
								{@render field(r, 'label', 'What is measured', 120, 'Plate voltage', 'col-span-12 sm:col-span-6')}
								{@render field(r, 'unit', 'Unit', 20, 'V', 'col-span-5 sm:col-span-2')}
								{@render field(r, 'place', 'Where', 60, 'V1, left, cylinder 1', 'col-span-7 sm:col-span-4')}
								{@render field(r, 'min', 'Lowest', 23, '', 'col-span-6 sm:col-span-3')}
								{@render field(r, 'max', 'Highest', 23, '', 'col-span-6 sm:col-span-3')}
								{@render field(r, 'expected', 'Expected', 120, 'No ripple', 'col-span-12 sm:col-span-3')}
								{@render field(r, 'reference', 'Limits from', 200, 'Service manual, p. 12', 'col-span-12 sm:col-span-3')}
							</div>
							<DropdownMenu.Root>
								<DropdownMenu.Trigger>
									{#snippet child({ props })}
										<Button {...props} variant="ghost" class="size-9 shrink-0 p-0" aria-label={`More for ${r.label || 'this line'}`}><Icon.More class="size-5" aria-hidden="true" /></Button>
									{/snippet}
								</DropdownMenu.Trigger>
								<DropdownMenu.Content align="end" class="min-w-44">
									<DropdownMenu.Item class="py-2.5 text-base" disabled={at === 0} onSelect={() => move(r, -1)}><Icon.MoveUp class="size-5" aria-hidden="true" />Move up</DropdownMenu.Item>
									<DropdownMenu.Item class="py-2.5 text-base" disabled={at === rows.length - 1} onSelect={() => move(r, 1)}><Icon.MoveDown class="size-5" aria-hidden="true" />Move down</DropdownMenu.Item>
									<DropdownMenu.Item class="py-2.5 text-base" onSelect={() => addLine(at + 1)}><Icon.Create class="size-5" aria-hidden="true" />Add a line below</DropdownMenu.Item>
									<DropdownMenu.Item class="text-destructive py-2.5 text-base" disabled={rows.length === 1} onSelect={() => (removing = r)}><Icon.Delete class="size-5" aria-hidden="true" />Remove</DropdownMenu.Item>
								</DropdownMenu.Content>
							</DropdownMenu.Root>
						</li>
					{/each}
				</ul>
			</div>
		{/each}
		<Button type="button" variant="outline" class="h-11 text-base" disabled={rows.length >= 200} onclick={() => addLine()}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a line</Button>
	{/if}

	{#if changed}
		<Alert variant="destructive"><AlertDescription>{message}</AlertDescription></Alert>
		<Button type="button" variant="outline" class="h-11 text-base" onclick={async () => { await invalidateAll(); onclose(true); }}><Icon.Retry data-icon="inline-start" class="size-5" aria-hidden="true" /> Load what is saved</Button>
	{/if}
	<div class="bg-background sticky bottom-(--bottom-nav-h) z-10 -mx-3 flex items-center justify-between gap-3 border-t px-3 pt-3 pb-1 sm:-mx-4 sm:px-4 md:bottom-0">
		<p class="text-sm {progress === 'failed' ? 'text-destructive' : 'text-muted-foreground'}" role="status">
			{#if progress === 'saving'}Saving…{:else if progress === 'saved'}Saved{:else if message}Not saved yet: {message}{:else}…{/if}
		</p>
		<Button type="button" class="h-11 shrink-0 text-base" onclick={done} disabled={changed}><Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" /> Done</Button>
	</div>
</section>

<Dialog.Root open={repeating !== null} onOpenChange={(o) => !o && (repeating = null)}>
	<Dialog.Content showCloseButton={false} class="p-4 sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Same lines for another place</Dialog.Title>
			<Dialog.Description class="text-base">{repeating?.rows.length} {repeating?.rows.length === 1 ? 'line' : 'lines'}{repeating?.place ? ` of ${repeating.place}` : ''}, with their limits and without values.</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={(e) => { e.preventDefault(); repeat(); }} class="space-y-3">
			<div class="space-y-1.5">
				<Label for={`${id}-places`} class="text-base" required>Where, separated by commas</Label>
				<Input id={`${id}-places`} bind:value={places} required maxlength={600} placeholder={eg.is.sheetPlaces} autocomplete="off" class="h-11 text-base" />
			</div>
			<Dialog.Footer>
				<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (repeating = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
				<Button type="submit" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this line?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">{[removing?.place, removing?.label].filter(Boolean).join(': ') || 'The empty line'} is taken off the sheet{removing?.before || removing?.after ? ', with its values' : ''}.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={() => { rows = rows.filter((r) => r.key !== removing?.key); removing = null; touched(); }}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
