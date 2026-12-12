<!--
  One repair or project on the Needs help list: its photo, name and
  workshop, what they are stuck on, who asked and when, how many answers so
  far, and "Help" (its discussion).
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref, jobLabel, kindOf } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { HelpItem } from '#lib/server/api.js';

	let { item: it }: { item: HelpItem } = $props();
	const kind = $derived(kindOf(it.kind));
	const href = $derived(itemHref(it.workshop.slug, it.kind, it.id));
</script>

<article class="space-y-3 rounded-lg border p-3 sm:p-4">
	<header class="flex items-center gap-3">
		<a {href} class="bg-muted text-muted-foreground grid size-14 shrink-0 place-items-center overflow-hidden rounded-md border" tabindex="-1" aria-hidden="true">
			{#if it.cover_thumb_url}<img src={it.cover_thumb_url} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-6" />{/if}
		</a>
		<div class="min-w-0 flex-1">
			<a {href} class="text-foreground block truncate text-base font-semibold no-underline hover:underline">{it.name}</a>
			<p class="text-muted-foreground truncate text-sm">{jobLabel(it.kind)} · <a href={`/w/${it.workshop.slug}`} class="text-muted-foreground no-underline hover:underline">{it.workshop.name}</a></p>
		</div>
	</header>
	<div class="rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2">
		<p class="line-clamp-4 text-base whitespace-pre-line break-words">{it.help.note}</p>
	</div>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<p class="text-muted-foreground text-sm">
			Asked{#if it.help.by}{' '}by {it.help.by}{/if} · <time datetime={it.help.since}>{timeAgo(it.help.since)}</time>
			· {it.answers === 0 ? 'No answers yet' : it.answers === 1 ? '1 answer' : `${it.answers} answers`}
		</p>
		<Button href={`${href}?tab=discussion`} class="h-10 text-base"><Icon.Comment data-icon="inline-start" class="size-4" aria-hidden="true" /> Help</Button>
	</div>
</article>
