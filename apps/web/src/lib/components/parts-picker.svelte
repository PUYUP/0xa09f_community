<!--
  "Select parts" in a logbook entry: the button and its dialog, a search box
  (results as you type) over the workshop's parts with their stock. What is
  picked is shown and sent by <PickedParts> (same `picked`). Using more than
  the stock says is allowed (someone forgot to add them). Needs JavaScript
  (without it, use parts from the part's page).
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';

	export type PickedPart = { id: number; name: string; stock: number; qty: number };
	type Found = { id: number; name: string; quantity: number };

	let { slug, picked = $bindable([]), buttonId = 'parts-select' }: { slug: string; picked: PickedPart[]; buttonId?: string } = $props();

	let open = $state(false);
	let q = $state('');
	let found = $state<Found[]>([]);
	let total = $state(0);
	let loading = $state(false);
	let failed = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let latest = 0;

	async function search() {
		const mine = ++latest;
		loading = true;
		failed = '';
		try {
			const res = await fetch(`/workshops/${slug}/inventory/parts?q=${encodeURIComponent(q.trim())}`);
			const data = (await res.json()) as { parts?: Found[]; total?: number; message?: string };
			if (mine !== latest) return; // a newer search is on its way
			if (!res.ok) throw new Error(data.message ?? 'The parts could not be loaded.');
			found = data.parts ?? [];
			total = data.total ?? 0;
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

	function openDialog() {
		open = true;
		search();
	}

	const countOf = (id: number) => picked.find((p) => p.id === id)?.qty ?? 0;

	function add(f: Found) {
		const p = picked.find((x) => x.id === f.id);
		if (p) p.qty = Math.min(10000, p.qty + 1);
		else if (picked.length < 20) picked.push({ id: f.id, name: f.name, stock: f.quantity, qty: 1 });
	}


	const stockText = (n: number) => (n > 0 ? `${n} in stock` : n === 0 ? 'Out of stock' : `${n} in stock (recount)`);
</script>

<Button id={buttonId} type="button" variant="outline" class="h-11 w-full text-base" onclick={openDialog} disabled={picked.length >= 20}>
	<Icon.Part data-icon="inline-start" class="size-5" aria-hidden="true" /> {picked.length ? 'Select more' : 'Select parts'}
</Button>

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">Select parts</Dialog.Title>
			<Dialog.Description class="text-base">Find the parts you used and add them. You set how many in the entry.</Dialog.Description>
		</Dialog.Header>
		<div class="relative">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<label for={`${buttonId}-search`} class="sr-only">Search parts</label>
			<Input id={`${buttonId}-search`} type="search" bind:value={q} oninput={typed} placeholder="Search parts: ECC83, 100µF…" autocomplete="off" class="h-11 pl-10 text-base" />
		</div>
		<div class="min-h-40 flex-1 overflow-y-auto rounded-lg border" aria-busy={loading}>
			{#if failed}
				<p class="text-destructive p-4 text-base">{failed}</p>
			{:else if !found.length && !loading}
				<p class="text-muted-foreground p-4 text-base">{q.trim() ? 'No parts match.' : 'This workshop has no parts yet.'}</p>
			{:else}
				<ul class="divide-y">
					{#each found as f (f.id)}
						{@const n = countOf(f.id)}
						<li class="flex items-center justify-between gap-3 p-3">
							<span class="min-w-0">
								<span class="block text-base break-words">{f.name}</span>
								<span class="block text-sm {f.quantity <= 0 ? 'text-destructive' : 'text-muted-foreground'}">{stockText(f.quantity)}</span>
							</span>
							<Button type="button" variant={n ? 'secondary' : 'outline'} class="h-10 shrink-0 text-base" onclick={() => add(f)} disabled={!n && picked.length >= 20}>
								<Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" />
								{n ? `Added ${n}` : 'Add'}
							</Button>
						</li>
					{/each}
				</ul>
				{#if total > found.length}
					<p class="text-muted-foreground border-t p-3 text-sm">Showing {found.length} of {total}. Search to find the others.</p>
				{/if}
			{/if}
		</div>
		<Dialog.Footer>
			<Button type="button" class="h-11 w-full text-base sm:w-auto" onclick={() => (open = false)}>
				<Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" /> Done{#if picked.length}{' '}({picked.length} {picked.length === 1 ? 'part' : 'parts'}){/if}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
