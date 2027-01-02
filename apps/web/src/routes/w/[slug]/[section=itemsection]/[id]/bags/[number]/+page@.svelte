<!--
  One bag, as the code on its label opens it: on a phone, in front of the
  shelf or the car. Its photos, where it goes, which bolts, and the two
  answers that close it: refitted, or why it stays off.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import BagAsk from '#lib/components/vehicle/bag-ask.svelte';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref } from '#lib/assets.js';
	import { boughtOn } from '#lib/receipts.js';
	import { bagStateOf, boltsText, markOf, verdictLabel, whereOn } from '#lib/vehicle/bags.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
	const b = $derived(data.bag);
	const self = $derived(itemHref(w.slug, a.kind, a.id));
	const here = $derived(`${self}/bags/${b.number}`);
	const st = $derived(bagStateOf(b.state));
	const error = $derived(String((form as { bagError?: string } | null)?.bagError ?? ''));
	let ask = $state<'left_off' | 'move' | null>(null);
	const facts = $derived(
		(
			[
				['Where on the vehicle', whereOn(b)],
				['Bolts', boltsText(b)],
				['Kept in', b.state === 'refitted' ? '' : b.stored_at],
				['What to do with it', verdictLabel(b.verdict)],
				['Old part', b.kept ? 'Keep it: not used again, and not thrown away' : ''],
				['How original', b.mark ? `${markOf(b.mark)?.label ?? ''}${b.mark_year ? `, ${b.mark_year}` : ''}` : ''],
				['Job', b.job?.name],
				['Came off', boughtOn(b.removed_on)],
				['Note', b.note]
			] as [string, string | undefined][]
		).filter(([, v]) => v)
	);
</script>

