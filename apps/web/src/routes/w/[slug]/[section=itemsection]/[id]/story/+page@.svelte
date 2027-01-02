<!--
  "Read from the start": an item's logbook as one story, the oldest entry
  first, its photos large, and nothing around it. For whoever wants to follow
  a whole repair or build, rather than what was done last. A long one comes
  in parts; the last ends with what was measured and how it stands.

  A logbook longer than its item's own page shows is for search engines too,
  each part a page by itself; of a shorter one, the item's page says it all.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import AssetReadings from '#lib/components/asset-readings.svelte';
	import EntryAttachments from '#lib/components/entry-attachments.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import EntryWork from '#lib/components/entry-work.svelte';
	import PartLines from '#lib/components/part-lines.svelte';
	import RichText from '#lib/components/rich-text.svelte';
	import StatusChip from '#lib/components/status-chip.svelte';
	import * as Icon from '#lib/icons.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { page } from '$app/state';
	import { assetSubtitle, itemHref, jobLabel, kindOf, SECTION_LABEL, sectionOf, statusesFor, statusLabel, statusTitle } from '#lib/assets.js';
	import { fullName, itemArticle, itemDescription, workWord } from '#lib/item-seo.js';
	import { breadcrumbs, siteOrigin, summarize } from '#lib/seo.js';
	import { hoursText } from '#lib/jobs.js';
	import { photoSrcset } from '#lib/photo-sizes.js';
	import { isBackDated } from '#lib/work-date.js';
	import type { LogEntry } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const a = $derived(data.asset);
	const w = $derived(a.workshop!);
	const s = $derived(data.story);
	const self = $derived(itemHref(w.slug, a.kind, a.id));
	const kind = $derived(kindOf(a.kind, a.vehicle_type));
	const cover = $derived(a.photos?.[0]);
	const last = $derived(s.part === s.parts);
	const at = (part: number) => `${self}/story${part > 1 ? `?part=${part}` : ''}`;
	const day = (iso: string) => new Date(iso).toLocaleDateString('en-US', { day: 'numeric', month: 'long', year: 'numeric' });
	const when = (e: LogEntry) => e.worked_at ?? e.created_at;
	const steps = $derived(statusesFor(a.kind, a.vehicle_type));
	const summary = $derived(
		(
			[
				['Symptom', a.symptom],
				['Cause', a.cause],
				['Fix', a.fix]
			] as [string, string | undefined][]
		).filter(([, v]) => v)
	);
	// For search engines and previews.
	const origin = $derived(siteOrigin(page.url.origin));
	const findable = $derived(!!a.findable && s.parts > 1);
	const headline = $derived(`${fullName(a)}: the ${workWord(a) || 'logbook'} from the start${s.parts > 1 ? `, part ${s.part} of ${s.parts}` : ''}`);
	const described = $derived.by(() => {
		const steps = s.entries.map((e) => e.title).filter(Boolean).join(', ');
		return summarize(`${s.part === 1 ? itemDescription(a, w.name) : `The whole logbook of ${a.name}, by ${w.name} on a09f.`}${s.part > 1 && steps ? ` In this part: ${steps}` : ''}`);
	});
	const pictures = $derived([...(s.part === 1 ? (a.photos ?? []) : []), ...s.entries.flatMap((e) => e.photos ?? [])]);
	// Its chapters: what an entry is called, to go to one.
	const chapters = $derived(s.entries.filter((e) => e.title));
</script>

<Seo
	title={`${headline} · ${w.name}`}
	description={described}
	path={findable ? at(s.part) : self}
	noindex={!findable}
	image={(s.part === 1 ? cover : undefined)?.url ?? pictures[0]?.url ?? cover?.url}
	imageAlt={(s.part === 1 ? cover : pictures[0])?.caption || a.name}
	type="article"
	schema={[
		itemArticle(origin, self, a, w, { path: at(s.part), headline, description: described, images: pictures.map((p) => p.url), part: s.part }),
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: w.name, path: `/w/${w.slug}` },
			{ name: SECTION_LABEL[sectionOf(a.kind)], path: `/w/${w.slug}/${sectionOf(a.kind)}` },
			{ name: a.name, path: self },
			{ name: 'From the start', path: at(1) }
		])
	]}
/>

