<!--
  "New entry" on the workshop's Logbook: a dialog to choose what the entry is
  about. Chips narrow it to Repairs, Projects or Tools (it opens on the kind
  the Logbook shows). The repairs and projects on the bench come first, one
  tap each; Tools lists the most recently changed tools; a search finds any
  of the kind chosen. Choosing goes to ?for=<id>, where the entry form opens,
  or (onchoose) is handed to the page: a quick log's "Assign to…".
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import { goto } from '$app/navigation';
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { jobLabel, kindOf, statusLabel } from '#lib/assets.js';

	type Item = { id: number; name: string; kind: string; vehicle_type?: string; status?: string; cover_thumb_url?: string | null };
	type Kind = '' | 'device' | 'project' | 'tool';
	let {
		slug,
		repairs,
		projects,
		start = '',
		label = 'New entry',
		title = 'What is the entry about?',
		variant = 'default',
		busy = false,
		onchoose
	}: {
		slug: string;
		repairs: Item[];
		projects: Item[];
		start?: Kind;
		label?: string;
		title?: string;
		variant?: 'default' | 'outline';
		busy?: boolean;
		/** instead of going to the Logbook's form */
		onchoose?: (it: Item) => void;
	} = $props();

	let open = $state(false);
	let kind = $state<Kind>('');
	const chips: { kind: Kind; label: string; icon: typeof Icon.Device; n?: () => number }[] = [
		{ kind: '', label: 'All', icon: Icon.Logbook },
		{ kind: 'device', label: 'Repairs', icon: Icon.Device, n: () => repairs.length },
		{ kind: 'project', label: 'Projects', icon: Icon.Project, n: () => projects.length },
		{ kind: 'tool', label: 'Tools', icon: Icon.Tool }
	];
	// Without a search: the bench in groups (Repairs, then Projects), or the recent tools.
	const groups = $derived(
		[
			{ kind: 'device', title: 'Repairs on the bench', items: repairs },
			{ kind: 'project', title: 'Projects on the bench', items: projects }
		].filter((g) => g.items.length && (!kind || kind === g.kind))
	);
	let recentTools = $state<Item[] | null>(null);
	async function loadTools() {
		if (recentTools) return;
		try {
			const res = await fetch(`/w/${slug}/inventory/tools`);
			const data = (await res.json()) as { tools?: { id: number; name: string }[]; message?: string };
			if (!res.ok) throw new Error(data.message ?? 'That did not load.');
			recentTools = (data.tools ?? []).slice(0, 8).map((t) => ({ ...t, kind: 'tool' }));
		} catch (e) {
			failed = e instanceof Error ? e.message : String(e);
		}
	}
	function show() {
		kind = start;
		q = '';
		found = [];
		failed = '';
		open = true;
		if (kind === 'tool') loadTools();
	}
	function pick(k: Kind) {
		kind = k;
		if (k === 'tool') loadTools();
		if (q.trim()) search();
	}
	let q = $state('');
	let found = $state<Item[]>([]);
	let loading = $state(false);
	let failed = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let latest = 0;

	async function search() {
		const term = q.trim();
		if (!term) {
			found = [];
			return;
		}
		const mine = ++latest;
		loading = true;
		failed = '';
		try {
			const get = async (what: 'devices' | 'tools', kind: string) => {
				const res = await fetch(`/w/${slug}/inventory/${what}?q=${encodeURIComponent(term)}`);
				const data = (await res.json()) as Record<string, { id: number; name: string; status?: string; kind?: string; vehicle_type?: string }[]> & { message?: string };
				if (!res.ok) throw new Error((data.message as unknown as string) ?? 'That did not load.');
				return (data[what] ?? []).map((x) => ({ ...x, kind: x.kind ?? kind })); // devices come with projects
			};
			const none = Promise.resolve([] as Item[]);
			const [devices, tools] = await Promise.all([kind === 'tool' ? none : get('devices', 'device'), kind === '' || kind === 'tool' ? get('tools', 'tool') : none]);
			if (mine === latest) found = [...devices.filter((d) => !kind || d.kind === kind), ...tools];
		} catch (e) {
			if (mine === latest) failed = e instanceof Error ? e.message : String(e);
		} finally {
			if (mine === latest) loading = false;
		}
	}
	function typed() {
		clearTimeout(timer);
		timer = setTimeout(search, 250);
	}
	function choose(it: Item) {
		open = false;
		if (onchoose) onchoose(it);
		else goto(`/w/${slug}/logbook?for=${it.id}`); // the form opens at the top
	}
