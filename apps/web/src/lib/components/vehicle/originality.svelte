<!--
  The Originality tab of a vehicle: which parts are as they were, which were
  restored, and which are new and since when. Anyone who can see the vehicle
  reads it; its workshop keeps it, here or with a part's bag.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { MARKS, markOf, type OriginalPart } from '#lib/vehicle/bags.js';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, self, form }: { asset: Asset; self: string; form: Record<string, unknown> | null } = $props();

	const parts = $derived(a.originality ?? []);
	// By mark, in the order of the charter: what is original first.
	const groups = $derived(MARKS.map((m) => ({ ...m, parts: parts.filter((p) => p.mark === m.value) })).filter((g) => g.parts.length));
	const error = $derived(String(form?.originalError ?? ''));
	const errorFor = $derived(Number(form?.originalFor ?? -1)); // 0: the new one
	let editing = $state<OriginalPart | null>(null);
	let mark = $state('');

	type Sent = { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> };
	const closing = () => async ({ result, update }: Sent) => {
		await update({ reset: false });
		if (result.type === 'success') editing = null;
	};
</script>

{#snippet fields(id: string, p?: OriginalPart)}
	<div class="grid gap-3 sm:grid-cols-2">
		<div class="space-y-1.5 sm:col-span-2">
			<Label for={`${id}-what`} class="text-base" required>Part</Label>
			<Input id={`${id}-what`} name="component" required maxlength={120} value={p?.component ?? ''} autocomplete="off" placeholder="Front fender, left" class="h-11 text-base" />
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-mark`} class="text-base" required>How original</Label>
			<select id={`${id}-mark`} name="mark" required bind:value={mark} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
				<option value="">Choose</option>
				{#each MARKS as m (m.value)}<option value={m.value}>{m.label}</option>{/each}
			</select>
			<p class="text-muted-foreground min-h-5 text-sm" aria-live="polite">{markOf(mark)?.hint ?? ''}</p>
		</div>
		<div class="space-y-1.5">
			<Label for={`${id}-year`} class="text-base" optional>Year of the part, or of the work</Label>
			<Input id={`${id}-year`} name="year" inputmode="numeric" pattern={'[0-9]{4}'} maxlength={4} value={p?.year ?? ''} autocomplete="off" placeholder="1986" class="h-11 text-base tabular-nums" />
		</div>
		<div class="space-y-1.5 sm:col-span-2">
			<Label for={`${id}-note`} class="text-base" optional>How one can tell</Label>
			<Input id={`${id}-note`} name="note" maxlength={500} value={p?.note ?? ''} autocomplete="off" placeholder="Date code 7/86 in the glass" class="h-11 text-base" />
		</div>
	</div>
{/snippet}

<section class="space-y-5" aria-labelledby="originality-title">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="min-w-0 space-y-1">
			<h3 id="originality-title" class="flex items-baseline gap-2 text-lg font-semibold">Originality <span class="text-muted-foreground text-base font-normal">{parts.length}</span></h3>
			<p class="text-muted-foreground max-w-prose text-base">What is as it was, and what was made new and when. In the words of the Charter of Turin, the one for historic vehicles.</p>
			{#if a.can_edit}<p class="text-muted-foreground flex items-start gap-1.5 text-sm">{#if a.people_only}<Icon.Private class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Only people in this workshop see this vehicle, and this list.{:else}<Icon.Show class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Anyone who can see this vehicle reads this list.{/if}</p>{/if}
		</div>
		{#if a.can_edit}
			<Button type="button" class="h-11 w-full text-base sm:w-auto" onclick={() => ((mark = ''), (editing = { id: 0, component: '', mark: 'original' }))}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a part</Button>
		{/if}
	</div>
	{#if error && !editing}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}

	{#each groups as g (g.value)}
		<div class="space-y-2">
			<h4 class="text-base font-semibold">{g.label} <span class="text-muted-foreground font-normal tabular-nums">{g.parts.length}</span></h4>
			<ul class="divide-y rounded-lg border">
				{#each g.parts as p (p.id)}
					<li class="p-3">
						<div class="flex items-start justify-between gap-4">
							<div class="min-w-0">
								<p class="text-base font-medium break-words">{p.component}</p>
								{#if p.note}<p class="text-muted-foreground text-sm break-words">{p.note}</p>{/if}
								{#if p.bag}<p class="text-sm"><a href={`${self}/bags/${p.bag}`} class="text-muted-foreground inline-flex items-center gap-1 underline"><Icon.Bag class="size-3.5" aria-hidden="true" />Bag {p.bag}</a></p>{/if}
							</div>
							<span class="flex shrink-0 items-center gap-2">
								{#if g.short.length === 2}<Badge variant="outline" title={g.label}>{g.short}</Badge>{/if}
								{#if p.year}<span class="font-mono text-base tabular-nums">{p.year}</span>{/if}
							</span>
						</div>
						{#if a.can_edit}
							<div class="mt-1 -ml-2 flex gap-1">
								<Button type="button" variant="ghost" class="h-9 px-2 text-sm" onclick={() => ((mark = p.mark), (editing = p))}><Icon.Edit data-icon="inline-start" class="size-4" aria-hidden="true" /> Edit</Button>
								<form method="POST" action="?tab=originality&/deleteOriginal" use:enhance={() => async ({ update }) => update({ reset: false })}>
									<input type="hidden" name="original_id" value={p.id} />
									<ConfirmSubmit title={`Remove “${p.component}”?`} description="It is taken off this list. Its bag, if it has one, stays." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-9 px-2 text-sm">
										<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
									</ConfirmSubmit>
								</form>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		</div>
	{:else}
		<EmptyState compact icon={Icon.Originality} title="Nothing said yet" text="Say of each part whether it is original, restored or new, and from when. It is what a buyer, an inspector and your future self will ask." />
	{/each}

	<details class="rounded-lg border px-3 py-2">
		<summary class="flex min-h-9 cursor-pointer list-none items-center justify-between gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><span class="flex items-center gap-2"><Icon.Help class="size-5" aria-hidden="true" />What the marks mean</span><Icon.Expand class="size-5 shrink-0" aria-hidden="true" /></summary>
		<dl class="space-y-2 pt-2 pb-1 text-base">
			{#each MARKS as m (m.value)}<div><dt class="font-medium">{m.label}</dt><dd class="text-muted-foreground">{m.hint}.</dd></div>{/each}
		</dl>
	</details>
</section>

<Dialog.Root open={editing !== null} onOpenChange={(o) => !o && (editing = null)}>
	<Dialog.Content showCloseButton={false} class="max-h-[85svh] overflow-y-auto p-4 sm:max-w-xl">
		<Dialog.Header><Dialog.Title class="text-xl">{editing?.id ? 'Edit the part' : 'Add a part'}</Dialog.Title></Dialog.Header>
		{#if editing}
			<form method="POST" action={`?tab=originality&/${editing.id ? 'setOriginal' : 'addOriginal'}`} use:enhance={closing} class="space-y-3">
				<input type="hidden" name="original_id" value={editing.id} />
				{#if error && errorFor === editing.id}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
				{@render fields(`original-${editing.id}`, editing.id ? editing : undefined)}
				<Dialog.Footer>
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (editing = null)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
