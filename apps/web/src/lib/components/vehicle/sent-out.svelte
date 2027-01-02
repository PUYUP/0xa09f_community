<!--
  What is out at a specialist (the workshop's people only): who has it, for
  what, since when and until when. Every part is ticked off when it is back,
  or said why it never will be: only then the shipment is closed.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { money } from '#lib/money.js';
	import { boughtOn, localDay } from '#lib/receipts.js';
	import { daysBetween, inDays, sentPartName, stillOut, type SentOut, type SentPart } from '#lib/vehicle/bags.js';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, list, self, form }: { asset: Asset; list: SentOut[]; self: string; form: Record<string, unknown> | null } = $props();

	const today = localDay();
	const open = $derived(list.filter((s) => s.open));
	const closed = $derived(list.filter((s) => !s.open));
	const error = $derived(String(form?.sentError ?? ''));
	const errorFor = $derived(Number(form?.sentFor ?? -1));
	// Ticking parts off: which shipment, and what was chosen for each part.
	let ticking = $state(0);
	let chosen = $state<Record<number, string>>({});
	function tick(s: SentOut) {
		ticking = ticking === s.id ? 0 : s.id;
		chosen = Object.fromEntries(s.parts.map((p) => [p.id, p.state]));
	}
	const allBack = (s: SentOut) => (chosen = { ...chosen, ...Object.fromEntries(stillOut(s).map((p) => [p.id, 'back'])) });
	const when = (s: SentOut) => {
		if (!s.promised_on) return `gone for ${inDays(Math.max(0, daysBetween(s.sent_on, today)))}, no day promised`;
		const left = daysBetween(today, s.promised_on);
		return s.overdue || left < 0 ? `promised for ${boughtOn(s.promised_on)}, ${inDays(Math.max(1, -left))} late` : `promised for ${boughtOn(s.promised_on)}${left === 0 ? ', today' : `, in ${inDays(left)}`}`;
	};
	const contactHref = (c: string) => (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(c) ? `mailto:${c}` : /^\+?[\d\s().-]{6,20}$/.test(c) ? `tel:${c.replace(/[^\d+]/g, '')}` : '');
	const CHOICES = [
		{ value: 'out', label: 'Still there' },
		{ value: 'back', label: 'Back' },
		{ value: 'gone', label: 'Will not come back' }
	];
</script>

