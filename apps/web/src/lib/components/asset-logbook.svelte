<!--
  A device's or tool's logbook on its page: dated entries of what was done or
  found, newest first, on a timeline. Members add entries (devices: with a
  repair status change, if wanted); an entry's author or a workshop admin can
  edit or remove it (removal asks first). Plain forms: works without
  JavaScript.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import { kindOf, statusLabel, STATUSES } from '#lib/assets.js';
	import type { Asset, LogEntry } from '#lib/server/api.js';

	let { asset: a, form }: { asset: Asset; form: Record<string, unknown> | null } = $props();

	const entries = $derived(a.log ?? []);
	const SHOWN = 10; // older entries fold away
	const kindName = $derived(kindOf(a.kind).label.toLowerCase());
	const when = (iso: string) =>
		new Date(iso).toLocaleString('en-US', { day: 'numeric', month: 'short', year: 'numeric', hour: 'numeric', minute: '2-digit' });
	const edited = (e: LogEntry) => new Date(e.updated_at).getTime() - new Date(e.created_at).getTime() > 60_000;

	function grow(el: HTMLTextAreaElement) {
		el.style.height = 'auto';
		el.style.height = `${el.scrollHeight}px`;
	}
	const textareaClass =
		'border-input focus-visible:ring-ring/50 bg-background w-full resize-none overflow-hidden rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none';

	// Opening the editor: sized to the text, the cursor at its end.
	function openEditor(e: Event) {
		const details = e.currentTarget as HTMLDetailsElement;
		const area = details.querySelector('textarea');
		if (!details.open || !area) return;
		grow(area);
		area.focus();
		area.setSelectionRange(area.value.length, area.value.length);
	}

	function cancelEdit(e: MouseEvent) {
		const formEl = (e.currentTarget as HTMLButtonElement).form;
		formEl?.reset();
		formEl?.closest('details')?.removeAttribute('open');
	}
</script>

