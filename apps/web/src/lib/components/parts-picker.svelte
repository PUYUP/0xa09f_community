<!--
  "Select parts" in a logbook entry: the button and its dialog, a search box
  (results as you type) over the workshop's parts with their stock. For a
  repair or project, the parts its list still needs come first ("Needed for
  this repair"), each added with how many are still to go in one tap. What is
  picked is shown and sent by <UsedParts> or <PickedParts> (same `picked`). Using more than
  the stock says is allowed (someone forgot to add them). Needs JavaScript
  (without it, use parts from the part's page).
-->
<script lang="ts">
	import { page } from '$app/state';
	import { fieldOf, worksOnBoth } from '#lib/fields.js';
	import * as Icon from '#lib/icons.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { pickedPart, type NeededPart, type PickedPart } from '#lib/picked-parts.js';
	import { quantityText, round3 } from '#lib/units.js';
	import { examples } from '#lib/examples.js';

	type Found = { id: number; name: string; quantity: number; unit: string; part_number: string; location: string };

	let {
		slug,
		picked = $bindable([]),
		buttonId = 'parts-select',
		buttonClass = 'h-11 w-full text-base',
		needed = [],
		job = '',
		purpose = 'used',
		buttonLabel = '',
		neededLabel = '',
		max = 20,
		field = ''
	}: {
		slug: string;
		picked: PickedPart[];
		buttonId?: string;
		/** the Select parts button (full width by default) */
		buttonClass?: string;
		/** the job's list of parts (a repair's parts needed, a project's BOM): those still to go in come first */
		needed?: NeededPart[];
		/** "repair" or "project", for the heading of those */
		job?: string;
		/** what the parts are for: used now (taken from stock), needed (to get) or bought (a receipt) */
		purpose?: 'used' | 'needed' | 'bought';
		/** the heading of those needed (default: Needed for this repair) */
		neededLabel?: string;
		/** how many different parts can be picked */
		max?: number;
		/** the button's text (default: Select parts / Select more) */
		buttonLabel?: string;
		/** what the parts are for: only those of this field, or for both ('' all) */
		field?: string;
	} = $props();

	const eg = examples();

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
			const res = await fetch(`/w/${slug}/inventory/parts?q=${encodeURIComponent(q.trim())}${field ? `&field=${field}` : ''}`);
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

	// How many of a part are picked, on all its lines.
	const countOf = (id: number) => round3(picked.reduce((n, p) => (p.id === id ? n + (Number(p.qty) || 0) : n), 0));
	// Still to go in, matching the search; the other parts below them (each part once).
	const perPart = $derived.by(() => {
		// A part needed for two jobs is on the list twice: here once, for both.
		const all = new Map<number, NeededPart>();
		for (const l of needed) {
			const p = all.get(l.part_id);
			all.set(l.part_id, p ? { ...p, needed: round3(p.needed + l.needed), used: round3(p.used + l.used), note: [p.note, l.note].filter(Boolean).join(', ') } : l);
		}
		return [...all.values()];
	});
	const toGo = $derived(
		perPart.filter((l) => l.needed > l.used && (!q.trim() || l.part_name.toLowerCase().includes(q.trim().toLowerCase())))
	);
	const others = $derived(found.filter((f) => !toGo.some((l) => l.part_id === f.id)));

	const toGoOf = (l: NeededPart) => round3(l.needed - l.used);
	function addNeeded(l: NeededPart) {
		const go = toGoOf(l);
		const p = picked.find((x) => x.id === l.part_id);
		if (p) p.qty = round3(p.qty + Math.max(0, go - countOf(l.part_id)));
		// Where it goes was said when it was listed as needed.
		else if (picked.length < max) picked.push(pickedPart({ id: l.part_id, name: l.part_name, stock: l.stock, unit: l.unit, qty: go, ...(purpose === 'used' ? { place: l.note ?? '' } : {}) }));
	}

	function add(f: Found) {
		const p = picked.find((x) => x.id === f.id);
		if (p) p.qty = Math.min(10000, round3((Number(p.qty) || 0) + 1));
		else if (picked.length < max) picked.push(pickedPart({ id: f.id, name: f.name, part_number: f.part_number, stock: f.quantity, unit: f.unit }));
	}


	// Nothing called that yet: add it to the workshop's parts (none in stock) and pick it.
	const term = $derived(q.trim());
	const canCreate = $derived(!!term && !found.some((f) => f.name.toLowerCase() === term.toLowerCase()));
	let creating = $state(false);
	// In a workshop that does both, a new part says what it is for (an entry's is for that item's field).
	const ask = $derived(!field && worksOnBoth(page.data.workshop?.fields));
	async function createPart(mark = field) {
		if (creating) return;
		creating = true;
		failed = '';
		try {
			// The search first (it may still be on its way): no second part of the same name.
			clearTimeout(timer);
			await search();
			const same = found.find((f) => f.name.toLowerCase() === term.toLowerCase());
			if (same) {
				add(same);
				return;
			}
			const res = await fetch(`/w/${slug}/inventory/parts`, { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ name: term, field: mark }) });
			const data = (await res.json()) as Found & { message?: string };
			if (!res.ok) throw new Error(data.message ?? 'The part could not be added.');
			add(data);
			q = '';
			search();
		} catch (e) {
			failed = e instanceof Error ? e.message : String(e);
		} finally {
			creating = false;
		}
	}

	const stockText = (n: number, unit: string) => (n === 0 ? 'Out of stock' : `${quantityText(n, unit)} in stock${n < 0 ? ' (recount)' : ''}`);
	const different = $derived(new Set(picked.filter((p) => p.id).map((p) => p.id)).size);
