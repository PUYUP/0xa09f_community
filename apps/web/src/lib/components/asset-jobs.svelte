<!--
  The Jobs tab of a repair or project: what there is to do, in order
  ("Power supply", "Cabinet"), each with its status, its tasks to tick off,
  how many logbook entries and hours went into it, and (for the workshop's
  people) what it cost against its budget. Those who can edit change a status
  in place, tick tasks, and find Edit, Move and Remove (asks first) behind ⋯;
  below the list they add a job, or start from a ready-made list.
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
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import AmountField from '#lib/components/amount-field.svelte';
	import { jobLabel } from '#lib/assets.js';
	import { hoursText, JOB_STATUSES, jobsDone, jobStatusOf, spentOf } from '#lib/jobs.js';
	import { money, sum } from '#lib/money.js';
	import type { Asset, Job, JobTemplate } from '#lib/server/api.js';
	import { examples } from '#lib/examples.js';

	let { asset: a, templates = [], self, form }: { asset: Asset; /** lists to start from */ templates?: JobTemplate[]; /** the item's address */ self: string; form: Record<string, unknown> | null } = $props();

	const eg = examples();
	const jobs = $derived(a.jobs ?? []);
	const member = $derived(a.costs !== undefined);
	const word = $derived(jobLabel(a.kind).toLowerCase());
	const total = $derived(a.jobs_total ?? 0);
	const done = $derived(a.jobs_done ?? 0);
	const ticked = (j: Job) => j.tasks.filter((t) => t.done).length;
	const date = (iso: string) => new Date(iso).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' });

	// What a menu does: one hidden form, filled in and sent.
	let act = $state<{ action: string; fields: [string, string][] }>({ action: '', fields: [] });
	let actForm: HTMLFormElement | undefined = $state();
	async function send(action: string, fields: [string, string][]) {
		act = { action, fields };
		await tick();
		actForm?.requestSubmit();
	}
	function move<T extends { id: number }>(list: T[], at: number, to: number): [string, string][] {
		const ids = list.map((x) => x.id);
		ids.splice(to, 0, ...ids.splice(at, 1));
		return ids.map((id) => ['id', String(id)]);
	}

	let editing = $state<Job | null>(null);
	let removing = $state<Job | null>(null);
	type Task = Job['tasks'][number];
	let editingTask = $state<{ job: Job; task: Task } | null>(null);
	let removingTask = $state<{ job: Job; task: Task } | null>(null);
	const closeOnSave = (close: () => void) => () => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') close();
	};
	const closeDetails = ({ formElement }: { formElement: HTMLFormElement }) => async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
		await update({ reset: result.type === 'success' });
		if (result.type === 'success') formElement.closest('details')?.removeAttribute('open');
	};

	// Starting from a list: which one, and which of its jobs (all of them at first).
	let chosen = $state('');
	const template = $derived(templates.find((t) => t.id === chosen) ?? templates[0]);
	let left = $state<Record<string, boolean>>({}); // jobs taken out, by template and place
	const count = $derived(template ? template.jobs.filter((_, i) => !left[`${template.id}:${i}`]).length : 0);
	const choose = (all: boolean) => template?.jobs.forEach((_, i) => (left[`${template.id}:${i}`] = !all));
	const formError = $derived(String(form?.jobError ?? ''));
	const errorFor = $derived(String(form?.jobFor ?? ''));
</script>

