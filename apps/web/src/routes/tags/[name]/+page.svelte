<!--
  #tag: everything tagged with it that the reader may see, newest first:
  items (tagged by hand or in their notes), logbook entries and discussions.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import { page } from '$app/state';
	import { breadcrumbs, siteOrigin } from '#lib/seo.js';
	import * as Icon from '#lib/icons.js';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import ItemTile from '#lib/components/item-tile.svelte';
	import LogEntryCard from '#lib/components/log-entry-card.svelte';
	import RichText from '#lib/components/rich-text.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import PostCard from '#lib/components/post-card.svelte';
	import { timeAgo } from '#lib/format.js';
	import type { TagPage } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const t = $derived(data.tag);
	const origin = $derived(siteOrigin(page.url.origin));
	const path = $derived(`/tags/${t.tag.name}`);
	const kind = $derived(page.url.searchParams.get('kind') ?? '');
	const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;
	const FILTERS = $derived([
		{ value: '', label: 'All', icon: Icon.Hashtag, n: t.counts.items + t.counts.entries + t.counts.comments + (t.counts.posts ?? 0) },
		{ value: 'post', label: 'Posts', icon: Icon.Image, n: t.counts.posts ?? 0 },
		{ value: 'item', label: 'Items', icon: Icon.Inventory, n: t.counts.items },
		{ value: 'entry', label: 'Logbook', icon: Icon.Logbook, n: t.counts.entries },
		{ value: 'comment', label: 'Discussions', icon: Icon.Comment, n: t.counts.comments }
	]);
	const filterHref = (k: string) => `${path}${k ? `?kind=${k}` : ''}`;
	const summary = $derived(
		[
			t.counts.items && plural(t.counts.items, 'item', 'items'),
			t.counts.entries && plural(t.counts.entries, 'logbook entry', 'logbook entries'),
			t.counts.comments && plural(t.counts.comments, 'discussion', 'discussions'),
			t.counts.posts && plural(t.counts.posts, 'post', 'posts')
		]
			.filter(Boolean)
			.join(', ')
	);
	const description = $derived(`#${t.tag.label}: ${summary} from the workshops on a09f.`);

	// Older pages added in place; back to the first page when the filter changes.
	let older = $state<TagPage['items']>([]);
	let next = $state<{ hasMore: boolean; before?: string } | null>(null);
	let loading = $state(false);
	let error = $state('');
	$effect(() => {
		void t;
		older = [];
		next = null;
	});
	const keyOf = (it: TagPage['items'][number]) => `${it.kind}-${it.item?.id ?? it.entry?.id ?? it.comment?.id ?? it.post?.id}`;
	const items = $derived.by(() => {
		const seen = new Set(t.items.map(keyOf));
		return [...t.items, ...older.filter((i) => !seen.has(keyOf(i)))];
	});
	const hasMore = $derived(next ? next.hasMore : t.has_more);
	const before = $derived(next ? next.before : t.before);
	const olderHref = $derived.by(() => {
		const u = new URL(page.url.href);
		if (before) u.searchParams.set('before', before);
		return `${u.pathname}${u.search}`;
	});

	async function loadOlder(e: MouseEvent) {
		if (!before) return;
		e.preventDefault();
		loading = true;
		error = '';
		try {
			const qs = new URLSearchParams({ before });
			if (kind) qs.set('kind', kind);
			const res = await fetch(`${path}/older?${qs}`);
			const p = (await res.json()) as TagPage & { message?: string };
			if (!res.ok) throw new Error(p.message ?? 'Could not load more.');
			older = [...older, ...p.items];
			next = { hasMore: p.has_more, before: p.before };
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			loading = false;
		}
	}
</script>

<Seo
	title={`#${t.tag.label}`}
	{description}
	{path}
	noindex={!!kind || !!page.url.searchParams.get('before')}
	schema={[
		{ '@type': 'CollectionPage', name: `#${t.tag.label}`, url: `${origin}${path}`, isPartOf: { '@id': `${origin}/#website` } },
		breadcrumbs(origin, [
			{ name: 'a09f', path: '/' },
			{ name: 'Tags', path: '/tags' },
			{ name: `#${t.tag.label}`, path }
		])
	]}
/>

<div class="space-y-6">
	<header class="space-y-2">
		<p class="text-muted-foreground text-sm"><a href="/tags">Tags</a></p>
		<h1 class="flex items-center gap-1 text-2xl font-bold break-all sm:text-3xl"><Icon.Hashtag class="text-primary size-7 shrink-0" aria-hidden="true" /><span class="sr-only">#</span>{t.tag.label}</h1>
		<p class="text-muted-foreground text-base">{summary}</p>
	</header>

	<FieldFilter nothing={!summary} />
	<nav class="flex flex-wrap gap-2" aria-label="Show">
		{#each FILTERS.filter((f) => f.value === '' || f.n > 0) as f (f.value)}
			{@const active = kind === f.value}
			<a
				href={filterHref(f.value)}
				data-sveltekit-reset="false"
				data-sveltekit-noscroll
				aria-current={active ? 'true' : undefined}
				class="inline-flex h-9 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium no-underline {active ? 'bg-primary text-primary-foreground border-primary' : 'text-foreground hover:bg-muted'}"
			>
				<f.icon class="size-4" aria-hidden="true" />{f.label}<span class="tabular-nums opacity-70">{f.n}</span>
			</a>
		{/each}
	</nav>

	{#if items.length}
		<ul class="space-y-3">
			{#each items as it (keyOf(it))}
				<li>
					{#if it.post}
						{@const po = it.post}
						<article class="space-y-2 rounded-lg border p-3 sm:p-4">
							<p class="text-muted-foreground text-sm">
								<a href={`/u/${po.author.handle}`} class="text-foreground font-medium">{po.author.name || po.author.handle}</a>
								{#if po.workshop}<span> in </span><a href={`/w/${po.workshop.slug}`}>{po.workshop.name}</a>{/if}
								<span aria-hidden="true">·</span> <time datetime={it.at}>{timeAgo(it.at)}</time>
							</p>
							<PostCard post={po} label={`photos by ${po.author.name || po.author.handle}`} />
						</article>
					{:else if it.item}
						<ItemTile item={it.item} />
					{:else if it.entry}
						<LogEntryCard entry={it.entry} slug={it.entry.workshop_slug ?? ''} />
					{:else if it.comment}
						{@const c = it.comment}
						<article class="space-y-2 rounded-lg border p-3 sm:p-4">
							<p class="text-muted-foreground flex flex-wrap items-center gap-x-1.5 text-sm">
								<Icon.Comment class="size-4" aria-hidden="true" />
								{#if c.author}<a href={`/u/${c.author.handle}`} class="text-foreground font-medium">{c.author.name || c.author.handle}</a>{:else}Someone{/if}
								<span>on <a href={c.url}>{c.item.name}</a></span>
								<span aria-hidden="true">·</span><time datetime={it.at}>{timeAgo(it.at)}</time>
							</p>
							<div class="line-clamp-6 text-base break-words"><RichText text={c.body} /></div>
							<a href={c.url} class="inline-flex items-center gap-1 text-sm font-medium"><Icon.Continue class="size-4" aria-hidden="true" />See the discussion</a>
						</article>
					{/if}
				</li>
			{/each}
		</ul>
		{#if hasMore}
			<ShowOlder href={olderHref} label="Show older" {loading} {error} onclick={loadOlder} />
		{/if}
	{:else if summary}
		<p class="text-muted-foreground text-base">Nothing of this kind is tagged #{t.tag.label} yet.</p>
	{/if}
</div>
