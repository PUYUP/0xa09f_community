<!-- Everything one follows: repairs, projects and tools, workshops, device models, people. -->
<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { scrollTabs } from '#lib/tabs.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { jobLabel, kindOf } from '#lib/assets.js';
	import * as Icon from '#lib/icons.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import Seo from '#lib/components/seo.svelte';
	import StatusBadge from '#lib/components/status-badge.svelte';
	import WorkshopLogo from '#lib/components/workshop-logo.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import type { Follow } from '#lib/server/api.js';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	const c = $derived(data.counts);
	const tabs = $derived([
		{ of: '', label: 'All', icon: Icon.List, count: c.item + c.workshop + c.model + c.person },
		{ of: 'item', label: 'Items', icon: Icon.Device, count: c.item },
		{ of: 'workshop', label: 'Workshops', icon: Icon.Workshop, count: c.workshop },
		{ of: 'model', label: 'Models', icon: Icon.Model, count: c.model },
		{ of: 'person', label: 'People', icon: Icon.People, count: c.person }
	]);
	const NOTHING: Record<string, string> = {
		'': 'You do not follow anything yet',
		item: 'You do not follow any repair, project or tool',
		workshop: 'You do not follow any workshop',
		model: 'You do not follow any model',
		person: 'You do not follow anyone'
	};
	const GONE = { item: 'An item', workshop: 'A workshop', model: 'A model', person: 'Someone' };
	const back = $derived(page.url.pathname + page.url.search);
	const address = (of: string, before = 0) => {
		const qs = new URLSearchParams();
		if (of) qs.set('of', of);
		if (before) qs.set('before', String(before));
		return `/following${qs.size ? `?${qs}` : ''}`;
	};
	const what = (f: Follow) => {
		if (f.of === 'item') return `${jobLabel(f.kind ?? '')} · ${f.about}`;
		if (f.of === 'model') return `${f.field === 'vehicle' ? 'Vehicle' : 'Device'} model · ${f.items} ${f.items === 1 ? 'item' : 'items'}`;
		return f.of === 'person' ? (f.about ?? '') : 'Workshop';
	};
</script>

