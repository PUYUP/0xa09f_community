<!--
  An item to another workshop, with its history: moved to another one of one's
  own at once, or offered to someone else. Says what goes along, what stays
  and what is deleted before anything happens.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import Seo from '#lib/components/seo.svelte';
	import WhoSees from '#lib/components/who-sees.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { itemHref, jobLabel } from '#lib/assets.js';
	import { visibilityLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
	const p = $derived(data.page);
	const self = $derived(itemHref(w.slug, a.kind, a.id));
	const word = $derived(jobLabel(a.kind).toLowerCase());
	const move = $derived(form?.move);
	const offer = $derived(form?.offer);
	const open = $derived(p.workshops.filter((t) => !t.refused));
	let chosen = $state('');
	const into = $derived(p.workshops.find((t) => t.slug === (chosen || move?.workshop)));
	const day = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
	const docs = $derived(`${p.documents} ${p.documents === 1 ? 'document' : 'documents'}`);

	const GOES = $derived([
		'Its photos and the whole logbook, with the names of who wrote it',
		...(a.bags?.total ? [`The list of its ${a.bags.total === 1 ? 'bag' : `${a.bags.total} bags`}, with their photos and where they are kept: give the bags along too`] : []),
		...(a.bags?.sent_open ? ['What is still out at a specialist, on its list: let the specialist know who it goes back to'] : []),
		...(a.kind === 'tool' ? ['Its units and readings'] : ['Jobs, readings and checklists, help requests and the discussion', "The parts it still needs: they go on the new workshop's list, none in stock"]),
		'Everyone who follows it'
	]);
	const STAYS = $derived([
		...(a.kind === 'tool' ? [] : ['Your stock: what was used stays used']),
		...(a.pieces?.length ? [`${a.pieces.length === 1 ? 'Its part with a logbook of its own' : `Its ${a.pieces.length} parts with a logbook of their own`} (${a.pieces.map((x) => x.name).join(', ')}): hand ${a.pieces.length === 1 ? 'it' : 'each'} over too if it goes along. The pages stay linked`] : []),
		...(a.part_of ? [`${a.part_of.name}, which it is a part of. The pages stay linked`] : []),
		'Receipts, estimates and invoices',
		'Entries begun and not posted: each goes back to its writer, under Unfinished'
	]);
</script>

<Seo title={`Move or hand over: ${a.name} · ${w.name}`} description={`Move ${a.name} to another workshop, or hand it over.`} noindex />

{#snippet tick(name: string, label: string, hint: string, on: boolean)}
	<label class="flex cursor-pointer items-start gap-3">
		<input type="checkbox" {name} value="1" checked={on} class="mt-1 size-5 shrink-0" />
		<span><span class="block text-base font-medium">{label}</span><span class="text-muted-foreground block text-sm">{hint}</span></span>
	</label>
{/snippet}

{#snippet list(title: string, icon: typeof Icon.Selected, lines: string[])}
	{@const Mark = icon}
	<div class="space-y-1.5">
		<h3 class="text-base font-medium">{title}</h3>
		<ul class="text-muted-foreground space-y-1 text-base">
			{#each lines as l (l)}<li class="flex items-start gap-2"><Mark class="mt-1 size-4 shrink-0" aria-hidden="true" />{l}</li>{/each}
		</ul>
	</div>
{/snippet}

<div class="mx-auto max-w-2xl space-y-8">
	<a href={`${self}?tab=details`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}</a>
	<div class="space-y-2">
		<h1 class="flex items-center gap-2 text-2xl font-bold sm:text-3xl"><Icon.HandOver class="size-7 shrink-0" aria-hidden="true" />Move or hand over</h1>
		<p class="text-muted-foreground max-w-prose text-base">This {word} goes to another workshop with its history, so the work can go on where it stopped.</p>
	</div>

	<section class="grid gap-5 rounded-lg border p-4 sm:grid-cols-2" aria-label="What goes along and what stays">
		{@render list('Goes along', Icon.Selected, GOES)}
		{@render list(`Stays in ${w.name}`, Icon.Workshop, STAYS)}
		<p class="text-muted-foreground flex items-start gap-2 text-base sm:col-span-2">
			<Icon.Export class="mt-1 size-4 shrink-0" aria-hidden="true" />
			<span>Keep a copy first: <a href={`${self}/export`} class="underline">export everything</a> as a PDF or a ZIP file.</span>
		</p>
	</section>

	{#if p.offer}
		<section class="border-primary/40 space-y-4 rounded-lg border p-4" aria-labelledby="offer-title">
			<div class="space-y-1">
				<h2 id="offer-title" class="text-xl font-semibold break-words">Offered to {p.offer.to}</h2>
				<p class="text-muted-foreground text-base">By {p.offer.by} on {day(p.offer.created_at)}. They can accept until {day(p.offer.expires_at)}; until then it stays here and you work on as always.</p>
				<p class="text-muted-foreground text-base">{p.documents ? `${p.offer.documents ? 'With' : 'Without'} its ${docs}, ` : ''}{p.offer.costs ? 'with' : 'without'} what it cost{p.identity ? `, ${p.offer.identity ? 'with' : 'without'} its plate and numbers` : ''}.</p>
				{#if p.offer.note}<blockquote class="mt-2 border-l-2 pl-3 text-base break-words whitespace-pre-line">{p.offer.note}</blockquote>{/if}
			</div>
			{#if form?.offerError}<Alert variant="destructive"><AlertDescription>{form.offerError}</AlertDescription></Alert>{/if}
			<form method="POST" action="?/withdraw" use:enhance>
				<ConfirmSubmit title="Take the offer back?" description={`${p.offer.to} can no longer accept it. You can offer it again later.`} confirmLabel="Take it back" confirmIcon={Icon.Cancel} cancelLabel="Keep it open" destructive class="h-11 text-base">
					<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Take the offer back
				</ConfirmSubmit>
			</form>
		</section>
	{:else}
		<section class="space-y-4" aria-labelledby="offer-title">
			<div class="space-y-1">
				<h2 id="offer-title" class="flex items-center gap-2 text-xl font-semibold"><Icon.HandOver class="size-5 shrink-0" aria-hidden="true" />Hand it over to someone else</h2>
				<p class="text-muted-foreground text-base">They see what it is and accept it into a workshop of their own, or decline. Nothing moves before that.</p>
			</div>
			<form method="POST" action="?/offer" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-5 rounded-lg border p-4">
				<RequiredNote />
				{#if form?.offerError}<Alert variant="destructive"><AlertDescription>{form.offerError}</AlertDescription></Alert>{/if}
				<div class="space-y-2">
					<Label for="to" class="text-base" required>To</Label>
					<Input id="to" name="to" required maxlength={254} value={offer?.to ?? ''} placeholder="@handle or email address" autocomplete="off" autocapitalize="none" spellcheck={false} class="h-11 text-base" />
					<p class="text-muted-foreground text-sm">Someone who is not on a09f yet gets an email and can sign up with that address.</p>
				</div>
				<div class="space-y-2">
					<Label for="note" class="text-base" optional>Message</Label>
					<Textarea id="note" name="note" rows={3} maxlength={1000} value={offer?.note ?? ''} placeholder="What is left to do, what to look out for" class="text-base" />
				</div>
				<fieldset class="space-y-3">
					{#if p.documents || p.costs || p.identity}<legend class="mb-2 text-base font-medium">Goes along too</legend>{/if}
					{#if p.documents}{@render tick('documents', `Its ${docs}`, 'Manuals and schematics. Left out, they are deleted.', offer?.documents ?? true)}{:else}<input type="hidden" name="documents" value="1" />{/if}
					{#if p.costs}{@render tick('costs', 'What it cost', "Every cost and the budget, without your shops' receipts. Left out, they are deleted when it goes.", offer?.costs ?? false)}{/if}
					{#if p.identity}{@render tick('identity', 'Its plate and numbers', 'VIN, engine number and the like, for the people of that workshop. Left out, they are deleted when it goes.', offer?.identity ?? true)}{:else}<input type="hidden" name="identity" value="1" />{/if}
				</fieldset>
				<ul class="text-muted-foreground space-y-1 text-sm">
					{#if p.owner}<li class="flex items-start gap-2"><Icon.Private class="mt-0.5 size-4 shrink-0" aria-hidden="true" />The {a.vehicle_type ? 'vehicle' : 'device'} owner's name, address and contact never go along: they are deleted.</li>{/if}
					<li class="flex items-start gap-2"><Icon.Show class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Whoever can see their workshop can then read this logbook. Take out what they should not read first.</li>
					<li class="flex items-start gap-2"><Icon.Logbook class="mt-0.5 size-4 shrink-0" aria-hidden="true" />The logbook gets an entry saying it came from {w.name} and from you. What was written before it can no longer be changed.</li>
				</ul>
				<ConfirmSubmit title={`Hand over ${a.name}?`} description="They get a message with your offer. Once they accept, it is theirs and you cannot take it back." confirmLabel="Offer it" confirmIcon={Icon.HandOver} variant="default" class="h-11 w-full text-base sm:w-auto">
					<Icon.HandOver data-icon="inline-start" class="size-5" aria-hidden="true" /> Offer it
				</ConfirmSubmit>
			</form>
		</section>
	{/if}

	<section class="space-y-4" aria-labelledby="move-title">
		<div class="space-y-1">
			<h2 id="move-title" class="flex items-center gap-2 text-xl font-semibold"><Icon.MoveTo class="size-5 shrink-0" aria-hidden="true" />Move it to another workshop of yours</h2>
			<p class="text-muted-foreground text-base">At once. Its logbook can be changed there as always.</p>
		</div>
		{#if open.length}
			<form method="POST" action="?/move" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-5 rounded-lg border p-4">
				{#if form?.moveError}<Alert variant="destructive"><AlertDescription>{form.moveError}</AlertDescription></Alert>{/if}
				<div class="space-y-2">
					<Label for="workshop" class="text-base" required>Workshop</Label>
					<select id="workshop" name="workshop" required onchange={(e) => (chosen = e.currentTarget.value)} class="border-input bg-background focus-visible:ring-ring/50 h-11 w-full rounded-md border px-3 text-base focus-visible:ring-3 focus-visible:outline-none">
						<option value="" selected={!into}>Choose a workshop</option>
						{#each p.workshops as t (t.slug)}<option value={t.slug} disabled={!!t.refused} selected={into?.slug === t.slug}>{t.name} ({visibilityLabel(t.visibility)})</option>{/each}
					</select>
					{#each p.workshops.filter((t) => t.refused) as t (t.slug)}<p class="text-muted-foreground text-sm"><strong>{t.name}</strong>: {t.refused}</p>{/each}
				</div>
				<fieldset class="space-y-3">
					{#if p.owner || p.documents || p.costs || p.identity}<legend class="mb-2 text-base font-medium">Goes along too</legend>{/if}
					{#if p.owner}{@render tick('owner', `The ${a.vehicle_type ? 'vehicle' : 'device'} owner`, 'Name, address and contact, for the people of that workshop. Left out, they are deleted.', move?.owner ?? true)}{:else}<input type="hidden" name="owner" value="1" />{/if}
					{#if p.identity}{@render tick('identity', 'Its plate and numbers', 'VIN, engine number and the like, for the people of that workshop. Left out, they are deleted.', move?.identity ?? true)}{:else}<input type="hidden" name="identity" value="1" />{/if}
					{#if p.documents}{@render tick('documents', `Its ${docs}`, 'Left out, they are deleted.', move?.documents ?? true)}{:else}<input type="hidden" name="documents" value="1" />{/if}
					{#if p.costs}{@render tick('costs', 'What it cost', 'Every cost and the budget. Left out, they are deleted.', move?.costs ?? true)}{:else}<input type="hidden" name="costs" value="1" />{/if}
				</fieldset>
				<WhoSees visibility={into?.visibility ?? ''} peopleOnly={move?.people_only ?? !!a.people_only} />
				<ConfirmSubmit title={`Move ${a.name}?`} description={`It leaves ${w.name} for ${into?.name ?? 'the workshop you chose'}, with its history.${p.offer ? ' The offer to someone else is taken back.' : ''} Parts and tools stay in its logbook by name.`} confirmLabel="Move it" confirmIcon={Icon.MoveTo} variant="default" class="h-11 w-full text-base sm:w-auto">
					<Icon.MoveTo data-icon="inline-start" class="size-5" aria-hidden="true" /> Move it
				</ConfirmSubmit>
			</form>
		{:else}
			<div class="space-y-3 rounded-lg border p-4">
				{#each p.workshops as t (t.slug)}<p class="text-muted-foreground text-base"><strong>{t.name}</strong>: {t.refused}</p>{:else}<p class="text-muted-foreground text-base">You have no other workshop where you can add things.</p>{/each}
				<Button href="/workshops/new" variant="outline" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Create a workshop</Button>
			</div>
		{/if}
	</section>
</div>
