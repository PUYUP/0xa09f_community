<!--
  One repair or project on the Needs help list: its photo, name and
  workshop, what they are stuck on, then one row: who asked, when and how
  many answers so far (small), and "Help" (its thread). Solved: when, and the comment that
  helped and who wrote it.
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { itemHref, jobLabel, kindOf } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { HelpItem } from '#lib/server/api.js';

	// plain: a normal card (on the Needs help page itself, where the colour says nothing new).
	let { item: it, plain = false }: { item: HelpItem; plain?: boolean } = $props();
	const kind = $derived(kindOf(it.kind, it.vehicle_type));
	const href = $derived(itemHref(it.workshop.slug, it.kind, it.id));
</script>

<!-- One height in a row of cards: the asker and "Help" always at the bottom. -->
<!-- The card itself in the colour of its state (amber while asking, green once solved), unless plain. -->
<article class="flex h-full flex-col gap-3 rounded-lg border p-3 sm:p-4 {plain ? '' : it.solved_at ? 'border-green-600/30 bg-green-600/5' : 'border-amber-500/40 bg-amber-500/10'}">
	<header class="flex items-center gap-3">
		<a {href} class="bg-background text-muted-foreground grid size-14 shrink-0 place-items-center overflow-hidden rounded-md border" tabindex="-1" aria-hidden="true">
			{#if it.cover_thumb_url}<img src={smallUrl(it.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-6" />{/if}
		</a>
		<div class="min-w-0 flex-1">
			<a {href} class="text-foreground block truncate text-base font-semibold no-underline hover:underline">{it.name}</a>
			<p class="text-muted-foreground truncate text-sm">{jobLabel(it.kind)} · <a href={`/w/${it.workshop.slug}`} class="text-muted-foreground no-underline hover:underline">{it.workshop.name}</a></p>
		</div>
	</header>
	<p class="line-clamp-4 text-base whitespace-pre-line break-words">{it.help.note}</p>
	{#if it.solved_at}
		<div class="border-t pt-3 text-sm {plain ? '' : 'border-green-600/20'}">
			<p class="font-medium text-green-800 dark:text-green-300"><Icon.Selected class="mr-1 inline size-4 align-[-3px]" aria-hidden="true" />Solved{#if it.helped}{' '}with help from {it.helped.by}{/if} · <time datetime={it.solved_at}>{timeAgo(it.solved_at)}</time></p>
			{#if it.helped?.body}<p class="text-muted-foreground mt-1 line-clamp-4 break-words">“{it.helped.body}”</p>{/if}
		</div>
		<!-- [by Rahman · 4 days ago]          [See the answer] -->
		<div class="mt-auto flex items-center justify-between gap-2">
			<p class="text-muted-foreground min-w-0 text-xs">{#if it.help.by}by {it.help.by}{/if}{#if it.help.by && it.help.since}{' · '}{/if}{#if it.help.since}<time datetime={it.help.since}>{timeAgo(it.help.since)}</time>{/if}</p>
			<Button href={it.helped?.url ?? `${href}?tab=discussion`} variant="outline" class="bg-background h-10 shrink-0 text-base"><Icon.Comment data-icon="inline-start" class="size-4" aria-hidden="true" /> {it.helped ? 'See the answer' : 'Discussion'}</Button>
		</div>
	{:else}
		<!-- [by Rahman · 4 days ago · No answers]          [Help] -->
		<div class="mt-auto flex items-center justify-between gap-2">
			<p class="text-muted-foreground min-w-0 text-xs">
				{#if it.help.by}by {it.help.by}{' · '}{/if}{#if it.help.since}<time datetime={it.help.since}>{timeAgo(it.help.since)}</time>{' · '}{/if}{it.answers === 0 ? 'No answers' : it.answers === 1 ? '1 answer' : `${it.answers} answers`}
			</p>
			<Button href={`${href}?tab=discussion${it.help.comment_id ? `#comment-${it.help.comment_id}` : ''}`} class="h-10 shrink-0 text-base"><Icon.Comment data-icon="inline-start" class="size-4" aria-hidden="true" /> Help</Button>
		</div>
	{/if}
</article>
