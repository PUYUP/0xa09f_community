<!--
  A logbook entry on the workshop's Logbook: the item it is about (photo,
  name, kind), when and by whom, the status it set, the text (links active),
  parts and tools used, and its photos. Read here; written and changed on the
  item's page ("Open" goes to the entry there).
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import * as Icon from '#lib/icons.js';
	import { entryWhen } from '#lib/work-date.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import RichText from '#lib/components/rich-text.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import EntryAttachments from '#lib/components/entry-attachments.svelte';
	import BeforeAfter from '#lib/components/before-after.svelte';
	import EntrySocial from '#lib/components/entry-social.svelte';
	import EntryWork from '#lib/components/entry-work.svelte';
	import PartLines from '#lib/components/part-lines.svelte';
	import { countText } from '#lib/units.js';
	import { page } from '$app/state';
	import { itemHref, jobLabel, kindOf, statusLabel, statusTitle } from '#lib/assets.js';
	import type { WorkshopLogbookEntry } from '#lib/server/api.js';

	let { entry: e, slug }: { entry: WorkshopLogbookEntry; slug: string } = $props();
	const kind = $derived(kindOf(e.asset_kind, e.vehicle_type));
	const item = $derived(itemHref(slug, e.asset_kind, e.asset_id));
</script>

<article class="space-y-2 rounded-lg border p-3 sm:p-4">
	<header class="flex items-center gap-3">
		<a href={item} class="bg-muted text-muted-foreground flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-md border" tabindex="-1" aria-hidden="true">
			{#if e.cover_thumb_url}<img src={smallUrl(e.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-6" />{/if}
		</a>
		<div class="min-w-0 flex-1">
			<a href={item} class="block truncate text-base font-semibold hover:underline">{e.asset_name}</a>
			<p class="text-muted-foreground truncate text-sm"><span class="inline-flex items-center gap-1 align-[-2px]"><kind.icon class="size-3.5" aria-hidden="true" />{jobLabel(e.asset_kind)}</span> · <time datetime={e.worked_at ?? e.created_at}>{entryWhen(e)}</time>{#if e.by}{' '}· {e.by}{/if}</p>
		</div>
		<a href={`${item}?log_from=${e.id}#log-entry-${e.id}`} class="text-muted-foreground hover:text-foreground inline-flex h-9 shrink-0 items-center gap-1 rounded-md px-2 text-sm font-medium hover:bg-muted">
			<Icon.Next class="size-4" aria-hidden="true" />Open
		</a>
	</header>
	{#if e.status || e.job || e.minutes || e.odometer}
		<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
			{#if e.status}<Badge variant="secondary">{statusTitle(e.asset_kind)}: {statusLabel(e.status)}</Badge>{/if}
			<EntryWork entry={e} href={e.job ? `${item}?job=${e.job.id}#log-title` : ''} />
		</div>
	{/if}
	{#if e.title || e.milestone}
		<h3 class="flex flex-wrap items-center gap-x-2 gap-y-1 text-lg font-semibold break-words">
			{#if e.milestone}<Badge class="gap-1"><Icon.Milestone class="size-3.5" aria-hidden="true" />Milestone</Badge>{/if}{e.title ?? ''}
		</h3>
	{/if}
	{#if e.body}<div class="text-base break-words"><RichText text={e.body} embeds /></div>{/if}
	{#if e.parts?.length || e.tools?.length || e.needed?.length}
		<div class="grid gap-2 sm:grid-cols-2">
			{#if e.parts?.length}
				<div class="bg-muted/40 rounded-md border px-3 py-2">
					<p class="text-muted-foreground flex items-center gap-1.5 text-xs font-medium"><Icon.Part class="size-3.5" aria-hidden="true" />Parts</p>
					<PartLines parts={e.parts} partHref={(id) => `/w/${slug}/parts/${id}`} />
				</div>
			{/if}
			{#if e.needed?.length}
				<div class="rounded-md border border-amber-500/40 bg-amber-500/5 px-3 py-2">
					<p class="flex items-center gap-1.5 text-xs font-medium text-amber-800 dark:text-amber-300"><Icon.Shopping class="size-3.5" aria-hidden="true" />Parts needed</p>
					<ul class="mt-1 space-y-1 text-sm">
						{#each e.needed as n (n.part_id)}
							<li class="flex items-baseline gap-2"><span class="min-w-9 shrink-0 text-right font-semibold whitespace-nowrap tabular-nums">{countText(n.quantity, n.unit)}</span><span class="min-w-0"><a href={`/w/${slug}/parts/${n.part_id}?for=${e.asset_id}`} class="break-words underline">{n.part_name}</a>{#if n.note}<span class="text-muted-foreground">{' · '}{n.note}</span>{/if}</span></li>
						{/each}
					</ul>
				</div>
			{/if}
			{#if e.tools?.length}
				<div class="bg-muted/40 rounded-md border px-3 py-2">
					<p class="text-muted-foreground flex items-center gap-1.5 text-xs font-medium"><Icon.Tool class="size-3.5" aria-hidden="true" />Tools used</p>
					<ul class="mt-1 space-y-1 text-sm">
						{#each e.tools as t, i (i)}<li>{#if t.tool_id}<a href={`/w/${slug}/tools/${t.tool_id}?tab=used`} class="break-words underline">{t.tool_name}</a>{:else}<span class="break-words">{t.tool_name}</span>{/if}</li>{/each}
					</ul>
				</div>
			{/if}
		</div>
	{/if}
	{#if e.before_after}
		<BeforeAfter before={e.before_after.before} after={e.before_after.after} label={e.asset_name} />
		{#if (e.photos?.length ?? 0) > 1}<EntryPhotos photos={e.photos!.slice(1)} label={e.asset_name} />{/if}
	{:else if e.photos?.length}<EntryPhotos photos={e.photos} label={e.asset_name} />{/if}
	{#if e.attachments?.length}<EntryAttachments attachments={e.attachments} />{/if}
	<EntrySocial entry={e} assetId={e.asset_id} href={`${item}/log/${e.id}`} canLike={!!page.data.me} />
</article>
