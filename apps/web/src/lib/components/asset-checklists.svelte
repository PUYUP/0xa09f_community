<!--
  The checklists of a repair or project (in its Jobs tab): gone through one
  thing after the other, each passed, failed or not needed, with a value or a
  note. Finishing one writes what it found into the logbook and closes it; it
  can be run again. Those who can edit check, change, finish and remove (asks
  first), and add one: ready, used before, or their own. Without JavaScript
  every button is a form of its own.
-->
<script lang="ts">
	import { tick } from 'svelte';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EntryJobFields from '#lib/components/entry-job-fields.svelte';
	import { jobLabel } from '#lib/assets.js';
	import { openFirst } from '#lib/jobs.js';
	import { bySection, countsText, listText, RESULTS } from '#lib/readings.js';
	import type { Asset, CheckItem, CheckResult, Checklist, ChecklistStarts } from '#lib/server/api.js';
	import { examples } from '#lib/examples.js';

	let { asset: a, lists, starts, self, form }: { asset: Asset; lists: Checklist[]; starts: ChecklistStarts | null; /** the item's address */ self: string; form: Record<string, unknown> | null } = $props();

	const eg = examples();
	const word = $derived(jobLabel(a.kind).toLowerCase());
	const jobs = $derived(a.jobs ?? []);
	const open = $derived(lists.filter((k) => !k.finished_at));
	const finished = $derived(lists.filter((k) => k.finished_at));
	const error = $derived(String(form?.checkError ?? ''));
	const date = (iso: string) => new Date(iso).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' });
	const ICON = { pass: Icon.Selected, fail: Icon.Failed, na: Icon.NotNeeded } as const;
	const ON = { pass: 'bg-green-700 text-white border-green-700', fail: 'bg-destructive text-white border-destructive', na: 'bg-zinc-600 text-white border-zinc-600' } as const;

	// What was pressed shows at once; the page is not loaded again for it.
	type Mark = Pick<CheckItem, 'result' | 'value' | 'note'>;
	let marks = $state<Record<number, Mark>>({});
	const now = (i: CheckItem): CheckItem => ({ ...i, ...marks[i.id] });
	const nowOf = (k: Checklist) => k.items.map(now);
	let failures = $state<Record<number, string>>({}); // by item: what was not saved
	let noting = $state<Record<number, boolean>>({});
	type Sent = { result: { type: string; data?: Record<string, unknown> }; update: (o?: { reset?: boolean; invalidateAll?: boolean }) => Promise<void> };
	const marking = (i: CheckItem) => ({ formData }: { formData: FormData }) => {
		const was = marks[i.id];
		const at = now(i);
		const text = (k: string) => String(formData.get(k) ?? '').trim();
		marks[i.id] = {
			result: formData.has('result') ? (text('result') as CheckResult) : at.result,
			value: formData.has('value') ? text('value') : at.value,
			note: formData.has('note') ? text('note') : at.note
		};
		return async ({ result }: Sent) => {
			delete failures[i.id];
			if (result.type === 'success') return;
			if (was) marks[i.id] = was;
			else delete marks[i.id];
			failures[i.id] = String(result.data?.checkError ?? 'That was not saved. Check your connection and try again.');
		};
	};

	let editing = $state<Checklist | null>(null);
	let finishing = $state<Checklist | null>(null);
	let doneWithJob = $state(false);
	const closing = (close: () => void) => () => async ({ result, update }: Sent) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') {
			marks = {};
			close();
		}
	};

	// A new one: what it starts from.
	let chosen = $state('');
	let addOpen = $state(false);
	const start = $derived(chosen || (starts?.templates[0] ? `ready:${starts.templates[0].id}` : starts?.own[0] ? `own:${starts.own[0].id}` : 'empty'));
	const ready = $derived(starts?.templates.find((t) => start === `ready:${t.id}`));
	const own = $derived(starts?.own.find((o) => start === `own:${o.id}`));
</script>

