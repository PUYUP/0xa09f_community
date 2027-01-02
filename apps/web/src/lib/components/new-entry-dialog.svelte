<!--
  "New entry" from anywhere: the header's button, the bottom bar's on phones
  (openNewEntry), or N. One dialog:
  - Quick log: write and take photos at once, choose the item later (it
    waits on the workshop's Unfinished logs);
  - one's drafts first (working notes, an entry half written, quick logs), to continue;
  - the workshop (remembered; no choice when there is one);
  - its repairs and projects still going, what one wrote about lately, and
    a search for any repair, project or tool.
  Choosing goes to the item's logbook with the form ready (?write=1: in view,
  the cursor in the text). "Note" on a row adds a timed line to its draft
  first, then goes there the same way. Without a connection: a quick log
  that waits on this device (/offline).
-->
<script lang="ts">
	import { plainText } from '#lib/richtext.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { onMount } from 'svelte';
	import { NEW_ENTRY_EVENT } from '#lib/new-entry.js';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { itemHref, jobLabel, kindOf, statusLabel } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { MyWrite, WriteItem } from '#lib/server/api.js';

	let open = $state(false);
	let data = $state<MyWrite | null>(null);
	let loading = $state(false);
	let failed = $state('');
	const LAST = 'a09f:write:workshop';

	async function load(workshop = localStorage.getItem(LAST) ?? '') {
		loading = true;
		failed = '';
		try {
			const res = await fetch(`/me/write${workshop ? `?workshop=${encodeURIComponent(workshop)}` : ''}`);
			const d = (await res.json()) as MyWrite & { message?: string };
			if (!res.ok) throw new Error(d.message ?? 'That did not load.');
			data = d;
			if (d.workshop) localStorage.setItem(LAST, d.workshop);
		} catch (e) {
			failed = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}
	function show() {
		q = '';
		found = [];
		noteFor = null;
		open = true;
		load();
	}

	// N opens it (not while typing somewhere).
	onMount(() => {
		const onKey = (e: KeyboardEvent) => {
			if (e.key !== 'n' && e.key !== 'N') return;
			if (e.metaKey || e.ctrlKey || e.altKey || open) return;
			const t = e.target as HTMLElement | null;
			if (t && (t.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(t.tagName))) return;
			e.preventDefault();
			show();
		};
		window.addEventListener('keydown', onKey);
		window.addEventListener(NEW_ENTRY_EVENT, show);
		return () => {
			window.removeEventListener('keydown', onKey);
			window.removeEventListener(NEW_ENTRY_EVENT, show);
		};
	});

	// A search across the workshop (repairs, projects, tools).
	let q = $state('');
	let found = $state<WriteItem[]>([]);
	let searching = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let latest = 0;
	async function search() {
		const term = q.trim();
		if (!term || !data?.workshop) {
			found = [];
			return;
		}
		const mine = ++latest;
		searching = true;
		try {
			const get = async (what: 'devices' | 'tools', kind: string) => {
				const res = await fetch(`/w/${data!.workshop}/inventory/${what}?q=${encodeURIComponent(term)}`);
				const d = (await res.json()) as Record<string, WriteItem[]>;
				return res.ok ? (d[what] ?? []).map((x) => ({ ...x, kind: x.kind ?? kind })) : [];
			};
			const [devices, tools] = await Promise.all([get('devices', 'device'), get('tools', 'tool')]);
			if (mine === latest) found = [...devices, ...tools];
		} finally {
			if (mine === latest) searching = false;
		}
	}
	function typed() {
		clearTimeout(timer);
		timer = setTimeout(search, 250);
	}

	// The quick note's field takes the cursor as it appears (autofocus does not, once the page is loaded).
	const focusNow = (el: HTMLInputElement) => {
		requestAnimationFrame(() => el.focus());
	};

	// Going on to an item: the dialog does not give the cursor back to its
	// button as it closes (the Notes field there takes it).
	let leaving = false;
	const write = (slug: string, it: { id: number; kind: string }) => {
		leaving = true;
		open = false;
		goto(`${itemHref(slug, it.kind, it.id)}?write=1#log-entry-form`);
	};

	// A quick log in the workshop chosen: started, then its page.
	let starting = $state(false);
	async function quickLog() {
		if (!data?.workshop) return;
		starting = true;
		try {
			const res = await fetch(`/w/${data.workshop}/unfinished`, { method: 'POST', headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' }, body: '{}' });
			const d = (await res.json().catch(() => ({}))) as { id?: number; message?: string };
			if (!res.ok || !d.id) throw new Error(d.message ?? 'It did not start. Please try again.');
			leaving = true;
			open = false;
			goto(`/w/${data.workshop}/unfinished/${d.id}`);
		} catch (e) {
			toast.error(e instanceof Error ? e.message : String(e));
		} finally {
			starting = false;
		}
	}
	const continueDraft = (d: MyWrite['drafts'][number]) => {
		if (d.item) return write(d.workshop.slug, d.item);
		leaving = true;
		open = false;
		goto(`/w/${d.workshop.slug}/unfinished/${d.id}`);
	};

	// A quick working note on one item, here.
	let noteFor = $state<number | null>(null);
	let noteText = $state('');
	let noting = $state(false);
	async function addNote(it: WriteItem) {
		if (!noteText.trim() || !data) return;
		noting = true;
		try {
			const res = await fetch(`${itemHref(data.workshop, it.kind, it.id)}/note`, {
				method: 'POST',
				headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
				body: JSON.stringify({ body: `${new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })} ${noteText.trim()}` })
			});
			const d = (await res.json().catch(() => ({}))) as { message?: string };
			if (!res.ok) throw new Error(d.message ?? 'The note was not saved.');
			toast.success(`Added to your notes on ${it.name}.`);
			noteText = '';
			noteFor = null;
			write(data.workshop, it); // on to its Notes, the line already there
		} catch (e) {
			toast.error(e instanceof Error ? e.message : String(e));
		} finally {
			noting = false;
		}
	}

	const recent = $derived(data ? data.recent.filter((r) => !data!.bench.some((b) => b.id === r.id)) : []);
	const groups = $derived(
		q.trim()
			? [{ title: searching ? 'Searching…' : found.length ? 'Found' : 'Nothing matches', items: found }]
			: [
					{ title: 'On the bench', items: data?.bench ?? [] },
					{ title: 'You wrote about lately', items: recent }
				].filter((g) => g.items.length)
	);
</script>

{#snippet row(it: WriteItem)}
	{@const k = kindOf(it.kind, it.vehicle_type)}
	<li>
		<div class="flex items-center gap-1 pr-2">
			<button type="button" class="hover:bg-muted flex min-w-0 flex-1 items-center gap-3 p-3 text-left" onclick={() => write(data!.workshop, it)}>
				<span class="bg-muted text-muted-foreground flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md border">
					{#if it.cover_thumb_url}<img src={smallUrl(it.cover_thumb_url)} alt="" class="size-full object-cover" />{:else}<k.icon class="size-5" aria-hidden="true" />{/if}
				</span>
				<span class="min-w-0 flex-1">
					<span class="block truncate text-base">{it.name}</span>
					<span class="text-muted-foreground block text-sm">{jobLabel(it.kind)}{#if it.status}{' '}· {statusLabel(it.status)}{/if}</span>
				</span>
			</button>
			<Button type="button" variant="ghost" size="sm" class="h-9 shrink-0 px-2 text-sm" aria-expanded={noteFor === it.id} aria-label={`Quick note on ${it.name}`} onclick={() => { noteFor = noteFor === it.id ? null : it.id; noteText = ''; }}>
				<Icon.Logbook data-icon="inline-start" class="size-4" aria-hidden="true" /> Note
			</Button>
		</div>
		{#if noteFor === it.id}
			<form class="flex gap-2 px-3 pb-3" onsubmit={(e) => { e.preventDefault(); addNote(it); }} data-no-busy>
				<label for={`quick-note-${it.id}`} class="sr-only">A working note on {it.name}</label>
				<input id={`quick-note-${it.id}`} bind:value={noteText} maxlength="2000" use:focusNow placeholder="A line for your notes on it" class="border-input bg-background h-10 min-w-0 flex-1 rounded-md border px-3 text-base" />
				<Button type="submit" class="h-10 shrink-0" disabled={noting || !noteText.trim()}><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Add</Button>
			</form>
		{/if}
	</li>
{/snippet}

<!-- An outlined (+) in the header, drawn like the Messages and bell icons beside
     it: the name is in its label and tooltip. On phones it is in the bottom bar. -->
<button
	type="button"
	class="hover:bg-muted hidden size-11 items-center justify-center rounded-lg md:inline-flex"
	onclick={show}
	aria-keyshortcuts="N"
	aria-label="New entry"
	title="New entry (N)"
>
	<Icon.NewEntry class="size-6" aria-hidden="true" />
</button>

<Dialog.Root bind:open>
	<Dialog.Content
		showCloseButton={false}
		class="flex max-h-[88svh] w-[calc(100vw-2rem)] max-w-[calc(100vw-2rem)] flex-col gap-3 overflow-x-hidden p-4 sm:w-full sm:max-w-lg"
		onCloseAutoFocus={(e) => {
			if (leaving) e.preventDefault();
			leaving = false;
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-xl">New entry</Dialog.Title>
			<Dialog.Description class="text-base">Share photos, start a quick log, continue a draft, or choose what to write about.</Dialog.Description>
		</Dialog.Header>

		<div class="min-h-40 min-w-0 flex-1 space-y-3 overflow-x-hidden overflow-y-auto" aria-busy={loading}>
			<!-- Photos only: no item needed (on one's profile, or in a workshop). -->
			<a href="/p/new" onclick={() => (open = false)} class="hover:bg-muted flex items-center gap-3 rounded-lg border p-3 no-underline">
				<span class="bg-primary/10 text-primary grid size-10 shrink-0 place-items-center rounded-full"><Icon.AddPhotos class="size-5" aria-hidden="true" /></span>
				<span class="min-w-0 flex-1">
					<span class="text-foreground block text-base font-medium">Share photos</span>
					<span class="text-muted-foreground block text-sm">Your bench, a find, a build: on your profile or in a workshop.</span>
				</span>
				<Icon.Continue class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
			</a>
			{#if failed}
				<p class="text-destructive text-base">{navigator.onLine ? failed : 'No connection.'}</p>
				<!-- Without a connection: a page this device keeps, where a quick log waits until there is one. -->
				<Button href="/offline" data-sveltekit-reload variant="outline" class="h-11 w-full text-base"><Icon.QuickLog data-icon="inline-start" class="size-5" aria-hidden="true" /> Write it down for later</Button>
			{:else if !data}
				<p class="text-muted-foreground p-2 text-base">Loading…</p>
			{:else if !data.workshops.length}
				<div class="space-y-3 rounded-lg border border-dashed p-6 text-center">
					<p class="text-base">You write logbook entries in a workshop. Start one, for your own bench or with friends.</p>
					<Button href="/workshops/new" class="h-11 text-base" onclick={() => (open = false)}><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Create a workshop</Button>
				</div>
			{:else}
				<!-- The workshop first (a quick log and the items below are its). -->
				{#if data.workshops.length > 1}
					<div class="space-y-1.5">
						<label for="new-entry-workshop" class="text-muted-foreground block text-sm font-medium">Workshop</label>
						<select id="new-entry-workshop" class="border-input bg-background h-10 w-full min-w-0 rounded-md border px-2 text-base" value={data.workshop} onchange={(e) => { q = ''; found = []; load(e.currentTarget.value); }}>
							{#each data.workshops as w (w.slug)}<option value={w.slug}>{w.name}</option>{/each}
						</select>
					</div>
				{/if}
				<!-- Write first, choose the repair or project later. -->
				<button type="button" onclick={quickLog} disabled={starting} class="hover:bg-muted flex w-full items-center gap-3 rounded-lg border p-3 text-left">
					<span class="bg-primary/10 text-primary grid size-10 shrink-0 place-items-center rounded-full"><Icon.QuickLog class="size-5" aria-hidden="true" /></span>
					<span class="min-w-0 flex-1">
						<span class="text-foreground block text-base font-medium">{starting ? 'Starting…' : 'Quick log'}</span>
						<span class="text-muted-foreground block text-sm">Write and take photos now, choose the repair or project later.</span>
					</span>
					<Icon.Continue class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
				</button>
				{#if data.drafts.length}
					<section class="space-y-1.5" aria-labelledby="drafts-title">
						<h3 id="drafts-title" class="text-muted-foreground text-sm font-medium">Continue a draft</h3>
						<ul class="divide-y overflow-hidden rounded-lg border border-green-600/40">
							{#each data.drafts as d (d.id)}
								<li class="min-w-0">
									<button type="button" class="hover:bg-muted flex w-full min-w-0 items-start gap-3 p-3 text-left" onclick={() => continueDraft(d)}>
										<span class="mt-1.5 size-2.5 shrink-0 rounded-full bg-green-600" aria-hidden="true"></span>
										<span class="min-w-0 flex-1">
											<span class="block truncate text-base font-medium">{d.item?.name ?? 'Quick log, not assigned yet'}</span>
											<span class="text-muted-foreground block truncate text-sm">{d.workshop.name} · {d.notes ? `${d.notes} ${d.notes === 1 ? 'photo' : 'photos'} · ` : ''}<time datetime={d.updated_at}>{timeAgo(d.updated_at)}</time></span>
											{#if d.body || d.last_note}<span class="text-muted-foreground line-clamp-1 block break-all text-sm">“{plainText(d.body || d.last_note || '')}”</span>{/if}
										</span>
										<span class="text-primary shrink-0 pt-1 text-sm font-medium">Continue</span>
									</button>
								</li>
							{/each}
						</ul>
					</section>
				{/if}

				<section class="space-y-2" aria-labelledby="new-title">
					<h3 id="new-title" class="text-muted-foreground text-sm font-medium">Or choose what it is about</h3>
					<div class="relative">
						<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
						<label for="new-entry-search" class="sr-only">Search repairs, projects and tools</label>
						<Input id="new-entry-search" type="search" bind:value={q} oninput={typed} placeholder="Search: Grundig, weather station, Fluke…" autocomplete="off" class="h-11 pl-10 text-base" />
					</div>
					{#if groups.length}
						<div class="min-w-0 overflow-hidden rounded-lg border">
							{#each groups as g (g.title)}
								<p class="text-muted-foreground bg-muted/40 border-b px-3 py-2 text-sm font-medium">{g.title}</p>
								<ul class="divide-y border-b last:border-b-0">{#each g.items as it (it.kind + it.id)}{@render row(it)}{/each}</ul>
							{/each}
						</div>
					{:else}
						<p class="text-muted-foreground rounded-lg border border-dashed p-4 text-base">Nothing on the bench. Search for any repair, project or tool.</p>
					{/if}
				</section>
			{/if}
		</div>

		<Dialog.Footer>
			<Button type="button" variant="outline" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Close
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