{#snippet menu(label: string, at: number, of: number, onEdit: () => void, onMove: (to: number) => void, onRemove: () => void)}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="ghost" class="size-9 shrink-0 p-0" aria-label={`More for ${label}`}><Icon.More class="size-5" aria-hidden="true" /></Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end" class="min-w-44">
			<DropdownMenu.Item class="py-2.5 text-base" onSelect={onEdit}><Icon.Edit class="size-5" aria-hidden="true" />Edit</DropdownMenu.Item>
			<DropdownMenu.Item class="py-2.5 text-base" disabled={at === 0} onSelect={() => onMove(at - 1)}><Icon.MoveUp class="size-5" aria-hidden="true" />Move up</DropdownMenu.Item>
			<DropdownMenu.Item class="py-2.5 text-base" disabled={at === of - 1} onSelect={() => onMove(at + 1)}><Icon.MoveDown class="size-5" aria-hidden="true" />Move down</DropdownMenu.Item>
			<DropdownMenu.Item class="text-destructive py-2.5 text-base" onSelect={onRemove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</DropdownMenu.Item>
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/snippet}

{#snippet job(j: Job, i: number)}
	{@const st = jobStatusOf(j.status)}
	{@const over = j.status === 'done' || j.status === 'not_needed'}
	<li id={`job-${j.id}`} class="scroll-mt-24 space-y-2 p-3 sm:p-4">
		<div class="flex items-start gap-3">
			<span class="mt-2 size-2.5 shrink-0 rounded-full {st.dot}" aria-hidden="true"></span>
			<div class="min-w-0 flex-1">
				<h4 class="text-base font-semibold break-words {j.status === 'not_needed' ? 'text-muted-foreground line-through' : ''}">{j.name}</h4>
				{#if j.note}<p class="text-muted-foreground text-base break-words whitespace-pre-line">{j.note}</p>{/if}
			</div>
			{#if a.can_edit}
				<form method="POST" action="?tab=jobs&/setJob" use:enhance={() => async ({ update }) => update({ reset: false })} class="flex shrink-0 items-center gap-1">
					<input type="hidden" name="job_id" value={j.id} />
					<label for={`status-${j.id}`} class="sr-only">Status of {j.name}</label>
					<select id={`status-${j.id}`} name="status" onchange={(e) => e.currentTarget.form?.requestSubmit()} class="border-input bg-background h-9 rounded-md border px-2 text-sm">
						{#each JOB_STATUSES as s (s.value)}<option value={s.value} selected={s.value === j.status}>{s.label}</option>{/each}
					</select>
					<noscript><Button type="submit" variant="outline" class="h-9 px-2 text-sm"><Icon.Save class="size-4" aria-hidden="true" /> Save</Button></noscript>
				</form>
				{@render menu(j.name, i, jobs.length, () => (editing = j), (to) => send('?tab=jobs&/orderJobs', move(jobs, i, to)), () => (removing = j))}
			{:else}
				<span class="text-muted-foreground shrink-0 text-sm">{st.label}</span>
			{/if}
		</div>
		<div class="space-y-2 pl-5.5">
			<p class="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-sm tabular-nums empty:hidden">
				{#if j.entries}<a href={`${self}?job=${j.id}#log-title`} class="hover:text-foreground inline-flex items-center gap-1 underline"><Icon.Logbook class="size-4" aria-hidden="true" />{j.entries} {j.entries === 1 ? 'entry' : 'entries'}</a>{/if}
				{#if j.minutes}<span class="inline-flex items-center gap-1"><Icon.Clock class="size-4" aria-hidden="true" />{hoursText(j.minutes)}</span>{/if}
				{#if member && (j.cost?.totals.length || j.budget)}
					{@const b = j.budget ? spentOf(j.budget, j.cost) : undefined}
					<span class="inline-flex items-center gap-1 {b?.over ? 'text-destructive font-medium' : ''}"><Icon.Costs class="size-4" aria-hidden="true" />{sum(j.cost) || (j.budget ? money({ amount: 0, currency: j.budget.currency }) : '')}{#if j.budget}{' '}of {money(j.budget)}{/if}</span>
				{/if}
				{#if j.done_at}<span>Done {date(j.done_at)}</span>{/if}
			</p>
			<div class="flex flex-wrap items-start gap-x-4">
			{#if j.tasks.length || (a.can_edit && !over)}
				<!-- Tasks: open for the jobs being worked on, folded for the others. -->
				<details class="group open:w-full" open={j.status === 'in_progress' || j.status === 'waiting'}>
					<summary class="hover:text-foreground inline-flex h-9 cursor-pointer list-none items-center gap-1.5 text-sm font-medium [&::-webkit-details-marker]:hidden">
						<Icon.Expand class="size-4 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />{#if j.tasks.length}<span class="tabular-nums">{ticked(j)} of {j.tasks.length} {j.tasks.length === 1 ? 'task' : 'tasks'}</span>{:else}Add tasks{/if}
					</summary>
					{#if j.tasks.length}
						<ul class="mt-1">
							{#each j.tasks as t, n (t.id)}
								<li class="flex items-start gap-1">
									{#if a.can_edit}
										<form method="POST" action="?tab=jobs&/tickTask" use:enhance={() => async ({ update }) => update({ reset: false })} class="min-w-0 flex-1">
											<input type="hidden" name="job_id" value={j.id} />
											<input type="hidden" name="task_id" value={t.id} />
											<label class="flex min-h-9 cursor-pointer items-start gap-3 py-1.5 text-base">
												<input type="checkbox" name="done" value="1" checked={t.done} onchange={(e) => e.currentTarget.form?.requestSubmit()} class="mt-0.5 size-5 shrink-0" />
												<span class="min-w-0 break-words {t.done ? 'text-muted-foreground line-through' : ''}">{t.text}</span>
											</label>
											<noscript><Button type="submit" variant="outline" class="h-9 px-2 text-sm"><Icon.Save class="size-4" aria-hidden="true" /> Save</Button></noscript>
										</form>
										{@render menu(t.text, n, j.tasks.length, () => (editingTask = { job: j, task: t }), (to) => send('?tab=jobs&/orderTasks', [['job_id', String(j.id)], ...move(j.tasks, n, to)]), () => (removingTask = { job: j, task: t }))}
									{:else}
										<span class="flex items-start gap-2 py-1 text-base">
											{#if t.done}<Icon.Selected class="mt-1 size-4 shrink-0 text-green-700 dark:text-green-400" aria-hidden="true" /><span class="sr-only">Done: </span>{:else}<span class="border-muted-foreground/50 mt-1 size-4 shrink-0 rounded-sm border" aria-hidden="true"></span><span class="sr-only">To do: </span>{/if}
											<span class="min-w-0 break-words">{t.text}</span>
										</span>
									{/if}
								</li>
							{/each}
						</ul>
					{/if}
					{#if a.can_edit}
						<form method="POST" action="?tab=jobs&/addTasks" use:enhance={() => async ({ result, update }) => update({ reset: result.type === 'success' })} class="mt-1 flex items-start gap-2">
							<input type="hidden" name="job_id" value={j.id} />
							<label for={`task-${j.id}`} class="sr-only">New task for {j.name}</label>
							<Input id={`task-${j.id}`} name="text" required maxlength={200} placeholder={`A task: ${eg.is.task}`} autocomplete="off" class="h-10 text-base" />
							<Button type="submit" variant="outline" class="h-10 shrink-0 px-3 text-sm"><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Add</Button>
						</form>
					{/if}
				</details>
			{/if}
			{#if a.can_edit && !over}
				<Button href={`${self}?job=${j.id}&write=1#log-entry-form`} variant="ghost" class="-ml-2 h-9 px-2 text-sm"><Icon.NewEntry data-icon="inline-start" class="size-4" aria-hidden="true" /> Write an entry</Button>
			{/if}
			</div>
		</div>
	</li>
{/snippet}

<section class="space-y-4" aria-labelledby="jobs-title">
	<h3 id="jobs-title" class="flex flex-wrap items-baseline gap-x-2 text-lg font-semibold">
		Jobs
		{#if total}<span class="text-base font-normal {done === total ? 'text-green-700 dark:text-green-400' : 'text-muted-foreground'}">{jobsDone(done, total)}</span>{/if}
		{#if a.minutes}<span class="text-muted-foreground text-base font-normal">· {hoursText(a.minutes)} in all</span>{/if}
	</h3>
	{#if total}
		<div class="bg-foreground/10 h-2 overflow-hidden rounded-full" role="progressbar" aria-label="Jobs done" aria-valuemin={0} aria-valuemax={total} aria-valuenow={done}>
			<div class="h-full {done === total ? 'bg-green-600' : 'bg-primary'}" style:width={`${(done / total) * 100}%`}></div>
		</div>
	{/if}
	{#if formError && !errorFor}<Alert variant="destructive"><AlertDescription>{formError}</AlertDescription></Alert>{/if}

	{#if jobs.length}
		<ol class="divide-y rounded-lg border">
			{#each jobs as j, i (j.id)}{@render job(j, i)}{/each}
		</ol>
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.Jobs class="mx-auto size-10" aria-hidden="true" />
			<p>No jobs yet. Split a big {word} into jobs, and see what is done, what it took and what is next. A small one does not need any.</p>
		</div>
	{/if}

	{#if a.can_edit}
		<details class="rounded-lg border border-dashed p-3" open={errorFor === 'add'}>
			<summary class="flex min-h-8 cursor-pointer list-none items-center gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><Icon.Create class="size-5" aria-hidden="true" /> Add a job</summary>
			<form method="POST" action="?tab=jobs&/addJob" use:enhance={closeDetails} class="mt-3 space-y-3">
				{#if errorFor === 'add'}<Alert variant="destructive"><AlertDescription>{formError}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="job-name" class="text-base" required>Name</Label>
					<Input id="job-name" name="name" required maxlength={120} placeholder={eg.is.job} autocomplete="off" class="h-11 text-base" />
				</div>
				<div class="space-y-1.5">
					<Label for="job-tasks" class="text-base" optional>Tasks, one per line</Label>
					<Textarea id="job-tasks" name="tasks" rows={3} maxlength={12000} placeholder={eg.is.tasks} class="text-base" />
				</div>
				<div class="space-y-1.5">
					<Label for="job-note" class="text-base" optional>Note</Label>
					<Textarea id="job-note" name="note" rows={1} maxlength={2000} class="min-h-11 text-base" />
				</div>
				{#if member}<AmountField id="job-budget" name="budget" label="Budget" />{/if}
				<div class="flex justify-end"><Button type="submit" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add job</Button></div>
			</form>
		</details>
		{#if templates.length && template}
			<details class="rounded-lg border border-dashed p-3" open={errorFor === 'template'}>
				<summary class="flex min-h-8 cursor-pointer list-none items-center gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><Icon.Template class="size-5" aria-hidden="true" /> Start from a list</summary>
				<form method="POST" action="?tab=jobs&/addTemplate" use:enhance={closeDetails} class="mt-3 space-y-3">
					{#if errorFor === 'template'}<Alert variant="destructive"><AlertDescription>{formError}</AlertDescription></Alert>{/if}
					<div class="space-y-1.5">
						<Label for="job-template" class="text-base" required>List</Label>
						<select id="job-template" name="template" bind:value={() => template.id, (v) => (chosen = v)} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
							{#each templates as t (t.id)}<option value={t.id}>{t.name}</option>{/each}
						</select>
						<p class="text-muted-foreground text-sm">{template.description}</p>
					</div>
					<fieldset class="space-y-1">
						<legend class="mb-1 text-base font-medium">Jobs to add</legend>
						{#if template.jobs.length > 3}
							<div class="flex gap-1">
								<Button type="button" variant="ghost" class="h-9 px-2 text-sm" disabled={count === template.jobs.length} onclick={() => choose(true)}><Icon.Selected data-icon="inline-start" class="size-4" aria-hidden="true" /> Choose all</Button>
								<Button type="button" variant="ghost" class="h-9 px-2 text-sm" disabled={!count} onclick={() => choose(false)}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Choose none</Button>
							</div>
						{/if}
						<ul class="divide-y rounded-lg border">
							{#each template.jobs as j, i (`${template.id}:${i}`)}
								<li>
									<label class="flex cursor-pointer items-start gap-3 p-3">
										<input type="checkbox" name="job" value={i} checked={!left[`${template.id}:${i}`]} onchange={(e) => (left[`${template.id}:${i}`] = !e.currentTarget.checked)} class="mt-0.5 size-5 shrink-0" />
										<span class="min-w-0">
											<span class="block text-base font-medium">{j.name}</span>
											{#if j.tasks.length}<span class="text-muted-foreground block text-sm">{j.tasks.join(' · ')}</span>{/if}
										</span>
									</label>
								</li>
							{/each}
						</ul>
						<p class="text-muted-foreground text-sm">Change, add or remove anything afterwards.</p>
					</fieldset>
					<div class="flex justify-end"><Button type="submit" class="h-11 text-base" disabled={!count}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add {count} {count === 1 ? 'job' : 'jobs'}</Button></div>
				</form>
			</details>
		{/if}
	{/if}
</section>

<form bind:this={actForm} method="POST" action={act.action} use:enhance={() => async ({ update }) => update({ reset: false })} class="hidden">
	{#each act.fields as [name, value], i (i)}<input type="hidden" {name} {value} />{/each}
</form>

<Dialog.Root open={editing !== null} onOpenChange={(o) => !o && (editing = null)}>
	<Dialog.Content showCloseButton={false} class="max-h-[85svh] overflow-y-auto p-4 sm:max-w-lg">
		<Dialog.Header><Dialog.Title class="text-xl">Edit job</Dialog.Title></Dialog.Header>
		{#if editing}
			<form method="POST" action="?tab=jobs&/setJob" use:enhance={closeOnSave(() => (editing = null))} class="space-y-3">
				<input type="hidden" name="job_id" value={editing.id} />
				{#if errorFor === `job-${editing.id}`}<Alert variant="destructive"><AlertDescription>{formError}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="edit-job-name" class="text-base" required>Name</Label>
					<Input id="edit-job-name" name="name" required maxlength={120} value={editing.name} autocomplete="off" class="h-11 text-base" />
				</div>
				<div class="space-y-1.5">
					<Label for="edit-job-note" class="text-base" optional>Note</Label>
					<Textarea id="edit-job-note" name="note" rows={2} maxlength={2000} value={editing.note} class="text-base" />
				</div>
				{#if member}<AmountField id="edit-job-budget" name="budget" label="Budget" amount={editing.budget} />{/if}
				<Dialog.Footer>
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (editing = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root open={editingTask !== null} onOpenChange={(o) => !o && (editingTask = null)}>
	<Dialog.Content showCloseButton={false} class="p-4 sm:max-w-lg">
		<Dialog.Header><Dialog.Title class="text-xl">Edit task</Dialog.Title></Dialog.Header>
		{#if editingTask}
			<form method="POST" action="?tab=jobs&/setTask" use:enhance={closeOnSave(() => (editingTask = null))} class="space-y-3">
				<input type="hidden" name="job_id" value={editingTask.job.id} />
				<input type="hidden" name="task_id" value={editingTask.task.id} />
				{#if errorFor === `task-${editingTask.task.id}`}<Alert variant="destructive"><AlertDescription>{formError}</AlertDescription></Alert>{/if}
				<div class="space-y-1.5">
					<Label for="edit-task" class="text-base" required>Task</Label>
					<Input id="edit-task" name="text" required maxlength={200} value={editingTask.task.text} autocomplete="off" class="h-11 text-base" />
				</div>
				<Dialog.Footer>
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (editingTask = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>

{#snippet ask(open: boolean, title: string, text: string, close: () => void, yes: () => void)}
	<AlertDialog.Root {open} onOpenChange={(o) => !o && close()}>
		<AlertDialog.Content>
			<AlertDialog.Header>
				<AlertDialog.Title class="text-xl">{title}</AlertDialog.Title>
				<AlertDialog.Description class="text-base">{text}</AlertDialog.Description>
			</AlertDialog.Header>
			<AlertDialog.Footer>
				<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={yes}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
			</AlertDialog.Footer>
		</AlertDialog.Content>
	</AlertDialog.Root>
{/snippet}
{@render ask(
	removing !== null,
	`Remove ${removing?.name}?`,
	`Its ${removing?.tasks.length ? 'tasks go too' : 'name goes'}. Its logbook entries, parts${member ? ' and costs' : ''} stay with the ${word}, in no job.`,
	() => (removing = null),
	() => {
		const j = removing;
		removing = null;
		if (j) send('?tab=jobs&/deleteJob', [['job_id', String(j.id)]]);
	}
)}
{@render ask(
	removingTask !== null,
	'Remove this task?',
	`“${removingTask?.task.text}” is taken off ${removingTask?.job.name}.`,
	() => (removingTask = null),
	() => {
		const r = removingTask;
		removingTask = null;
		if (r) send('?tab=jobs&/deleteTask', [['job_id', String(r.job.id)], ['task_id', String(r.task.id)]]);
	}
)}