{#snippet entry(e: LogEntry)}
	<!-- While the entry is being edited, its text shows only in the editor. -->
	<li class="group/entry relative">
		<span class="absolute top-1.5 -left-[1.6rem] size-3 rounded-full ring-4 ring-background {e.status ? 'bg-primary' : 'bg-muted-foreground/60'}" aria-hidden="true"></span>
		<p class="text-muted-foreground text-sm">
			<time datetime={e.created_at}>{when(e.created_at)}</time>{#if e.by}{' '}· {e.by}{/if}{#if edited(e)}{' '}· edited{/if}
		</p>
		{#if e.status}
			<Badge variant="secondary" class="mt-1">Status: {statusLabel(e.status)}</Badge>
		{/if}
		{#if e.body}<p class="mt-1 text-base break-words whitespace-pre-line group-has-[details[open]]/entry:hidden">{e.body}</p>{/if}
		{#if form?.logError && form?.logId === e.id}<Alert variant="destructive" class="mt-2"><AlertDescription>{form.logError}</AlertDescription></Alert>{/if}
		{#if e.can_edit}
			<details class="group mt-1" ontoggle={openEditor}>
				<summary class="text-muted-foreground hover:text-foreground inline-flex h-9 cursor-pointer list-none items-center gap-1.5 text-sm font-medium group-open:hidden">
					<Icon.Edit class="size-4" aria-hidden="true" />Edit entry
				</summary>
				<form id={`log-${e.id}`} method="POST" action="?/updateLog" use:enhance={() => async ({ update }) => update({ reset: false })} class="mt-2 space-y-2">
					<input type="hidden" name="entry_id" value={e.id} />
					<label for={`log-body-${e.id}`} class="sr-only">Entry text</label>
					<textarea id={`log-body-${e.id}`} name="body" rows="2" maxlength="5000" value={e.body} defaultValue={e.body} oninput={(ev) => grow(ev.currentTarget)} class={textareaClass}></textarea>
				</form>
				<div class="mt-2 flex flex-wrap items-center justify-between gap-2">
					<form method="POST" action="?/deleteLog" use:enhance>
						<input type="hidden" name="entry_id" value={e.id} />
						<ConfirmSubmit title="Remove this logbook entry?" description={e.status ? 'The entry goes; the repair status stays as it is. This cannot be undone.' : 'It is removed for everyone. This cannot be undone.'} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 text-base">
							<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
						</ConfirmSubmit>
					</form>
					<div class="flex gap-2">
						<Button type="button" variant="ghost" class="h-10 text-base" form={`log-${e.id}`} onclick={cancelEdit}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
						<Button type="submit" class="h-10 text-base" form={`log-${e.id}`}><Icon.Save data-icon="inline-start" class="size-4" aria-hidden="true" /> Save</Button>
					</div>
				</div>
			</details>
		{/if}
	</li>
{/snippet}

<section class="space-y-4" aria-labelledby="log-title">
	<h3 id="log-title" class="flex items-center gap-2 text-lg font-semibold">
		<Icon.Logbook class="text-muted-foreground size-5" aria-hidden="true" />Logbook
		<span class="text-muted-foreground font-normal">{entries.length}</span>
	</h3>

	{#if a.can_edit}
		<form
			method="POST"
			action="?/addLog"
			use:enhance={() => async ({ result, update }) => {
				await update({ reset: result.type === 'success' });
			}}
			class="bg-muted/40 space-y-3 rounded-lg border p-4"
		>
			{#if form?.logError && !form?.logId}<Alert variant="destructive"><AlertDescription>{form.logError}</AlertDescription></Alert>{/if}
			<div class="space-y-1.5">
				<Label for="log-body" class="text-base">What did you do or find?</Label>
				<textarea
					id="log-body"
					name="body"
					rows="2"
					maxlength="5000"
					placeholder={a.kind === 'device' ? 'Replaced C12 and C13. Hum gone, FM still weak.' : 'Calibrated against the reference. Within spec.'}
					oninput={(ev) => grow(ev.currentTarget)}
					class={textareaClass}
				></textarea>
			</div>
			{#if a.kind === 'device'}
				<div class="space-y-1.5">
					<Label for="log-status" class="text-base">Repair status</Label>
					<select id="log-status" name="status" class="border-input bg-background h-11 w-full rounded-md border px-3 text-base sm:w-auto">
						{#each STATUSES as st (st.value)}<option value={st.value} selected={a.status === st.value}>{st.label}</option>{/each}
					</select>
				</div>
			{/if}
			<p class="text-muted-foreground flex items-start gap-1.5 text-sm"><Icon.Info class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Anyone who can see this {kindName} can read its logbook.</p>
			<Button type="submit" class="h-11 w-full text-base sm:w-auto"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add to logbook</Button>
		</form>
	{/if}

	{#if entries.length}
		<ol class="border-muted ml-1.5 space-y-5 border-l-2 pl-5">
			{#each entries.slice(0, SHOWN) as e (e.id)}{@render entry(e)}{/each}
		</ol>
		{#if entries.length > SHOWN}
			<details class="group">
				<summary class="hover:bg-muted inline-flex h-11 cursor-pointer list-none items-center gap-2 rounded-md border px-4 text-base font-medium group-open:hidden">
					<Icon.Expand class="size-5" aria-hidden="true" />Show {entries.length - SHOWN} older {entries.length - SHOWN === 1 ? 'entry' : 'entries'}
				</summary>
				<ol class="border-muted ml-1.5 space-y-5 border-l-2 pl-5">
					{#each entries.slice(SHOWN) as e (e.id)}{@render entry(e)}{/each}
				</ol>
			</details>
		{/if}
	{:else}
		<p class="text-muted-foreground text-base">No entries yet.{#if a.can_edit}{' '}Write down what you do and find, step by step: it helps the next time, and others.{/if}</p>
	{/if}
</section>
