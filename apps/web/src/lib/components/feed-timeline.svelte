<!--
  A Feed: All · Logbook · Discussions · Photos (signed in, everyone's feed also:
  Everyone · Following), then one row after another, newest
  first, and "Show older" (added in place; a link to the next page without
  JavaScript). Used by a workshop's Feed and by everyone's (/, /feed).
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import FeedItemRow from '#lib/components/feed-item.svelte';
	import ShowOlder from '#lib/components/show-older.svelte';
	import type { FeedItem, FeedPage } from '#lib/server/api.js';

	let {
		feed,
		more,
		showWorkshop = false,
		scopes = false,
		empty,
		emptyFollowing = empty
	}: {
		feed: FeedPage;
		/** where the next page comes from as JSON (gets ?show=&before=) */
		more: string;
		showWorkshop?: boolean;
		/** signed in, everyone's feed: only what one follows, on request */
		scopes?: boolean;
		empty: Snippet;
		/** ...when nothing happened there */
		emptyFollowing?: Snippet;
	} = $props();

	const show = $derived(page.url.searchParams.get('show') ?? '');
	const following = $derived(scopes && page.url.searchParams.get('following') === '1');
	const scopeHref = (only: boolean) => {
		const u = new URL(page.url.href);
		u.searchParams.delete('before');
		if (only) u.searchParams.set('following', '1');
		else u.searchParams.delete('following');
		return `${u.pathname}${u.search}`;
	};
	const SCOPES = [
		{ only: false, label: 'Everyone', icon: Icon.People },
		{ only: true, label: 'Following', icon: Icon.Following }
	];
	const filterHref = (s: string) => {
		const u = new URL(page.url.href);
		u.searchParams.delete('before');
		if (s) u.searchParams.set('show', s);
		else u.searchParams.delete('show');
		return `${u.pathname}${u.search}`;
	};
	const FILTERS = [
		{ value: '', label: 'All', icon: Icon.Feed },
		{ value: 'entry', label: 'Logbook', icon: Icon.Logbook },
		{ value: 'comment', label: 'Discussions', icon: Icon.Comment },
		{ value: 'post', label: 'Photos', icon: Icon.Image }
	];

	// Older pages added in place; back to the first page when the filter changes.
	let older = $state<FeedItem[]>([]);
	let next = $state<{ hasMore: boolean; before?: string } | null>(null);
	let loading = $state(false);
	let error = $state('');
	$effect(() => {
		void feed;
		older = [];
		next = null;
	});
	const items = $derived.by(() => {
		const seen = new Set(feed.items.map((i) => i.key));
		return [...feed.items, ...older.filter((i) => !seen.has(i.key))];
	});
	const hasMore = $derived(next ? next.hasMore : feed.has_more);
	const before = $derived(next ? next.before : feed.before);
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
			if (show) qs.set('show', show);
			if (following) qs.set('following', '1');
			const res = await fetch(`${more}?${qs}`);
			const p = (await res.json()) as FeedPage & { message?: string };
			if (!res.ok) throw new Error(p.message ?? 'Could not load older activity.');
			older = [...older, ...p.items];
			next = { hasMore: p.has_more, before: p.before };
		} catch (err) {
			error = err instanceof Error ? err.message : String(err);
		} finally {
			loading = false;
		}
	}
</script>

{#if scopes}
	<nav class="mb-3 inline-grid grid-cols-2 gap-1 rounded-lg border p-1" aria-label="Whose activity">
		{#each SCOPES as s (s.only)}
			{@const active = following === s.only}
			<a
				href={scopeHref(s.only)}
				data-sveltekit-reset="false"
				data-sveltekit-noscroll
				aria-current={active ? 'true' : undefined}
				class="inline-flex h-9 items-center justify-center gap-1.5 rounded-md px-4 text-sm font-medium no-underline {active ? 'bg-secondary text-secondary-foreground' : 'text-muted-foreground hover:bg-muted hover:text-foreground'}"
			>
				<s.icon class="size-4" aria-hidden="true" />{s.label}
			</a>
		{/each}
	</nav>
{/if}
<nav class="flex flex-wrap gap-2" aria-label="Show">
	{#each FILTERS as f (f.value)}
		{@const active = show === f.value}
		<a
			href={filterHref(f.value)}
			data-sveltekit-reset="false"
			data-sveltekit-noscroll
			aria-current={active ? 'true' : undefined}
			class="inline-flex h-9 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium no-underline {active ? 'bg-primary text-primary-foreground border-primary' : 'text-foreground hover:bg-muted'}"
		>
			<f.icon class="size-4" aria-hidden="true" />{f.label}
		</a>
	{/each}
</nav>

{#if items.length}
	<ol class="mt-5">
		{#each items as it (it.key)}<li><FeedItemRow item={it} {showWorkshop} /></li>{/each}
	</ol>
	{#if hasMore}
		<ShowOlder href={olderHref} label="Show older activity" {loading} {error} onclick={loadOlder} />
	{/if}
{:else}
	<div class="mt-5">{#if following}{@render emptyFollowing()}{:else}{@render empty()}{/if}</div>
{/if}