{#snippet found(i: CheckItem)}
	{@const R = i.result ? ICON[i.result] : undefined}
	<span class="flex items-start gap-2 py-1 text-base">
		{#if R}<R class="mt-1 size-4 shrink-0 {i.result === 'pass' ? 'text-green-700 dark:text-green-400' : i.result === 'fail' ? 'text-destructive' : 'text-muted-foreground'}" aria-hidden="true" />{:else}<span class="border-muted-foreground/50 mt-1 size-4 shrink-0 rounded-sm border" aria-hidden="true"></span>{/if}
		<span class="min-w-0 break-words">
			<span class="sr-only">{RESULTS.find((r) => r.value === i.result)?.label ?? 'Not checked'}: </span>{i.text}{#if i.value}<span class="tabular-nums"> ({i.value})</span>{/if}
			{#if i.note}<span class="text-muted-foreground block text-sm">{i.note}</span>{/if}
		</span>
	</span>
{/snippet}

{#snippet check(k: Checklist, item: CheckItem)}
	{@const i = now(item)}
	{@const more = i.result === 'fail' || !!i.value || !!i.note || noting[i.id]}
	<li class="space-y-2 py-2.5">
		<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
			<p class="min-w-0 flex-1 basis-56 text-base break-words {i.result === 'na' ? 'text-muted-foreground' : ''}">{i.text}</p>
			<form method="POST" action="?tab=jobs&/checkItem" use:enhance={marking(item)} class="flex shrink-0 gap-1" aria-label={i.text}>
				<input type="hidden" name="list_id" value={k.id} />
				<input type="hidden" name="item_id" value={i.id} />
				{#each RESULTS as r (r.value)}
					{@const on = i.result === r.value}
					{@const R = ICON[r.value]}
					<!-- Pressed again: not checked after all. -->
					<button type="submit" name="result" value={on ? '' : r.value} aria-pressed={on} class="focus-visible:ring-ring/50 inline-flex h-10 items-center gap-1 rounded-md border px-2.5 text-sm font-medium focus-visible:ring-3 focus-visible:outline-none {on ? ON[r.value] : 'hover:bg-muted'}">
						<R class="size-4" aria-hidden="true" />{r.value === 'pass' ? 'Pass' : r.value === 'fail' ? 'Fail' : 'N/A'}
					</button>
				{/each}
			</form>
			{#if !more}<button type="button" class="text-muted-foreground hover:text-foreground inline-flex h-10 shrink-0 items-center gap-1 text-sm underline" aria-label={`Add a value or note: ${i.text}`} onclick={async () => { noting[i.id] = true; await tick(); document.getElementById(`check-value-${i.id}`)?.focus(); }}><Icon.Note class="size-4" aria-hidden="true" />Note</button>{/if}
		</div>
		{#if more}
			<form method="POST" action="?tab=jobs&/checkItem" use:enhance={marking(item)} class="grid grid-cols-[7rem_1fr] gap-2">
				<input type="hidden" name="list_id" value={k.id} />
				<input type="hidden" name="item_id" value={i.id} />
				<label class="sr-only" for={`check-value-${i.id}`}>Value: {i.text}</label>
				<Input id={`check-value-${i.id}`} name="value" value={i.value ?? ''} onchange={(e) => e.currentTarget.form?.requestSubmit()} maxlength={60} placeholder="Value" autocomplete="off" class="h-10 text-base tabular-nums" />
				<label class="sr-only" for={`check-note-${i.id}`}>Note: {i.text}</label>
				<Input id={`check-note-${i.id}`} name="note" value={i.note ?? ''} onchange={(e) => e.currentTarget.form?.requestSubmit()} maxlength={300} placeholder={i.result === 'fail' ? 'What is wrong' : 'Note'} autocomplete="off" class="h-10 text-base" />
				<noscript><Button type="submit" variant="outline" class="h-9 px-2 text-sm"><Icon.Save class="size-4" aria-hidden="true" /> Save</Button></noscript>
			</form>
		{/if}
		{#if failures[i.id]}<p class="text-destructive text-sm" role="alert">{failures[i.id]}</p>{/if}
	</li>
{/snippet}

{#snippet remove(k: Checklist)}
	<form method="POST" action="?tab=jobs&/deleteChecklist" use:enhance={() => async ({ update }) => update({ reset: false })}>
		<input type="hidden" name="list_id" value={k.id} />
		<ConfirmSubmit title={`Remove “${k.name}”?`} description={k.entry_id ? 'The logbook entry it wrote stays.' : 'What was checked on it goes too. This cannot be undone.'} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 px-3 text-sm">
			<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
		</ConfirmSubmit>
	</form>
{/snippet}

<section class="space-y-4" aria-labelledby="checklists-title">
	<h3 id="checklists-title" class="flex items-baseline gap-2 text-lg font-semibold">Checklists {#if lists.length}<span class="text-muted-foreground text-base font-normal">{lists.length}</span>{/if}</h3>
	{#if error && form?.checkFor === 0}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
	{#if !lists.length}<p class="text-muted-foreground text-base">Go through the same steps every time: what came in with it, safe to power up, the final test. A finished checklist goes into the logbook.</p>{/if}

	{#each open as k (k.id)}
		{@const items = nowOf(k)}
		{@const checked = items.filter((i) => i.result).length}
		<details id={`checklist-${k.id}`} class="group scroll-mt-24 rounded-lg border" open>
			<summary class="flex cursor-pointer list-none items-start gap-2 p-3 [&::-webkit-details-marker]:hidden">
				<Icon.Expand class="mt-0.5 size-5 shrink-0 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />
				<span class="min-w-0 flex-1">
					<span class="block text-base font-semibold break-words">{k.name}</span>
					<span class="text-muted-foreground block text-sm tabular-nums">{checked ? countsText(items) : `${items.length} to check`}{#if k.job}{' '}· {k.job.name}{/if}</span>
				</span>
			</summary>
			<div class="space-y-3 px-3 pb-3">
				<div class="bg-foreground/10 h-2 overflow-hidden rounded-full" role="progressbar" aria-label={`Checked on ${k.name}`} aria-valuemin={0} aria-valuemax={items.length} aria-valuenow={checked}>
					<div class="h-full {checked === items.length ? 'bg-green-600' : 'bg-primary'}" style:width={`${(checked / items.length) * 100}%`}></div>
				</div>
				{#if k.note}<p class="text-base break-words whitespace-pre-line">{k.note}</p>{/if}
				{#each bySection(k.items) as s, n (n)}
					<div>
						{#if s.section}<h4 class="border-b pb-1 text-base font-semibold">{s.section}</h4>{/if}
						<ul class="divide-y">
							{#each s.items as i (i.id)}{#if a.can_edit}{@render check(k, i)}{:else}<li>{@render found(i)}</li>{/if}{/each}
						</ul>
					</div>
				{/each}
				{#if a.can_edit}
					<div class="flex flex-wrap items-center justify-between gap-2 border-t pt-3">
						<div class="-ml-2 flex gap-1">
							<Button type="button" variant="ghost" class="h-10 px-3 text-sm" onclick={() => (editing = k)}><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Edit</Button>
							{@render remove(k)}
						</div>
						<Button type="button" class="h-11 text-base" disabled={!checked} onclick={() => { doneWithJob = false; finishing = k; }}><Icon.Checklist data-icon="inline-start" class="size-5" aria-hidden="true" /> Finish</Button>
					</div>
				{/if}
			</div>
		</details>
	{/each}

	{#if finished.length}
		<ul class="divide-y rounded-lg border">
			{#each finished as k (k.id)}
				<li id={`checklist-${k.id}`} class="scroll-mt-24">
					<details class="group">
						<summary class="flex cursor-pointer list-none items-start gap-2 p-3 [&::-webkit-details-marker]:hidden">
							<Icon.Expand class="mt-0.5 size-5 shrink-0 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />
							<span class="min-w-0 flex-1">
								<span class="flex flex-wrap items-baseline gap-x-3"><span class="text-base font-semibold break-words">{k.name}</span><span class="inline-flex items-center gap-1.5 text-sm"><span class="size-2.5 rounded-full {k.failed ? 'bg-red-600' : 'bg-green-600'}" aria-hidden="true"></span>{countsText(k.items)}</span></span>
								<span class="text-muted-foreground block text-sm">Finished {date(k.finished_at!)}{#if k.finished_by}{' '}by {k.finished_by}{/if}{#if k.job}{' '}· {k.job.name}{/if}</span>
							</span>
						</summary>
						<div class="space-y-3 px-3 pb-3">
							{#if k.note}<p class="text-base break-words whitespace-pre-line">{k.note}</p>{/if}
							{#each bySection(k.items) as s, n (n)}
								<div>
									{#if s.section}<h4 class="text-base font-semibold">{s.section}</h4>{/if}
									<ul>{#each s.items as i (i.id)}<li>{@render found(i)}</li>{/each}</ul>
								</div>
							{/each}
							<div class="-ml-2 flex flex-wrap gap-1">
								{#if k.entry_id}<Button href={`${self}?log_from=${k.entry_id}#log-entry-${k.entry_id}`} variant="ghost" class="h-10 px-3 text-sm"><Icon.Logbook data-icon="inline-start" class="size-4" aria-hidden="true" /> In the logbook</Button>{/if}
								{#if a.can_edit}
									<form method="POST" action="?tab=jobs&/runAgain" use:enhance={() => async ({ update }) => update({ reset: false })}>
										<input type="hidden" name="list_id" value={k.id} />
										<input type="hidden" name="name" value={k.name} />
										<input type="hidden" name="job_id" value={k.job?.id ?? 0} />
										<Button type="submit" variant="ghost" class="h-10 px-3 text-sm"><Icon.Retry data-icon="inline-start" class="size-4" aria-hidden="true" /> Run again</Button>
									</form>
									{@render remove(k)}
								{/if}
							</div>
						</div>
					</details>
				</li>
			{/each}
		</ul>
	{/if}

	{#if a.can_edit && starts}
		<details class="rounded-lg border border-dashed p-3" open={addOpen || form?.checkFor === 'add'} ontoggle={(e) => (addOpen = e.currentTarget.open)}>
			<summary class="flex min-h-8 cursor-pointer list-none items-center gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><Icon.Create class="size-5" aria-hidden="true" /> Add a checklist</summary>
			<form method="POST" action="?tab=jobs&/addChecklist" use:enhance={closing(() => (addOpen = false))} class="mt-3 space-y-3">
				{#if error && form?.checkFor === 'add'}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="check-start" class="text-base" required>Start from</Label>
					<select id="check-start" name="start" bind:value={() => start, (v) => (chosen = v)} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
						{#if starts.templates.length}<optgroup label="Ready checklists">{#each starts.templates as t (t.id)}<option value={`ready:${t.id}`}>{t.name}</option>{/each}</optgroup>{/if}
						{#if starts.own.length}<optgroup label="Used in this workshop">{#each starts.own as o (o.id)}<option value={`own:${o.id}`}>{o.name} ({o.rows} to check, {o.item})</option>{/each}</optgroup>{/if}
						<optgroup label="Your own"><option value="empty">A new checklist</option></optgroup>
					</select>
					{#if ready}<p class="text-muted-foreground text-sm">{ready.description}</p>
						<ul class="text-muted-foreground list-inside list-disc text-sm">{#each ready.sections as s (s.section)}<li><span class="font-medium">{s.section}:</span> {s.items.join(' · ')}</li>{/each}</ul>
					{:else if own}<p class="text-muted-foreground text-sm">The same things to check, without the results.</p>{/if}
				</div>
				{#key start}
					<div class="space-y-1.5">
						<Label for="check-name" class="text-base" required>Name</Label>
						<Input id="check-name" name="name" required maxlength={120} value={ready?.name ?? own?.name ?? ''} placeholder={eg.is.checklist} autocomplete="off" class="h-11 text-base" />
					</div>
				{/key}
				{#if start === 'empty'}{@render itemsField('check-items', '')}{/if}
				{#if jobs.length}{@render jobField('check-job', 0)}{/if}
				<div class="flex justify-end"><Button type="submit" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add checklist</Button></div>
			</form>
		</details>
	{/if}
</section>

{#snippet itemsField(id: string, text: string)}
	<div class="space-y-1.5">
		<Label for={id} class="text-base" required>What to check, one per line</Label>
		<Textarea {id} name="items" required rows={8} maxlength={60000} value={text} placeholder={eg.is.checks} class="text-base" />
		<p class="text-muted-foreground text-sm">A line that ends with a colon starts a section.</p>
	</div>
{/snippet}

{#snippet jobField(id: string, job: number)}
	<div class="space-y-1.5">
		<Label for={id} class="text-base" optional>Job</Label>
		<select {id} name="job_id" class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
			<option value="0">No job in particular</option>
			{#each openFirst(jobs) as j (j.id)}<option value={j.id} selected={j.id === job}>{j.name}</option>{/each}
		</select>
	</div>
{/snippet}

<Dialog.Root open={editing !== null} onOpenChange={(o) => !o && (editing = null)}>
	<Dialog.Content showCloseButton={false} class="max-h-[85svh] overflow-y-auto p-4 sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Edit checklist</Dialog.Title>
			<Dialog.Description class="text-base">What you leave as it is keeps its result. A line you reword is checked again.</Dialog.Description>
		</Dialog.Header>
		{#if editing}
			<form method="POST" action="?tab=jobs&/setChecklist" use:enhance={closing(() => (editing = null))} class="space-y-3">
				<input type="hidden" name="list_id" value={editing.id} />
				<input type="hidden" name="version" value={editing.version} />
				{#if error && form?.checkFor === editing.id}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="edit-check-name" class="text-base" required>Name</Label>
					<Input id="edit-check-name" name="name" required maxlength={120} value={editing.name} autocomplete="off" class="h-11 text-base" />
				</div>
				<div class="space-y-1.5">
					<Label for="edit-check-note" class="text-base" optional>Note</Label>
					<Textarea id="edit-check-note" name="note" rows={1} maxlength={2000} value={editing.note ?? ''} class="min-h-11 text-base" />
				</div>
				{@render itemsField('edit-check-items', listText(editing.items))}
				{#if jobs.length}{@render jobField('edit-check-job', editing.job?.id ?? 0)}{/if}
				<Dialog.Footer>
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (editing = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root open={finishing !== null} onOpenChange={(o) => !o && (finishing = null)}>
	<Dialog.Content showCloseButton={false} class="max-h-[85svh] overflow-y-auto p-4 sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Finish “{finishing?.name}”?</Dialog.Title>
			<Dialog.Description class="text-base">{finishing ? countsText(nowOf(finishing)) : ''}. This goes into the logbook of this {word}, what failed first. The checklist can no longer be changed after that; you can run it again.</Dialog.Description>
		</Dialog.Header>
		{#if finishing}
			<form method="POST" action="?tab=jobs&/finishChecklist" use:enhance={closing(() => (finishing = null))} class="space-y-4">
				<input type="hidden" name="list_id" value={finishing.id} />
				{#if error && form?.checkFor === finishing.id}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				<EntryJobFields id="finish-check" />
				{#if finishing.job}
					<label class="flex min-h-11 cursor-pointer items-center gap-3 rounded-md border px-3 py-2 text-base has-checked:border-primary has-checked:bg-primary/5">
						<input type="checkbox" name="finished_job" value="1" bind:checked={doneWithJob} class="size-5 shrink-0" />
						<span>This finishes the job “{finishing.job.name}”</span>
					</label>
				{/if}
				<Dialog.Footer>
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (finishing = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Checklist data-icon="inline-start" class="size-5" aria-hidden="true" /> Finish</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
