<!--
  Search across a09f: models, repairs and projects, logbook entries, comments and
  replies, posts, workshops and people. Only what the viewer may see.
  All shows the first few of each, a tab one page of a kind.
-->
<script lang="ts">
	import Seo from '#lib/components/seo.svelte';
	import FieldFilter from '#lib/components/field-filter.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import SearchSnippet from '#lib/components/search-snippet.svelte';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { itemHref, kindOf, statusLabel } from '#lib/assets.js';
	import { outcomeOf } from '#lib/outcomes.js';
	import { timeAgo } from '#lib/format.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { personName } from '#lib/people.js';
	import { modelFacts, modelHref, modelName, modelsHref } from '#lib/models.js';
	import { page } from '$app/state';
	import type { SearchResults, SearchType } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const r = $derived(data.results);

	type Kind = Exclude<SearchType, 'all'>;
	const TABS: { value: SearchType; label: string; icon: typeof Icon.Search }[] = [
		{ value: 'all', label: 'All', icon: Icon.Search },
		{ value: 'models', label: 'Models', icon: Icon.Model },
		{ value: 'items', label: 'Repairs & projects', icon: Icon.Device },
		{ value: 'entries', label: 'Logbook', icon: Icon.Logbook },
		{ value: 'comments', label: 'Comments', icon: Icon.Comment },
		{ value: 'posts', label: 'Posts', icon: Icon.Image },
		{ value: 'workshops', label: 'Workshops', icon: Icon.Workshop },
		{ value: 'people', label: 'People', icon: Icon.People }
	];
	const total = $derived(r ? Object.values(r.counts).reduce((a, b) => a + b, 0) : 0);
	const href = (type: SearchType, page = 1) => {
		const p = new URLSearchParams({ q: data.q });
		if (type !== 'all') p.set('type', type);
		if (page > 1) p.set('page', String(page));
		return `/search?${p}`;
	};
	const show = (k: Kind) => data.type === 'all' || data.type === k;
	const tabLabel = (k: Kind) => TABS.find((t) => t.value === k)!.label;

	// Where a comment is: under its post, on its logbook entry, or in the item's discussion.
	const commentHref = (c: SearchResults['comments'][number]) => {
		if (c.post_id) return `/p/${c.post_id}#comment-${c.id}`;
		if (!c.asset || !c.workshop) return '#';
		const item = itemHref(c.workshop.slug, c.asset.kind, c.asset.id);
		return c.entry_id ? `${item}/log/${c.entry_id}#comment-${c.id}` : `${item}?tab=discussion#comment-${c.id}`;
	};
	const commentWhere = (c: SearchResults['comments'][number]) =>
		c.post_id ? 'a post' : c.entry_id ? `a logbook entry of ${c.asset?.name ?? 'an item'}` : (c.asset?.name ?? 'an item');
	const who = (a?: { handle: string; name: string }) => (a ? a.name || '@' + a.handle : 'Deleted account');

</script>

<Seo title={data.q ? `${data.q}: search` : 'Search'} description="Search repairs, projects, logbooks, comments, posts, workshops and people on a09f." path="/search" noindex />

