<!--
  An item someone hands over: what it is, what comes with it, and into which
  of one's workshops it goes. Accept or decline.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import RequiredNote from '#lib/components/required-note.svelte';
	import Seo from '#lib/components/seo.svelte';
	import WhoSees from '#lib/components/who-sees.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { jobLabel, kindOf } from '#lib/assets.js';
	import { visibilityLabel } from '#lib/workshop-roles.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const h = $derived(data.handover);
	const open = $derived((h?.workshops ?? []).filter((t) => !t.refused));
	const refused = $derived((h?.workshops ?? []).filter((t) => t.refused));
	let chosen = $state('');
	const into = $derived(open.find((t) => t.slug === (chosen || form?.values?.workshop)) ?? (open.length === 1 ? open[0] : undefined));
	const day = (iso: string) => new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long', year: 'numeric' });
	const many = (n: number, one: string, more: string) => `${n} ${n === 1 ? one : more}`;
	const comes = $derived(
		h ? [many(h.entries, 'logbook entry', 'logbook entries'), ...(h.photos ? [many(h.photos, 'photo', 'photos')] : []), ...(h.documents ? [many(h.documents, 'document', 'documents')] : []), ...(h.identity ? ['its plate and numbers'] : []), ...(h.costs ? ['what it cost'] : [])] : []
	);
</script>

<Seo title={h ? `${h.item} is handed over to you` : 'Handed over'} description="An item handed over to you, with its logbook." noindex />

<div class="mx-auto max-w-2xl space-y-6">
	<a href="/workshops" class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />My workshops</a>
	{#if !h}
		<EmptyState icon={Icon.HandOver} title="This offer is not open" text={data.why}>
			<Button href="/workshops" class="h-11 text-base"><Icon.Workshop data-icon="inline-start" class="size-5" aria-hidden="true" /> My workshops</Button>
		</EmptyState>
	{:else}
		{@const kind = kindOf(h.kind, h.vehicle_type)}
		<div class="space-y-2">
			<h1 class="flex items-start gap-2 text-2xl font-bold sm:text-3xl"><Icon.HandOver class="mt-1 size-7 shrink-0" aria-hidden="true" /><span class="min-w-0 break-words">{h.item}</span></h1>
			<p class="text-muted-foreground text-base">
				{#if h.by_handle}<a href={`/u/${h.by_handle}`} class="underline">{h.by}</a>{:else}{h.by}{/if} hands this {jobLabel(h.kind).toLowerCase()} over to you, from
				{#if h.workshop_slug}<a href={`/w/${h.workshop_slug}`} class="underline">{h.workshop}</a>{:else}{h.workshop}{/if}. You can answer until {day(h.expires_at)}.
			</p>
		</div>

		<section class="flex gap-4 rounded-lg border p-4" aria-label="What it is">
			<span class="bg-muted text-muted-foreground grid size-24 shrink-0 place-items-center overflow-hidden rounded-md border sm:size-32">
				{#if h.cover_url}<img src={h.cover_url} alt="" class="size-full object-cover" />{:else}<kind.icon class="size-10" aria-hidden="true" />{/if}
			</span>
			<div class="min-w-0 space-y-2 text-base">
				<Badge variant="outline"><kind.icon class="size-3.5" aria-hidden="true" />{kind.label}</Badge>
				{#if h.brand || h.model}<p class="font-medium break-words">{[h.brand, h.model].filter(Boolean).join(' ')}</p>{/if}
				<p class="text-muted-foreground">Comes with {comes.join(', ')}.</p>
				{#if h.url}<a href={h.url} class="inline-flex items-center gap-1.5 underline"><Icon.Logbook class="size-4" aria-hidden="true" />Read its logbook</a>{/if}
			</div>
		</section>

		{#if h.note}
			<blockquote class="border-l-2 pl-4 text-base break-words whitespace-pre-line">{h.note}<footer class="text-muted-foreground mt-1 text-sm">{h.by}</footer></blockquote>
		{/if}

		{#if form?.error}<Alert variant="destructive"><AlertDescription>{form.error}</AlertDescription></Alert>{/if}

		{#if open.length}
			<form id="accept" method="POST" action="?/accept" use:enhance={() => async ({ update }) => update({ reset: false })} class="space-y-5">
				<RequiredNote />
				<div class="space-y-2">
					<Label for="workshop" class="text-base" required>Into which workshop</Label>
					<select id="workshop" name="workshop" required onchange={(e) => (chosen = e.currentTarget.value)} class="border-input bg-background focus-visible:ring-ring/50 h-11 w-full rounded-md border px-3 text-base focus-visible:ring-3 focus-visible:outline-none">
						{#if open.length > 1}<option value="" selected={!into}>Choose a workshop</option>{/if}
						{#each open as t (t.slug)}<option value={t.slug} selected={into?.slug === t.slug}>{t.name} ({visibilityLabel(t.visibility)})</option>{/each}
					</select>
					{#each refused as t (t.slug)}<p class="text-muted-foreground text-sm"><strong>{t.name}</strong>: {t.refused}</p>{/each}
				</div>
				<WhoSees visibility={into?.visibility ?? ''} peopleOnly={form?.values?.people_only ?? h.people_only} />
				<p class="text-muted-foreground flex items-start gap-2 text-sm"><Icon.Logbook class="mt-0.5 size-4 shrink-0" aria-hidden="true" />The logbook stays as it was written, with the names of who wrote it. You go on from there.</p>
			</form>
		{:else}
			<div class="space-y-3 rounded-lg border p-4">
				{#each refused as t (t.slug)}<p class="text-muted-foreground text-base"><strong>{t.name}</strong>: {t.refused}</p>{/each}
				<p class="text-base">It needs a workshop to go to. Create one, then come back to this page.</p>
				<Button href="/workshops/new" class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Create a workshop</Button>
			</div>
		{/if}
		<div class="flex flex-wrap gap-3">
			{#if open.length}<Button type="submit" form="accept" class="h-11 text-base"><Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" /> Accept</Button>{/if}
			<form method="POST" action="?/decline" use:enhance>
				<ConfirmSubmit title={`Decline ${h.item}?`} description={`It stays in ${h.workshop}, and ${h.by} is told.`} confirmLabel="Decline" confirmIcon={Icon.Cancel} cancelLabel="Keep the offer" destructive class="h-11 text-base">
					<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Decline
				</ConfirmSubmit>
			</form>
		</div>
	{/if}
</div>