{#snippet turn(place: 'top' | 'bottom')}
	{#if s.parts > 1}
		<nav class="grid grid-cols-[1fr_auto_1fr] items-center gap-3 print:hidden" aria-label={place === 'top' ? 'Parts' : 'Parts, again'}>
			<span>{#if s.part > 1}<Button href={at(s.part - 1)} variant="outline" class="h-11 text-base" rel="prev"><Icon.Previous data-icon="inline-start" class="size-5" aria-hidden="true" /> Previous<span class="sr-only"> part</span></Button>{/if}</span>
			<span class="text-muted-foreground text-base tabular-nums">Part {s.part} of {s.parts}</span>
			<span class="text-right">{#if !last}<Button href={at(s.part + 1)} variant={place === 'top' ? 'outline' : 'default'} class="h-11 text-base" rel="next">Next<span class="sr-only"> part</span> <Icon.Next data-icon="inline-end" class="size-5" aria-hidden="true" /></Button>{/if}</span>
		</nav>
	{/if}
{/snippet}

<article class="mx-auto max-w-3xl space-y-8">
	<a href={self} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline print:hidden"><Icon.Back class="size-5" aria-hidden="true" />{a.name}</a>

	<header class="space-y-4">
		<div class="space-y-2">
			<h1 class="text-3xl font-bold break-words sm:text-4xl">{a.name}</h1>
			<p class="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-base">
				<span class="inline-flex items-center gap-1.5"><kind.icon class="size-4" aria-hidden="true" />{jobLabel(a.kind)}</span>
				{#if assetSubtitle(a)}<span>· {assetSubtitle(a)}</span>{/if}
				<span>· by <a href={`/w/${w.slug}`} class="underline">{w.name}</a></span>
			</p>
			<p class="text-muted-foreground text-base tabular-nums">
				{s.total} {s.total === 1 ? 'entry' : 'entries'}{#if a.minutes}{' '}· {hoursText(a.minutes)} of work{/if}{#if s.entries.length}{' '}· {day(when(s.entries[0]))}{#if s.entries.length > 1 && day(when(s.entries[0])) !== day(when(s.entries.at(-1)!))}{' '}to {day(when(s.entries.at(-1)!))}{/if}{#if s.parts > 1}{' '}in this part{/if}{/if}
			</p>
		</div>
		{#if s.part === 1}
			{#if cover}
				<figure class="space-y-2">
					<img src={cover.thumb_url} srcset={photoSrcset(cover)} sizes="(min-width: 800px) 768px, 100vw" width={cover.width} height={cover.height} alt={cover.caption || a.name} class="bg-muted max-h-[75vh] w-full rounded-lg border object-contain" />
					{#if cover.caption}<figcaption class="text-muted-foreground text-sm break-words whitespace-pre-line">{cover.caption}</figcaption>{/if}
				</figure>
			{/if}
			{#if a.notes}<div class="text-lg break-words"><RichText text={a.notes} /></div>{/if}
		{/if}
		{#if chapters.length > 2}
			<details class="group rounded-lg border print:hidden" open={s.part === 1 && chapters.length < 12}>
				<summary class="flex min-h-11 cursor-pointer list-none items-center gap-2 px-3 text-base font-semibold [&::-webkit-details-marker]:hidden">
					<Icon.Expand class="size-5 shrink-0 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />{s.parts > 1 ? 'In this part' : 'In this logbook'}
				</summary>
				<ol class="border-t px-3 py-2 text-base">
					{#each chapters as e (e.id)}
						<li class="flex items-baseline gap-3 py-1"><span class="text-muted-foreground w-28 shrink-0 text-sm tabular-nums">{new Date(when(e)).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' })}</span><a href={`#entry-${e.id}`} class="min-w-0 break-words underline">{e.title}</a>{#if e.milestone}<Icon.Milestone class="text-primary size-4 shrink-0 self-center" aria-label="Milestone" />{/if}</li>
					{/each}
				</ol>
			</details>
		{/if}
		{@render turn('top')}
	</header>

	{#if s.entries.length}
		<ol class="divide-y border-t">
			{#each s.entries as e (e.id)}
				<li id={`entry-${e.id}`} class="scroll-mt-24 space-y-3 py-8 first:pt-6">
					<div class="space-y-1">
						<p class="text-muted-foreground flex flex-wrap items-center gap-x-2 text-base">
							<time datetime={when(e)} class="tabular-nums" title={isBackDated(e) ? `Written ${day(e.created_at)}` : undefined}>{day(when(e))}</time>{#if e.by}<span>· {e.by}</span>{/if}
						</p>
						{#if e.title || e.milestone}
							<h2 class="flex flex-wrap items-center gap-x-3 gap-y-1 text-2xl font-bold break-words">
								{#if e.milestone}<Badge class="gap-1"><Icon.Milestone class="size-3.5" aria-hidden="true" />Milestone</Badge>{/if}{e.title ?? ''}
							</h2>
						{/if}
						{#if e.status || e.job || e.minutes || e.odometer}
							<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
								{#if e.status}<Badge variant="secondary">{statusTitle(a.kind)}: {statusLabel(e.status)}</Badge>{/if}
								<EntryWork entry={e} href={e.job ? `${self}?job=${e.job.id}#log-title` : ''} />
							</div>
						{/if}
					</div>
					{#if e.body}<div class="text-lg break-words"><RichText text={e.body} embeds /></div>{/if}
					{#if e.photos?.length}<EntryPhotos photos={e.photos} label={e.title || day(when(e))} large />{/if}
					{#if e.parts?.length || e.tools?.length}
						<div class="grid gap-3 sm:grid-cols-2">
							{#if e.parts?.length}
								<div class="bg-muted/40 rounded-md border px-3 py-2 {e.tools?.length ? '' : 'sm:col-span-2'}">
									<p class="text-muted-foreground flex items-center gap-1.5 text-sm font-medium"><Icon.Part class="size-4" aria-hidden="true" />Parts</p>
									<PartLines parts={e.parts} partHref={(id) => itemHref(w.slug, 'part', id)} />
								</div>
							{/if}
							{#if e.tools?.length}
								<div class="bg-muted/40 rounded-md border px-3 py-2 {e.parts?.length ? '' : 'sm:col-span-2'}">
									<p class="text-muted-foreground flex items-center gap-1.5 text-sm font-medium"><Icon.Tool class="size-4" aria-hidden="true" />Tools used</p>
									<ul class="mt-1 space-y-1 text-sm">
										{#each e.tools as t, i (i)}<li>{#if t.tool_id}<a href={itemHref(w.slug, 'tool', t.tool_id)} class="break-words underline">{t.tool_name}</a>{:else}<span class="break-words">{t.tool_name}</span>{/if}</li>{/each}
									</ul>
								</div>
							{/if}
						</div>
					{/if}
					{#if e.attachments?.length}<EntryAttachments attachments={e.attachments} />{/if}
					<p class="print:hidden"><a href={`${self}/log/${e.id}`} class="text-muted-foreground hover:text-foreground inline-flex min-h-9 items-center gap-1.5 text-sm underline"><Icon.Comment class="size-4" aria-hidden="true" />{e.comments ? `${e.comments} ${e.comments === 1 ? 'comment' : 'comments'}` : 'Comment'}<span class="sr-only"> on the entry of {day(when(e))}</span></a></p>
				</li>
			{/each}
		</ol>
	{:else}
		<p class="text-muted-foreground rounded-lg border border-dashed p-8 text-center text-base">Nothing is written in its logbook yet.</p>
	{/if}

	{#if last}
		{#if s.sheets.length}<AssetReadings asset={{ ...a, can_edit: false }} sheets={s.sheets} starts={null} slug={w.slug} {self} form={null} />{/if}
		{#if steps.length && a.status}
			<section class="space-y-3 rounded-lg border p-4" aria-labelledby="stands-title">
				<h2 id="stands-title" class="flex flex-wrap items-center gap-x-3 gap-y-1 text-lg font-semibold">How it stands <StatusChip {steps} status={a.status} title={statusTitle(a.kind)} outcome={a.outcome} repair={a.kind === 'device'} /></h2>
				{#if summary.length}
					<dl class="grid gap-x-4 gap-y-2 text-base sm:grid-cols-[auto_1fr]">
						{#each summary as [label, text] (label)}<dt class="text-muted-foreground">{label}</dt><dd class="break-words whitespace-pre-line">{text}</dd>{/each}
					</dl>
				{/if}
			</section>
		{/if}
	{/if}
	{@render turn('bottom')}
	{#if last}
		<p class="print:hidden"><a href={self} class="inline-flex min-h-11 items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Back to {a.name}</a></p>
	{/if}
</article>