<Seo title={`Bag ${b.number}: ${b.name} · ${a.name}`} description={`What is in bag ${b.number} of ${a.name}.`} noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<a href={`${self}?tab=bags`} class="text-muted-foreground inline-flex min-w-0 items-center gap-1.5 text-base underline"><Icon.Back class="size-5 shrink-0" aria-hidden="true" /><span class="break-words">{a.name}: bags</span></a>
		<nav class="flex gap-1" aria-label="Other bags">
			{#if data.before}<Button href={`${self}/bags/${data.before}`} variant="ghost" class="h-10 px-2 text-base"><Icon.Previous class="size-5" aria-hidden="true" /><span class="sr-only">Bag</span> {data.before}</Button>{/if}
			{#if data.after}<Button href={`${self}/bags/${data.after}`} variant="ghost" class="h-10 px-2 text-base"><span class="sr-only">Bag</span> {data.after} <Icon.Next class="size-5" aria-hidden="true" /></Button>{/if}
		</nav>
	</div>

	<header class="flex items-start gap-4">
		<span class="shrink-0 rounded-lg border px-3 py-1 font-mono text-4xl font-bold tabular-nums" aria-hidden="true">{b.number}</span>
		<div class="min-w-0 space-y-1">
			<h1 class="text-2xl font-bold break-words sm:text-3xl"><span class="sr-only">Bag {b.number}: </span>{b.name}</h1>
			<p class="flex flex-wrap items-center gap-x-2 text-base">
				<span class="size-2.5 rounded-full {st.dot}" aria-hidden="true"></span><span class="font-medium">{st.label}</span>
				{#if b.state !== 'off'}<span class="text-muted-foreground">{b.state_on ? boughtOn(b.state_on) : ''}{b.state_by ? `, ${b.state_by}` : ''}</span>{/if}
			</p>
			{#if b.state_why}<p class="text-base break-words">{b.state_why}</p>{/if}
		</div>
	</header>

	{#if b.out}
		<p class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border px-4 py-3 text-base {b.out.overdue ? 'border-red-600/60' : 'border-amber-500/60'}">
			<span class="size-2.5 shrink-0 rounded-full {b.out.overdue ? 'bg-red-600' : 'bg-amber-500'}" aria-hidden="true"></span>
			<span class="min-w-0 flex-1 break-words">Out at {b.out.shop}{b.out.promised_on ? `, ${b.out.overdue ? 'was ' : ''}promised for ${boughtOn(b.out.promised_on)}` : ''}.</span>
			<a href={`${self}?tab=bags#sent-${b.out.id}`} class="inline-flex min-h-8 items-center gap-1.5 font-medium underline"><Icon.SentBack class="size-4" aria-hidden="true" />Is it back?</a>
		</p>
	{/if}
	{#if error && !ask}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}

	{#if b.photos.length}<EntryPhotos photos={b.photos} label={b.name} large />{/if}

	<dl class="divide-y rounded-lg border text-base">
		{#each facts as [k, v] (k)}
			<div class="px-3 py-2.5 sm:flex sm:gap-4">
				<dt class="text-muted-foreground text-sm sm:w-44 sm:shrink-0 sm:text-base">{k}</dt>
				<dd class="min-w-0 break-words whitespace-pre-line {k === 'Kept in' ? 'font-medium' : ''}">{v}</dd>
			</div>
		{/each}
	</dl>

	{#if a.can_edit}
		<div class="space-y-3">
			{#if b.state === 'off' && !b.out}
				<div class="grid grid-cols-2 gap-2">
					<form method="POST" action="?/setBags" class="contents" use:enhance={() => async ({ update }) => update({ reset: false })}>
						<input type="hidden" name="bag_id" value={b.id} /><input type="hidden" name="state" value="refitted" />
						<Button type="submit" class="h-14 text-base"><Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" /> Refitted</Button>
					</form>
					<Button type="button" variant="outline" class="h-14 text-base" onclick={() => (ask = 'left_off')}><Icon.StockOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Stays off</Button>
				</div>
			{:else if b.state !== 'off'}
				<form method="POST" action="?/setBags" use:enhance={() => async ({ update }) => update({ reset: false })}>
					<input type="hidden" name="bag_id" value={b.id} /><input type="hidden" name="state" value="off" />
					<Button type="submit" variant="outline" class="h-11 w-full text-base sm:w-auto"><Icon.Retry data-icon="inline-start" class="size-5" aria-hidden="true" /> It is off again</Button>
				</form>
			{/if}
			<div class="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
				<Button href={`${here}/edit`} variant="outline" class="h-11 text-base"><Icon.Edit data-icon="inline-start" class="size-5" aria-hidden="true" /> Edit</Button>
				{#if b.state !== 'refitted'}<Button type="button" variant="outline" class="h-11 text-base" onclick={() => (ask = 'move')}><Icon.Address data-icon="inline-start" class="size-5" aria-hidden="true" /> Move</Button>{/if}
				{#if b.state === 'off' && !b.out}<Button href={`${self}/sent-out/new?bags=${b.id}`} variant="outline" class="h-11 text-base"><Icon.SentOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Send out</Button>{/if}
				<Button href={`${self}/bags/labels?bags=${b.id}`} variant="outline" class="h-11 text-base"><Icon.Label data-icon="inline-start" class="size-5" aria-hidden="true" /> Label</Button>
			</div>
			<form method="POST" action="?/delete" use:enhance>
				<input type="hidden" name="bag_id" value={b.id} />
				<ConfirmSubmit title={`Remove bag ${b.number}?`} description={`“${b.name}” and its photos are taken off the list of what came off.${b.mark ? ' How original the part is stays on the Originality list.' : ''} This cannot be undone.`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-11 px-2 text-base">
					<Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Remove this bag
				</ConfirmSubmit>
			</form>
		</div>
	{/if}
	<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Private class="size-4 shrink-0" aria-hidden="true" />Only people in this workshop see this. {data.off ? `${data.off} ${data.off === 1 ? 'bag is' : 'bags are'} still off.` : 'Nothing is left over.'}</p>
</div>

<BagAsk bind:ask ids={[b.id]} places={data.places} error={ask ? error : ''} />