</script>

{#snippet row(it: Item)}
	{@const k = kindOf(it.kind, it.vehicle_type)}
	<li>
		<button type="button" class="hover:bg-muted flex w-full items-center gap-3 p-3 text-left" onclick={() => choose(it)}>
			<span class="bg-muted text-muted-foreground flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md border">
				{#if it.cover_thumb_url}<img src={smallUrl(it.cover_thumb_url)} alt="" class="size-full object-cover" />{:else}<k.icon class="size-5" aria-hidden="true" />{/if}
			</span>
			<span class="min-w-0 flex-1">
				<span class="block text-base break-words">{it.name}</span>
				<span class="text-muted-foreground block text-sm">{jobLabel(it.kind)}{#if it.status}{' '}· {statusLabel(it.status)}{/if}</span>
			</span>
			<Icon.Next class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
		</button>
	</li>
{/snippet}

<Button type="button" {variant} class="h-11 w-full text-base sm:w-auto" onclick={show} disabled={busy}>
	{#if onchoose}<Icon.Assign data-icon="inline-start" class="size-5" aria-hidden="true" />{:else}<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" />{/if}
	{label}
</Button>

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{title}</Dialog.Title>
			<Dialog.Description class="text-base">Choose something on the bench, or search for any repair, project or tool.</Dialog.Description>
		</Dialog.Header>
		<div class="relative">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<label for="entry-target-search" class="sr-only">Search repairs, projects and tools</label>
			<Input id="entry-target-search" type="search" bind:value={q} oninput={typed} placeholder="Search: Grundig, weather station, Fluke…" autocomplete="off" class="h-11 pl-10 text-base" />
		</div>
		<div class="flex flex-wrap gap-1.5" role="group" aria-label="What kind">
			{#each chips as c (c.label)}
				{@const n = c.n?.()}
				<button
					type="button"
					class="inline-flex h-9 items-center gap-1.5 rounded-full border px-3 text-sm font-medium {kind === c.kind ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}"
					aria-pressed={kind === c.kind}
					onclick={() => pick(c.kind)}
				>
					<c.icon class="size-4" aria-hidden="true" />{c.label}{#if n}<span class="tabular-nums opacity-70">{n}</span>{/if}
				</button>
			{/each}
		</div>
		<div class="min-h-40 flex-1 overflow-y-auto rounded-lg border" aria-busy={loading}>
			{#if q.trim()}
				{#if failed}
					<p class="text-destructive p-4 text-base">{failed}</p>
				{:else if !found.length && !loading}
					<p class="text-muted-foreground p-4 text-base">Nothing matches.</p>
				{:else}
					<ul class="divide-y">{#each found as it (it.kind + it.id)}{@render row(it)}{/each}</ul>
				{/if}
			{:else if kind === 'tool'}
				{#if failed}
					<p class="text-destructive p-4 text-base">{failed}</p>
				{:else if recentTools === null}
					<p class="text-muted-foreground p-4 text-base">Loading…</p>
				{:else if recentTools.length}
					<p class="text-muted-foreground border-b px-3 py-2 text-sm font-medium">Recent tools</p>
					<ul class="divide-y">{#each recentTools as it (it.id)}{@render row(it)}{/each}</ul>
				{:else}
					<p class="text-muted-foreground p-4 text-base">No tools yet.</p>
				{/if}
			{:else if groups.length}
				{#each groups as g (g.kind)}
					<p class="text-muted-foreground bg-muted/40 border-b px-3 py-2 text-sm font-medium">{g.title}</p>
					<ul class="divide-y border-b last:border-b-0">{#each g.items as it (it.id)}{@render row(it)}{/each}</ul>
				{/each}
			{:else}
				<p class="text-muted-foreground p-4 text-base">Nothing on the bench{kind === 'device' ? ' to repair' : kind === 'project' ? ' to build' : ''}. Search to find {kind === 'device' ? 'a repair' : kind === 'project' ? 'a project' : 'something'}.</p>
			{/if}
		</div>
		<Dialog.Footer>
			<Button type="button" variant="outline" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Close
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