{#snippet part(p: SentPart)}
	<li class="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
		<span class="size-2.5 shrink-0 self-center rounded-full {p.state === 'out' ? 'bg-amber-500' : p.state === 'back' ? 'bg-green-600' : 'bg-slate-500'}" aria-hidden="true"></span>
		{#if p.bag}<a href={`${self}/bags/${p.bag}`} class="min-w-0 break-words underline"><span class="font-mono tabular-nums">{p.bag}</span> {sentPartName(p)}</a>{:else}<span class="min-w-0 break-words">{sentPartName(p)}</span>{/if}
		<span class="text-muted-foreground text-sm">{p.state === 'out' ? 'still there' : p.state === 'back' ? `back ${p.state_on ? boughtOn(p.state_on) : ''}` : `will not come back${p.state_why ? `: ${p.state_why}` : ''}`}</span>
	</li>
{/snippet}

{#snippet card(s: SentOut)}
	<li class="space-y-3 rounded-lg border p-4 {s.overdue ? 'border-red-600/60' : ''}" id={`sent-${s.id}`}>
		<div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
			<div class="min-w-0 space-y-0.5">
				<p class="text-base font-semibold break-words">{s.shop}</p>
				<p class="text-base break-words">{s.work}</p>
				<p class="text-muted-foreground text-sm">Went {boughtOn(s.sent_on)}{s.open ? `, ${when(s)}` : ''}{s.job ? ` · ${s.job.name}` : ''}{s.cost ? ` · ${money(s.cost)}` : ''}</p>
				{#if s.contact}
					{@const href = contactHref(s.contact.trim())}
					<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Contact class="size-4 shrink-0" aria-hidden="true" />{#if href}<a {href} class="underline">{s.contact}</a>{:else}<span class="min-w-0 break-words">{s.contact}</span>{/if}</p>
				{/if}
				{#if s.note}<p class="text-muted-foreground text-sm break-words whitespace-pre-line">{s.note}</p>{/if}
			</div>
			{#if s.overdue}<Badge variant="outline" class="border-red-600/60"><span class="size-2 rounded-full bg-red-600" aria-hidden="true"></span>Overdue</Badge>
			{:else if s.open}<Badge variant="outline" class="border-amber-500/60"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span>{stillOut(s).length} of {s.parts.length} still there</Badge>
			{:else}<Badge variant="secondary"><Icon.Selected class="size-3.5" aria-hidden="true" />Closed</Badge>{/if}
		</div>
		{#if error && errorFor === s.id}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}
		{#if ticking === s.id && a.can_edit}
			<form
				method="POST"
				action="?tab=bags&/sentBack"
				class="space-y-4 border-t pt-3"
				use:enhance={() => async ({ result, update }) => {
					await update({ reset: false });
					if (result.type === 'success') ticking = 0;
				}}
			>
				<input type="hidden" name="sent_id" value={s.id} />
				{#if stillOut(s).length > 1}<Button type="button" variant="outline" class="h-10 text-base" onclick={() => allBack(s)}><Icon.MarkAllRead data-icon="inline-start" class="size-5" aria-hidden="true" /> Everything is back</Button>{/if}
				<ul class="space-y-3">
					{#each s.parts as p (p.id)}
						<li class="space-y-2">
							<fieldset>
								<legend class="mb-1.5 text-base font-medium break-words">{p.bag ? `${p.bag} ` : ''}{sentPartName(p)}</legend>
								<input type="hidden" name={`was_${p.id}`} value={p.state} />
								<div class="flex flex-wrap gap-2">
									{#each CHOICES as c (c.value)}
										<label class="has-focus-visible:ring-ring/50 inline-flex h-10 cursor-pointer items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium has-focus-visible:ring-3 {chosen[p.id] === c.value ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}">
											<input type="radio" name={`part_${p.id}`} value={c.value} bind:group={chosen[p.id]} class="sr-only" />
											{#if chosen[p.id] === c.value}<Icon.Selected class="size-4" aria-hidden="true" />{/if}{c.label}
										</label>
									{/each}
								</div>
							</fieldset>
							{#if chosen[p.id] === 'gone'}
								<div class="space-y-1.5">
									<Label for={`why-${p.id}`} class="text-base" required>Why</Label>
									<Input id={`why-${p.id}`} name={`why_${p.id}`} required maxlength={300} value={p.state_why ?? ''} autocomplete="off" placeholder="Cracked while blasting, scrapped" class="h-11 text-base" />
								</div>
							{/if}
						</li>
					{/each}
				</ul>
				<div class="space-y-1.5">
					<Label for={`back-on-${s.id}`} class="text-base" required>Day</Label>
					<Input id={`back-on-${s.id}`} name="on" type="date" required min={s.sent_on} value={today} class="h-11 text-base sm:max-w-56" />
				</div>
				<div class="flex justify-end gap-2">
					<Button type="button" variant="ghost" class="h-11 text-base" onclick={() => (ticking = 0)}><Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Cancel</Button>
					<Button type="submit" class="h-11 text-base"><Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save</Button>
				</div>
			</form>
		{:else}
			<ul class="space-y-1 text-base">{#each s.parts as p (p.id)}{@render part(p)}{/each}</ul>
			{#if a.can_edit}
				<div class="-mb-1 -ml-2 flex flex-wrap items-center gap-1">
					<Button type="button" variant={s.open ? 'outline' : 'ghost'} class="h-10 text-base {s.open ? 'ml-2' : 'px-2'}" onclick={() => tick(s)}><Icon.SentBack data-icon="inline-start" class="size-5" aria-hidden="true" /> {s.open ? 'What is back?' : 'Change what came back'}</Button>
					<Button href={`${self}/sent-out/${s.id}`} variant="ghost" class="h-10 px-2 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>
					<form method="POST" action="?tab=bags&/deleteSentOut" use:enhance={() => async ({ update }) => update({ reset: false })}>
						<input type="hidden" name="sent_id" value={s.id} />
						<ConfirmSubmit title={`Remove what went to ${s.shop}?`} description={`${s.open ? 'Nobody is reminded of it any more, and the' : 'The'} bags themselves stay.${s.cost ? ` What it cost (${money(s.cost)}) stays among the costs.` : ''} This cannot be undone.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 px-2 text-base">
							<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove
						</ConfirmSubmit>
					</form>
				</div>
			{/if}
		{/if}
	</li>
{/snippet}

<section class="space-y-3" aria-labelledby="sent-title">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="min-w-0 space-y-1">
			<h3 id="sent-title" class="flex items-baseline gap-2 text-lg font-semibold">Sent out <span class="text-muted-foreground text-base font-normal">{open.length}</span></h3>
			<p class="text-muted-foreground text-sm">Chrome, paint, machining: who has what, and when it is due back. You get a message when it is late.</p>
		</div>
		{#if a.can_edit}<Button href={`${self}/sent-out/new`} variant="outline" class="h-11 w-full text-base sm:w-auto"><Icon.SentOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Send parts out</Button>{/if}
	</div>
	{#if open.length}<ul class="space-y-3">{#each open as s (s.id)}{@render card(s)}{/each}</ul>
	{:else}<p class="text-muted-foreground rounded-lg border border-dashed px-3 py-3 text-base">Nothing is out at the moment.</p>{/if}
	{#if closed.length}
		<details class="rounded-lg border px-3 py-2" open={closed.some((s) => s.id === errorFor || s.id === ticking)}>
			<summary class="flex min-h-9 cursor-pointer list-none items-center justify-between gap-2 text-base font-medium [&::-webkit-details-marker]:hidden"><span>All back: {closed.length}</span><Icon.Expand class="size-5 shrink-0" aria-hidden="true" /></summary>
			<ul class="space-y-3 pt-2 pb-1">{#each closed as s (s.id)}{@render card(s)}{/each}</ul>
		</details>
	{/if}
</section>
