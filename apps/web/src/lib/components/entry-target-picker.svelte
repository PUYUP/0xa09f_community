<!--
  "New entry" on the workshop's Logbook: a dialog to choose what the entry is
  about. The devices on the bench (not done, latest worked on first) come
  first, one tap each; a search finds any device or tool. Choosing goes to
  ?for=<id>, where the entry form opens for it.
-->
<script lang="ts">
	import { goto } from '$app/navigation';
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { kindOf, statusLabel } from '#lib/assets.js';

	type Item = { id: number; name: string; kind: string; status?: string; cover_thumb_url?: string | null };
	let { slug, bench, label = 'New entry' }: { slug: string; bench: Item[]; label?: string } = $props();

	let open = $state(false);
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
				const res = await fetch(`/workshops/${slug}/inventory/${what}?q=${encodeURIComponent(term)}`);
				const data = (await res.json()) as Record<string, { id: number; name: string; status?: string; kind?: string }[]> & { message?: string };
				if (!res.ok) throw new Error((data.message as unknown as string) ?? 'That did not load.');
				return (data[what] ?? []).map((x) => ({ ...x, kind: x.kind ?? kind })); // devices come with projects
			};
			const [devices, tools] = await Promise.all([get('devices', 'device'), get('tools', 'tool')]);
			if (mine === latest) found = [...devices, ...tools];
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
	function choose(id: number) {
		open = false;
		goto(`/workshops/${slug}/logbook?for=${id}`); // the form opens at the top
	}
</script>

{#snippet row(it: Item)}
	{@const k = kindOf(it.kind)}
	<li>
		<button type="button" class="hover:bg-muted flex w-full items-center gap-3 p-3 text-left" onclick={() => choose(it.id)}>
			<span class="bg-muted text-muted-foreground flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md border">
				{#if it.cover_thumb_url}<img src={it.cover_thumb_url} alt="" class="size-full object-cover" />{:else}<k.icon class="size-5" aria-hidden="true" />{/if}
			</span>
			<span class="min-w-0 flex-1">
				<span class="block text-base break-words">{it.name}</span>
				<span class="text-muted-foreground block text-sm">{k.label}{#if it.status}{' '}· {statusLabel(it.status)}{/if}</span>
			</span>
			<Icon.Next class="text-muted-foreground size-5 shrink-0" aria-hidden="true" />
		</button>
	</li>
{/snippet}

<Button type="button" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = true)}>
	<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {label}
</Button>

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">What is the entry about?</Dialog.Title>
			<Dialog.Description class="text-base">Choose something on the bench, or search for any device, project or tool.</Dialog.Description>
		</Dialog.Header>
		<div class="relative">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<label for="entry-target-search" class="sr-only">Search devices and tools</label>
			<Input id="entry-target-search" type="search" bind:value={q} oninput={typed} placeholder="Search: Grundig, weather station, Fluke…" autocomplete="off" class="h-11 pl-10 text-base" />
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
			{:else if bench.length}
				<p class="text-muted-foreground border-b px-3 py-2 text-sm font-medium">On the bench</p>
				<ul class="divide-y">{#each bench as it (it.id)}{@render row(it)}{/each}</ul>
			{:else}
				<p class="text-muted-foreground p-4 text-base">Nothing on the bench. Search for a device or tool.</p>
			{/if}
		</div>
		<Dialog.Footer>
			<Button type="button" variant="outline" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}>
				<Icon.Cancel data-icon="inline-start" class="size-5" aria-hidden="true" /> Close
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