<div class="mx-auto max-w-3xl space-y-6">
	<h1 class="text-2xl font-bold sm:text-3xl">Search</h1>

	<form method="GET" action="/search" role="search" class="flex gap-2">
		{#if data.type !== 'all'}<input type="hidden" name="type" value={data.type} />{/if}
		<div class="relative flex-1">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<Input
				type="search"
				name="q"
				value={data.q}
				maxlength={200}
				placeholder="A model, a fault, a part, a name…"
				aria-label="Search a09f"
				autofocus={!data.q}
				class="h-12 pl-10 text-base"
			/>
		</div>
		<Button type="submit" size="lg" class="h-12 text-base"><Icon.Search data-icon="inline-start" class="size-5" aria-hidden="true" /> Search</Button>
	</form>

	<FieldFilter nothing={!!r && total === 0} />

	{#if !r}
		<EmptyState icon={Icon.Search} title="Find it on a09f" text="Repairs and projects (name, brand, model, serial), logbook entries, comments and replies, posts, workshops and people. Try a model like CB750 or 4291B, or a fault like rust or hum.">
			<Button href={modelsHref(page.data.showField || undefined)} variant="outline" class="h-11 text-base"><Icon.Model data-icon="inline-start" class="size-5" aria-hidden="true" /> Browse by brand and model</Button>
		</EmptyState>
	{:else}
		<nav class="flex flex-wrap gap-2" aria-label="Kinds of results">
			{#each TABS as t (t.value)}
				{@const active = data.type === t.value}
				{@const n = t.value === 'all' ? total : r.counts[t.value as Kind]}
				<a
					href={href(t.value)}
					data-sveltekit-noscroll
					aria-current={active ? 'page' : undefined}
					class="inline-flex h-9 items-center gap-1.5 rounded-full border px-3.5 text-sm font-medium no-underline {active ? 'bg-primary text-primary-foreground border-primary' : 'text-foreground hover:bg-muted'}"
				>
					<t.icon class="size-4" aria-hidden="true" />{t.label}<span class={active ? 'opacity-80' : 'text-muted-foreground'}>{n}</span>
				</a>
			{/each}
		</nav>

		{#if total === 0}
			<EmptyState icon={Icon.ClearSearch} title={`Nothing found for “${data.q}”`} text="Check the spelling, or try fewer or shorter words: every word must match, and the start of a word is enough (tub finds tube)." />
		{:else}
			{#snippet heading(k: Kind)}
				{#if data.type === 'all' && r.counts[k] > 0}
					<div class="flex items-baseline justify-between gap-3">
						<h2 class="text-lg font-semibold">{tabLabel(k)} <span class="text-muted-foreground font-normal">{r.counts[k]}</span></h2>
						{#if r.counts[k] > 3}<a href={href(k)} class="inline-flex items-center gap-1 text-base">See all<Icon.Next class="size-4" aria-hidden="true" /></a>{/if}
					</div>
				{/if}
			{/snippet}

			<div class="space-y-8">
				{#if show('models') && r.models.length}
					<section class="space-y-3">
						{@render heading('models')}
						<ul class="divide-y rounded-lg border">
							{#each r.models as m (modelHref(m))}
								<li>
									<a href={modelHref(m)} class="hover:bg-muted flex items-center gap-3 p-4 no-underline">
										<span class="bg-muted grid size-10 shrink-0 place-items-center rounded-md" aria-hidden="true"><Icon.Model class="text-muted-foreground size-5" /></span>
										<div class="min-w-0 flex-1">
											<p class="text-foreground text-lg font-semibold break-words">{modelName(m)}</p>
											<p class="text-muted-foreground text-sm tabular-nums">{modelFacts(m)}</p>
										</div>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if show('items') && r.items.length}
					<section class="space-y-3">
						{@render heading('items')}
						<ul class="divide-y rounded-lg border">
							{#each r.items as it (it.id)}
								{@const kind = kindOf(it.kind, it.vehicle_type)}
								<li>
									<a href={itemHref(it.workshop.slug, it.kind, it.id)} class="hover:bg-muted flex gap-3 p-4 no-underline">
										{#if it.cover_thumb_url}
											<img src={smallUrl(it.cover_thumb_url)} alt="" class="bg-muted size-16 shrink-0 rounded-md object-cover" loading="lazy" />
										{:else}
											<span class="bg-muted grid size-16 shrink-0 place-items-center rounded-md" aria-hidden="true"><kind.icon class="text-muted-foreground size-7" /></span>
										{/if}
										<div class="min-w-0 flex-1 space-y-1">
											<p class="text-foreground text-lg font-semibold">{it.name}</p>
											<p class="text-muted-foreground text-sm">
												{kind.label}{#if it.brand || it.model}{' · '}{[it.brand, it.model].filter(Boolean).join(' ')}{/if}{#if it.status}{' · '}{outcomeOf(it.outcome)?.label ?? statusLabel(it.status)}{/if}{' · '}{it.workshop.name}
											</p>
											{#if it.snippet}<SearchSnippet text={it.snippet} />{/if}
										</div>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if show('entries') && r.entries.length}
					<section class="space-y-3">
						{@render heading('entries')}
						<ul class="divide-y rounded-lg border">
							{#each r.entries as e (e.id)}
								<li>
									<a href={`${itemHref(e.workshop.slug, e.asset.kind, e.asset.id)}/log/${e.id}`} class="hover:bg-muted block space-y-1 p-4 no-underline">
										<p class="text-sm">
											<span class="text-foreground font-semibold">{e.asset.name}</span>
											<span class="text-muted-foreground">{' · '}{e.workshop.name}{' · '}{who(e.author)}{' · '}<time datetime={e.created_at}>{timeAgo(e.created_at)}</time></span>
										</p>
										{#if e.title}<p class="text-foreground text-base font-medium">{e.title}</p>{/if}
										<SearchSnippet text={e.snippet} />
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if show('comments') && r.comments.length}
					<section class="space-y-3">
						{@render heading('comments')}
						<ul class="divide-y rounded-lg border">
							{#each r.comments as c (c.id)}
								<li>
									<a href={commentHref(c)} class="hover:bg-muted flex gap-3 p-4 no-underline">
										<PersonAvatar person={c.author} class="size-10 text-sm" />
										<div class="min-w-0 flex-1 space-y-1">
											<p class="text-sm">
												<span class="text-foreground font-semibold">{who(c.author)}</span>
												<span class="text-muted-foreground">{c.is_reply ? ' replied on ' : ' commented on '}</span><span class="text-foreground font-medium">{commentWhere(c)}</span>
												<span class="text-muted-foreground">{#if c.workshop}{' · '}{c.workshop.name}{/if}{' · '}<time datetime={c.created_at}>{timeAgo(c.created_at)}</time></span>
											</p>
											<SearchSnippet text={c.snippet} />
										</div>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if show('posts') && r.posts.length}
					<section class="space-y-3">
						{@render heading('posts')}
						<ul class="divide-y rounded-lg border">
							{#each r.posts as p (p.id)}
								<li>
									<a href={`/p/${p.id}`} class="hover:bg-muted flex gap-3 p-4 no-underline">
										{#if p.cover_thumb_url}<img src={smallUrl(p.cover_thumb_url)} alt="" class="bg-muted size-16 shrink-0 rounded-md object-cover" loading="lazy" />{/if}
										<div class="min-w-0 flex-1 space-y-1">
											<p class="text-sm">
												<span class="text-foreground font-semibold">{who(p.author)}</span>
												<span class="text-muted-foreground">{p.workshop ? ` in ${p.workshop.name}` : ' on their profile'}{' · '}<time datetime={p.created_at}>{timeAgo(p.created_at)}</time></span>
											</p>
											<SearchSnippet text={p.snippet} />
										</div>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if show('workshops') && r.workshops.length}
					<section class="space-y-3">
						{@render heading('workshops')}
						<ul class="divide-y rounded-lg border">
							{#each r.workshops as w (w.slug)}
								<li>
									<a href={`/w/${w.slug}`} class="hover:bg-muted flex items-center gap-3 p-4 no-underline">
										<WorkshopLogo workshop={w} size="sm" />
										<div class="min-w-0 flex-1">
											<p class="text-foreground text-lg font-semibold">{w.name}</p>
											<p class="text-muted-foreground line-clamp-2 text-sm">
												{#if w.owner_handle}by {w.owner_name || '@' + w.owner_handle}{/if}{#if w.owner_handle && w.description}{' · '}{/if}{w.description}
											</p>
										</div>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if show('people') && r.people.length}
					<section class="space-y-3">
						{@render heading('people')}
						<ul class="divide-y rounded-lg border">
							{#each r.people as p (p.handle)}
								<li>
									<a href={`/u/${p.handle}`} class="hover:bg-muted flex items-center gap-3 p-4 no-underline">
										<PersonAvatar person={p} class="size-12 text-base" />
										<div class="min-w-0 flex-1">
											<p class="text-foreground text-lg font-semibold">{personName(p)}</p>
											<p class="text-muted-foreground line-clamp-2 text-sm">@{p.handle}{#if p.bio}{' · '}{p.bio}{/if}</p>
										</div>
									</a>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				{#if data.type !== 'all' && r.counts[data.type as Kind] === 0}
					<p class="text-muted-foreground text-base">No {tabLabel(data.type as Kind).toLowerCase()} match “{data.q}”. <a href={href('all')}>See all results</a></p>
				{/if}

				{#if data.type !== 'all' && (data.page > 1 || r.has_more)}
					<nav class="flex justify-between gap-3" aria-label="Pages">
						{#if data.page > 1}
							<Button href={href(data.type, data.page - 1)} variant="outline" size="lg" class="h-11 text-base"><Icon.Previous data-icon="inline-start" class="size-5" aria-hidden="true" /> Previous</Button>
						{:else}<span></span>{/if}
						{#if r.has_more}
							<Button href={href(data.type, data.page + 1)} variant="outline" size="lg" class="h-11 text-base">Next<Icon.Next data-icon="inline-end" class="size-5" aria-hidden="true" /></Button>
						{/if}
					</nav>
				{/if}
			</div>
		{/if}
	{/if}
</div>
