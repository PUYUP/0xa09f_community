<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import * as Icon from '#lib/icons.js';
	import RichText from '#lib/components/rich-text.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import EntryAttachments from '#lib/components/entry-attachments.svelte';
	import CommentThread from '#lib/components/comment-thread.svelte';
	import EntryLike from '#lib/components/entry-like.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { itemHref, jobLabel, kindOf, statusLabel, statusTitle } from '#lib/assets.js';
	import { summarize } from '#lib/seo.js';
	import type { PageProps } from './$types';

	let { data, form }: PageProps = $props();
	const w = $derived(data.workshop);
	const a = $derived(data.asset);
	const e = $derived(data.entry);
	const item = $derived(itemHref(w.slug, a.kind, a.id));
	const kind = $derived(kindOf(a.kind));
	const when = (iso: string) => new Date(iso).toLocaleString('en-US', { day: 'numeric', month: 'short', year: 'numeric', hour: 'numeric', minute: '2-digit' });
</script>

<Seo
	title={`${e.body ? summarize(e.body).slice(0, 60) : statusLabel(e.status)} · ${a.name} · ${w.name}`}
	description={e.body ? summarize(e.body) : `A logbook entry on ${a.name}, in ${w.name} on a09f.`}
	path={`${item}/log/${e.id}`}
	noindex={w.visibility !== 'public'}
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
				<p class="text-muted-foreground text-sm">{jobLabel(a.kind)} · <time datetime={e.created_at}>{when(e.created_at)}</time>{e.by ? ` · ${e.by}` : ''}</p>
			</div>
		</header>
		{#if e.status}<Badge variant="secondary">{statusTitle(a.kind)}: {statusLabel(e.status)}</Badge>{/if}
		{#if e.body}<div class="text-base break-words"><RichText text={e.body} embeds /></div>{/if}
		{#if e.parts?.length || e.tools?.length || e.needed?.length}
			<ul class="text-muted-foreground space-y-1 text-sm">
				{#each e.parts ?? [] as p (p.part_id)}<li><Icon.Part class="mr-1 inline size-3.5" aria-hidden="true" />Used {p.quantity}× {p.part_name}</li>{/each}
				{#each e.needed ?? [] as n (n.part_id)}<li><Icon.Shopping class="mr-1 inline size-3.5" aria-hidden="true" />Needs {n.quantity}× {n.part_name}{n.note ? ` (${n.note})` : ''}</li>{/each}
				{#each e.tools ?? [] as t (t.tool_id)}<li><Icon.Tool class="mr-1 inline size-3.5" aria-hidden="true" />{t.tool_name}</li>{/each}
			</ul>
		{/if}
		{#if e.photos?.length}<EntryPhotos photos={e.photos} label={e.body.slice(0, 60) || 'logbook entry'} />{/if}
		{#if e.attachments?.length}<EntryAttachments attachments={e.attachments} />{/if}
		<EntryLike entry={e} assetId={a.id} canLike={data.thread.can_comment} />
	</article>

	<CommentThread thread={data.thread} assetId={a.id} entryId={e.id} {form} />
</div>