</script>

<Button id={buttonId} type="button" variant="outline" class={buttonClass} onclick={openDialog} disabled={picked.length >= max}>
	<Icon.Part data-icon="inline-start" class="size-4" aria-hidden="true" /> {buttonLabel || (picked.length ? 'Select more' : 'Select parts')}
</Button>

<Dialog.Root bind:open>
	<Dialog.Content showCloseButton={false} class="flex max-h-[85svh] flex-col gap-3 p-4 sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="text-xl">{purpose === 'needed' ? 'Parts needed' : 'Select parts'}</Dialog.Title>
			<Dialog.Description class="text-base">{purpose === 'needed' ? 'Find the parts it needs, or add one the workshop does not have yet. You set how many and where they go in the entry.' : purpose === 'bought' ? 'Find the parts you bought, or add one the workshop does not have yet. You set how many and the price on the receipt.' : 'Find the parts you used and add them. You set how many, and where they went, in the entry.'}</Dialog.Description>
		</Dialog.Header>
		<div class="relative">
			<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
			<label for={`${buttonId}-search`} class="sr-only">Search parts</label>
			<Input id={`${buttonId}-search`} type="search" bind:value={q} oninput={typed} onkeydown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (canCreate && !ask) createPart(); } }} placeholder={purpose !== 'used' ? `Search or name a new part: ${eg.is.newPart}…` : `Name, number or place: ${eg.is.findPart}…`} autocomplete="off" class="h-11 pl-10 text-base" />
		</div>
		<div class="min-h-40 flex-1 overflow-y-auto rounded-lg border" aria-busy={loading}>
			<!-- A part the workshop does not have: as soon as its name is typed (Enter adds it too); the matches below guard against a second one. -->
			{#if canCreate && ask}
				<div class="space-y-2 border-b p-3">
					<p class="text-base font-medium break-words">{creating ? 'Adding…' : `Add “${term}” as a new part for`}</p>
					<div class="flex flex-wrap gap-2">
						{#each ['electronics', 'vehicle', 'both'] as f (f)}
							{@const m = fieldOf(f)}
							<Button type="button" variant="outline" class="h-10 text-base" disabled={creating || picked.length >= max} onclick={() => createPart(f)}><m.icon data-icon="inline-start" class="size-4" aria-hidden="true" /> {m.label}</Button>
						{/each}
					</div>
				</div>
			{:else if canCreate}
				<button type="button" class="hover:bg-muted flex w-full items-center gap-3 border-b p-3 text-left disabled:opacity-50" disabled={creating || picked.length >= max} onclick={() => createPart()}>
					<span class="bg-primary/10 text-primary grid size-9 shrink-0 place-items-center rounded-full"><Icon.Create class="size-5" aria-hidden="true" /></span>
					<span class="min-w-0">
						<span class="block text-base font-medium break-words">{creating ? 'Adding…' : `Add “${term}” as a new part`}</span>
						<span class="text-muted-foreground block text-sm">None in stock yet. Press Enter to add it.</span>
					</span>
				</button>
			{/if}
			{#if toGo.length}
				<p class="text-muted-foreground bg-muted/40 border-b px-3 py-2 text-sm font-medium">{neededLabel || `Needed for this ${job || 'job'}`} <span class="font-normal">{toGo.length}</span></p>
				<ul class="divide-y border-b">
					{#each toGo as l (l.part_id)}
						{@const n = countOf(l.part_id)}
						{@const go = toGoOf(l)}
						<li class="flex items-center justify-between gap-3 p-3">
							<span class="min-w-0">
								<span class="block text-base break-words">{l.part_name}</span>
								<span class="text-muted-foreground block text-sm"><span class="text-foreground font-medium">{quantityText(go, l.unit)} {purpose === 'bought' ? 'to buy' : 'to go'}</span> · <span class={l.stock < go && purpose !== 'bought' ? 'text-destructive' : ''}>{stockText(l.stock, l.unit)}</span></span>
							</span>
							<Button type="button" variant={n >= go ? 'secondary' : 'outline'} class="h-10 shrink-0 text-base" onclick={() => addNeeded(l)} disabled={!n && picked.length >= max}>
								<Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" />
								{n ? `Added ${quantityText(n, l.unit)}` : `Add ${quantityText(go, l.unit)}`}
							</Button>
						</li>
					{/each}
				</ul>
				{#if others.length}<p class="text-muted-foreground bg-muted/40 border-b px-3 py-2 text-sm font-medium">{q.trim() ? 'Other parts' : 'All parts'}</p>{/if}
			{/if}
			{#if failed}
				<p class="text-destructive p-4 text-base">{failed}</p>
			{:else if !others.length && !loading}
				{#if !toGo.length}<p class="text-muted-foreground p-4 text-base">{q.trim() ? 'No parts match.' : 'This workshop has no parts yet. Type a name to add one.'}</p>{/if}
			{:else}
				<ul class="divide-y">
					{#each others as f (f.id)}
						{@const n = countOf(f.id)}
						<li class="flex items-center justify-between gap-3 p-3">
							<span class="min-w-0">
								<span class="block text-base break-words">{f.name}{#if f.part_number}{' '}<span class="text-muted-foreground font-mono text-sm">{f.part_number}</span>{/if}</span>
								<span class="text-muted-foreground block text-sm"><span class={f.quantity <= 0 ? 'text-destructive' : ''}>{stockText(f.quantity, f.unit)}</span>{#if f.location}{' · '}{f.location}{/if}</span>
							</span>
							<Button type="button" variant={n ? 'secondary' : 'outline'} class="h-10 shrink-0 text-base" onclick={() => add(f)} disabled={!n && picked.length >= max}>
								<Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" />
								{n ? `Added ${quantityText(n, f.unit)}` : 'Add'}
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
				<Icon.Accept data-icon="inline-start" class="size-5" aria-hidden="true" /> Done{#if different}{' '}({different} {different === 1 ? 'part' : 'parts'}){/if}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
