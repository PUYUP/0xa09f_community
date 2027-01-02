<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import RichText from '#lib/components/rich-text.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import EntryAttachments from '#lib/components/entry-attachments.svelte';
	import PartLines from '#lib/components/part-lines.svelte';
	import { countText } from '#lib/units.js';
	import CommentThread from '#lib/components/comment-thread.svelte';
	import EntryWork from '#lib/components/entry-work.svelte';
	import EntryLike from '#lib/components/entry-like.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { itemHref, jobLabel, kindOf, statusLabel, statusTitle } from '#lib/assets.js';
	import { plainText } from '#lib/richtext.js';
	import { summarize } from '#lib/seo.js';
	import { entryWhen, isBackDated } from '#lib/work-date.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	const e = $derived(data.entry);
	const item = $derived(itemHref(w.slug, a.kind, a.id));
	const kind = $derived(kindOf(a.kind, a.vehicle_type));
	// Worth finding by itself: it says enough, or people talked about it. Else its item's page is the one.
	const substantial = $derived(plainText(e.body).length >= 200 || data.thread.total > 0);
	const words = $derived(e.title || (e.body ? summarize(e.body) : ''));
</script>

<Seo
	title={`${words ? words.slice(0, 60) : statusLabel(e.status)} · ${a.name} · ${w.name}`}
	description={e.body ? summarize(e.body) : e.title ? `${e.title}: a logbook entry on ${a.name}, in ${w.name} on a09f.` : `A logbook entry on ${a.name}, in ${w.name} on a09f.`}
	path={`${item}/log/${e.id}`}
	noindex={!a.findable || !substantial}
	type="article"
/>

<div class="space-y-6">
	<a href={`${item}#log-entry-${e.id}`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />{a.name}</a>

	<!-- The entry, in full. -->
	<article class="space-y-3 rounded-lg border p-4">
		<header class="flex items-center gap-3">
			<span class="bg-muted text-muted-foreground grid size-11 shrink-0 place-items-center rounded-md border"><kind.icon class="size-5" aria-hidden="true" /></span>
			<div class="min-w-0">
				<a href={item} class="block truncate text-base font-semibold no-underline hover:underline">{a.name}</a>
				<p class="text-muted-foreground text-sm">{jobLabel(a.kind)} · <time datetime={e.worked_at ?? e.created_at}>{entryWhen(e)}</time>{e.by ? ` · ${e.by}` : ''}{isBackDated(e) ? ` · written ${new Date(e.created_at).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' })}` : ''}</p>
			</div>
		</header>
		{#if e.title || e.milestone}
			<h1 class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xl font-semibold break-words sm:text-2xl">
				{#if e.milestone}<Badge class="gap-1"><Icon.Milestone class="size-3.5" aria-hidden="true" />Milestone</Badge>{/if}{e.title ?? ''}
			</h1>
		{/if}
		{#if e.status || e.job || e.minutes || e.odometer}
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
				{#if e.status}<Badge variant="secondary">{statusTitle(a.kind)}: {statusLabel(e.status)}</Badge>{/if}
				<EntryWork entry={e} href={e.job ? `${item}?job=${e.job.id}#log-title` : ''} />
			</div>
		{/if}
		{#if e.body}<div class="text-base break-words"><RichText text={e.body} embeds /></div>{/if}
		{#if e.parts?.length}
			<section class="bg-muted/40 rounded-md border px-3 py-2" aria-labelledby="entry-parts">
				<h2 id="entry-parts" class="text-muted-foreground flex items-center gap-1.5 text-xs font-medium"><Icon.Part class="size-3.5" aria-hidden="true" />Parts</h2>
				<PartLines parts={e.parts} partHref={(id) => itemHref(w.slug, 'part', id)} />
			</section>
		{/if}
		{#if e.tools?.length || e.needed?.length}
			<ul class="text-muted-foreground space-y-1 text-sm">
				{#each e.needed ?? [] as n (n.part_id)}<li><Icon.Shopping class="mr-1 inline size-3.5" aria-hidden="true" />Needs {countText(n.quantity, n.unit)} {n.part_name}{n.note ? ` (${n.note})` : ''}</li>{/each}
				{#each e.tools ?? [] as t, i (i)}<li><Icon.Tool class="mr-1 inline size-3.5" aria-hidden="true" />{t.tool_name}</li>{/each}
			</ul>
		{/if}
		{#if e.photos?.length}<EntryPhotos photos={e.photos} label={e.title || e.body.slice(0, 60) || 'logbook entry'} />{/if}
		{#if e.attachments?.length}<EntryAttachments attachments={e.attachments} />{/if}
		<EntryLike entry={e} assetId={a.id} canLike={data.thread.can_comment} />
	</article>

	<CommentThread thread={data.thread} assetId={a.id} entryId={e.id} {form} />
</div>
