<!--
  One row of a Feed, the way social networks show it: who (photo or initial), what
  they did and when, then the thing itself. A logbook entry in full (with ❤
  and comments in place), a comment (or several on one conversation: "Budi
  and 2 others"), or an item added. A repair fixed or a project working is
  celebrated. On everyone's feed the workshop is named too.
-->
<script lang="ts">
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import { smallUrl } from '#lib/photo-sizes.js';
	import * as Icon from '#lib/icons.js';
	import RichText from '#lib/components/rich-text.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import LogEntryCard from '#lib/components/log-entry-card.svelte';
	import PostCard from '#lib/components/post-card.svelte';
	import { itemHref, jobLabel, kindOf } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import { outcomeOf } from '#lib/outcomes.js';
	import type { FeedItem } from '#lib/server/api.js';

	let { item: it, showWorkshop = false }: { item: FeedItem; showWorkshop?: boolean } = $props();

	const kind = $derived(kindOf(it.asset.kind, it.asset.vehicle_type));
	const job = $derived(jobLabel(it.asset.kind).toLowerCase());
	const href = $derived(itemHref(it.workshop.slug, it.asset.kind, it.asset.id));
	const who = $derived(it.actor?.name || (it.actor?.handle ? `@${it.actor.handle}` : 'Someone'));
	const status = $derived(it.entry?.status ?? '');
	const finished = $derived(status === 'done' || status === 'working');
	// A repair done is celebrated when it was recorded as fixed; any other ending is only said.
	const outcome = $derived(status === 'done' ? outcomeOf(it.asset.outcome) : undefined);
	const celebrate = $derived(status === 'working' || outcome?.value === 'fixed');
	const c = $derived(it.comment);
	const conversation = $derived(
		c ? (c.entry_id ? `${href}/log/${c.entry_id}#comment-${c.id}` : `${href}?tab=discussion#comment-${c.id}`) : href
	);
	const others = $derived.by(() => {
		if (!c?.others?.length) return '';
		const n = c.others.length + (c.more_people ?? 0);
		return n === 1 ? ` and ${c.others[0]}` : ` and ${n} others`;
	});
	const verb = $derived.by(() => {
		if (it.type === 'post') return it.post && it.post.photos.length > 1 ? `shared ${it.post.photos.length} photos` : 'shared a photo';
		if (it.type === 'help') return 'asked for help with';
		if (it.type === 'solved') return 'solved a problem on';
		if (it.type === 'item') return `added ${kind.label === 'Tool' ? 'a tool' : `a ${job}`}`;
		if (it.type === 'comment') {
			if (c?.entry_id) return c.is_reply && !others ? 'replied on a logbook entry of' : 'commented on a logbook entry of';
			return c?.is_reply && !others ? 'replied in the discussion of' : 'commented on';
		}
		if (it.first) return it.asset.kind === 'project' ? 'started a project' : it.asset.kind === 'device' ? 'took in a repair' : 'added a tool';
		if (finished) return it.asset.kind === 'project' ? 'got a project working' : 'finished a repair';
		if (status) return 'updated the status of';
		return 'added a logbook entry to';
	});
</script>

<article class="flex gap-3">
	<!-- Who: their photo or initial; a thin line down to the next row, like a timeline. -->
	<div class="flex flex-col items-center">
		{#if it.actor?.handle}
			<a href={`/u/${it.actor.handle}`} class="shrink-0 rounded-full no-underline" aria-label={who}><PersonAvatar person={it.actor} class="size-10 text-sm" /></a>
		{:else}
			<span class="bg-muted-foreground/40 grid size-10 shrink-0 place-items-center rounded-full text-sm font-semibold text-white" aria-hidden="true">?</span>
		{/if}
		<span class="bg-border mt-2 w-0.5 flex-1 rounded-full" aria-hidden="true"></span>
	</div>
	<div class="min-w-0 flex-1 space-y-2 pb-6">
		<p class="text-sm leading-snug">
			{#if it.actor?.handle}<a href={`/u/${it.actor.handle}`} class="text-foreground font-semibold no-underline hover:underline">{who}</a>{:else}<span class="font-semibold">{who}</span>{/if}<span class="text-muted-foreground">{others}</span>
			<span class="text-muted-foreground">{' '}{verb}{' '}</span>
			{#if it.type === 'post'}{#if it.workshop.slug}<span class="text-muted-foreground">{' in '}</span><a href={`/w/${it.workshop.slug}`} class="text-foreground font-medium no-underline hover:underline">{it.workshop.name}</a>{/if}{:else if it.type !== 'entry' || !it.first}<a href={it.type === 'comment' ? conversation : href} class="text-foreground font-medium no-underline hover:underline">{it.asset.name}</a>{/if}
			{#if showWorkshop && it.type !== 'post'}<span class="text-muted-foreground">{' in '}</span><a href={`/w/${it.workshop.slug}`} class="text-foreground font-medium no-underline hover:underline">{it.workshop.name}</a>{/if}
			<span class="text-muted-foreground">{' · '}<time datetime={it.at}>{timeAgo(it.at)}</time></span>
		</p>

		{#if celebrate}
			<p class="inline-flex items-center gap-1.5 rounded-full bg-green-600/10 px-3 py-1 text-sm font-medium text-green-800 dark:text-green-300">
				<Icon.Selected class="size-4" aria-hidden="true" />{it.asset.kind === 'project' ? 'It works!' : 'Fixed!'}
			</p>
		{:else if outcome}
			<p class="bg-muted inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-sm font-medium"><span class="size-2.5 rounded-full {outcome.dot}" aria-hidden="true"></span>{outcome.label}</p>
		{/if}

		{#if it.type === 'post' && it.post}
			<PostCard post={it.post} label={`photos by ${who}`} />
		{:else if it.type === 'entry' && it.entry}
			<LogEntryCard entry={it.entry} slug={it.workshop.slug} />
		{:else if it.type === 'help' && it.help}
			<div class="space-y-2 rounded-lg border border-amber-500/50 bg-amber-500/10 p-3 sm:p-4">
				<a href={href} class="flex items-center gap-2 text-sm font-medium text-amber-900 no-underline hover:underline dark:text-amber-200">
					<Icon.HelpWanted class="size-4" aria-hidden="true" />Help wanted · {it.asset.name}
				</a>
				<p class="line-clamp-6 text-base whitespace-pre-line break-words">{it.help.note}</p>
				<a href={`${href}?tab=discussion${it.help.comment_id ? `#comment-${it.help.comment_id}` : ''}`} class="inline-flex items-center gap-1.5 text-sm font-medium"><Icon.Comment class="size-4" aria-hidden="true" />Help in its thread</a>
			</div>
		{:else if it.type === 'solved' && it.help}
			<div class="space-y-2 rounded-lg border border-green-600/30 bg-green-600/5 p-3 sm:p-4">
				<a href={href} class="flex items-center gap-2 text-sm font-medium text-green-800 no-underline hover:underline dark:text-green-300">
					<Icon.Selected class="size-4" aria-hidden="true" />Solved{#if it.helped}{' '}with help from {it.helped.by}{/if} · {it.asset.name}
				</a>
				<p class="text-muted-foreground line-clamp-3 text-sm whitespace-pre-line break-words">{it.help.note}</p>
				{#if it.helped?.body}<p class="line-clamp-4 text-base break-words">“{it.helped.body}”</p>{/if}
				{#if it.helped}<a href={it.helped.url} class="inline-flex items-center gap-1.5 text-sm font-medium"><Icon.Comment class="size-4" aria-hidden="true" />See the answer</a>{/if}
			</div>
		{:else if it.type === 'comment' && c}
			<div class="space-y-2 rounded-lg border p-3 sm:p-4">
				<a href={conversation} class="text-muted-foreground flex items-center gap-2 text-sm no-underline hover:underline">
					<span class="bg-muted grid size-8 shrink-0 place-items-center overflow-hidden rounded border">
						{#if it.asset.cover_thumb_url}<img src={smallUrl(it.asset.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-4" aria-hidden="true" />{/if}
					</span>
					<span class="truncate">{it.asset.name} · {c.entry_id ? 'Logbook entry' : 'Discussion'}</span>
				</a>
				{#if c.body}<div class="line-clamp-6 text-base leading-snug break-words"><RichText text={c.body} /></div>{/if}
				{#if c.photos?.length}<EntryPhotos photos={c.photos} label={`comment by ${who}`} />{/if}
				<a href={conversation} class="inline-flex items-center gap-1.5 text-sm font-medium">
					<Icon.Comment class="size-4" aria-hidden="true" />{c.count > 1 ? `${c.count} comments · View conversation` : 'View conversation'}
				</a>
			</div>
		{:else}
			<a href={href} class="hover:bg-muted flex items-center gap-3 rounded-lg border p-3 no-underline">
				<span class="bg-muted text-muted-foreground grid size-14 shrink-0 place-items-center overflow-hidden rounded-md border">
					{#if it.asset.cover_thumb_url}<img src={smallUrl(it.asset.cover_thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<kind.icon class="size-6" aria-hidden="true" />{/if}
				</span>
				<span class="min-w-0">
					<span class="text-foreground block truncate text-base font-semibold">{it.asset.name}</span>
					<span class="text-muted-foreground text-sm">{kind.label}</span>
				</span>
			</a>
		{/if}
	</div>
</article>