<Seo title="Following" description="The repairs, projects, workshops, models and people you follow on a09f." noindex />

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<h1 class="text-2xl font-bold sm:text-3xl">Following</h1>
		<div class="flex flex-wrap gap-2">
			<Button href="/?following=1#feed-title" variant="outline" class="h-11 text-base"><Icon.Feed data-icon="inline-start" class="size-5" aria-hidden="true" /> Following feed</Button>
			<Button href="/settings/notifications" variant="ghost" class="h-11 text-base"><Icon.EmailSettings data-icon="inline-start" class="size-5" aria-hidden="true" /> Email settings</Button>
		</div>
	</div>
	<p class="text-muted-foreground max-w-2xl text-base sm:text-lg">What is new on these shows up under the bell, one line for each, and by email at most once a day. Others do not see this list, but whoever you follow is told.</p>

	<nav class="tabs-row" use:scrollTabs={page.url.pathname + page.url.search} aria-label="What you follow">
		{#each tabs as tab (tab.of)}
			{@const active = data.of === tab.of}
			<a
				href={address(tab.of)}
				aria-current={active ? 'page' : undefined}
				class="inline-flex flex-1 flex-col items-center gap-1 border-b-2 px-3 py-2 text-xs font-medium sm:flex-none sm:flex-row sm:gap-2 sm:px-4 sm:py-3 sm:text-base {active
					? 'border-primary text-foreground'
					: 'text-muted-foreground hover:text-foreground border-transparent'}"
			>
				<tab.icon class="size-5" aria-hidden="true" /><span>{tab.label}{#if tab.count}&nbsp;<span class="text-muted-foreground font-normal tabular-nums">{tab.count}</span>{/if}</span>
			</a>
		{/each}
	</nav>

	{#if data.follows.length}
		<ul class="divide-y rounded-lg border">
			{#each data.follows as f (f.id)}
				{@const name = f.seen ? (f.name ?? '') : `${GONE[f.of]} you can no longer see`}
				<li class="flex flex-col gap-3 p-3 sm:flex-row sm:items-center sm:p-4">
					<div class="flex min-w-0 flex-1 items-center gap-3">
						{#if f.of === 'person' && f.seen}
							<PersonAvatar person={{ handle: f.about?.slice(1), name: f.name, avatar_url: f.image_url }} class="size-12 text-lg" />
						{:else if f.of === 'workshop' && f.seen}
							<WorkshopLogo workshop={{ name: f.name ?? '', slug: f.url?.slice(3) ?? '', logo_url: f.image_url ?? null }} />
						{:else}
							{@const KindIcon = !f.seen ? Icon.Private : f.of === 'model' ? Icon.Model : kindOf(f.kind ?? 'device', f.vehicle_type).icon}
							<span class="bg-muted text-muted-foreground grid size-12 shrink-0 place-items-center overflow-hidden rounded-md border">
								{#if f.image_url}<img src={smallUrl(f.image_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<KindIcon class="size-6" aria-hidden="true" />{/if}
							</span>
						{/if}
						<div class="min-w-0 space-y-0.5">
							{#if f.seen}
								<a href={f.url} class="text-foreground block font-semibold break-words no-underline hover:underline">{name}</a>
								<p class="text-muted-foreground flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">{what(f)}{#if f.status}<StatusBadge kind={f.kind ?? ''} status={f.status} outcome={f.outcome} />{/if}</p>
							{:else}
								<p class="text-muted-foreground font-medium">{name}</p>
								<p class="text-muted-foreground text-sm">It was made private, or moved out of your reach.</p>
							{/if}
						</div>
					</div>
					<div class="grid grid-cols-2 gap-2 sm:flex sm:shrink-0">
						{#if f.seen}
							<form method="POST" action="?/notify" use:enhance>
								<input type="hidden" name="back" value={back} />
								<input type="hidden" name="id" value={f.id} />
								<input type="hidden" name="on" value={f.notify ? '0' : '1'} />
								<Button type="submit" variant="outline" class="h-10 w-full text-sm" aria-pressed={f.notify} aria-label={`Notifications about ${name}`} title={f.notify ? 'Turn off notifications' : 'Turn on notifications'}>
									{#if f.notify}<Icon.Following data-icon="inline-start" class="text-primary size-4" aria-hidden="true" /> Notifications on{:else}<Icon.BellOff data-icon="inline-start" class="size-4" aria-hidden="true" /> Notifications off{/if}
								</Button>
							</form>
						{/if}
						<form method="POST" action="?/unfollow" use:enhance>
							<input type="hidden" name="back" value={back} />
							<input type="hidden" name="id" value={f.id} />
							<ConfirmSubmit title={f.seen ? `Stop following ${name}?` : 'Take it off this list?'} description={f.seen ? 'You will not be told what is new there. You can follow it again at any time.' : 'You can follow it again only when it can be seen again.'} confirmLabel="Stop following" confirmIcon={Icon.Unfollow} variant="ghost" class="h-10 w-full text-sm">
								<Icon.Unfollow data-icon="inline-start" class="size-4" aria-hidden="true" /> Stop following
							</ConfirmSubmit>
						</form>
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<EmptyState icon={Icon.Follow} title={data.paged ? 'Nothing older' : NOTHING[data.of]} text="Press Follow on a repair, a workshop, a device model or a person, and hear what happens there.">
			<Button href="/workshops/discover" class="h-11 text-base"><Icon.Discover data-icon="inline-start" class="size-5" aria-hidden="true" /> Discover workshops</Button>
			<Button href="/help" variant="outline" class="h-11 text-base"><Icon.HelpWanted data-icon="inline-start" class="size-5" aria-hidden="true" /> Needs help</Button>
		</EmptyState>
	{/if}

	{#if data.has_more || data.paged}
		<nav class="flex flex-wrap items-center justify-between gap-3" aria-label="More you follow">
			{#if data.paged}
				<a href={address(data.of)} class="hover:bg-muted inline-flex h-11 items-center gap-2 rounded-md border px-4 text-base font-medium"><Icon.Previous class="size-5" aria-hidden="true" />Latest</a>
			{:else}<span></span>{/if}
			{#if data.has_more}
				<a href={address(data.of, data.follows.at(-1)?.id)} class="hover:bg-muted inline-flex h-11 items-center gap-2 rounded-md border px-4 text-base font-medium">Followed earlier<Icon.Next class="size-5" aria-hidden="true" /></a>
			{/if}
		</nav>
	{/if}
</div>
