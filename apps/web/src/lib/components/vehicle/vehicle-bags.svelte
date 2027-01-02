<!--
  The Bags tab of a vehicle (the workshop's people only): what came off it, in
  numbered bags, and how much of that is back on or explained. Found by any
  word on it, and by what became of it. Several are ticked to be refitted,
  moved to another shelf, sent out or labeled in one go.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import BagAsk from '#lib/components/vehicle/bag-ask.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import * as Icon from '#lib/icons.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { BAG_STATES, bagStateOf, boltsText, markOf, verdictLabel, whereOn, type Bag } from '#lib/vehicle/bags.js';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, bags, self, form }: { asset: Asset; bags: Bag[]; /** the item's address */ self: string; form: Record<string, unknown> | null } = $props();

	const off = $derived(bags.filter((b) => b.state === 'off').length);
	const done = $derived(bags.length - off);
	const percent = $derived(bags.length ? Math.round((done / bags.length) * 100) : 0);
	const places = $derived([...new Set(bags.map((b) => b.stored_at).filter((p): p is string => !!p))].sort());

	// What is shown: while something is off, that.
	let q = $state('');
	let chosenState = $state<string | null>(null);
	const show = $derived(chosenState ?? (off ? 'off' : ''));
	const words = $derived(q.toLowerCase().split(/\s+/).filter(Boolean));
	const textOf = (b: Bag) => [b.number, b.name, whereOn(b), b.fasteners, b.stored_at, verdictLabel(b.verdict), b.note, b.job?.name, b.state_why, b.out?.shop, markOf(b.mark)?.label].join(' ').toLowerCase();
	const found = $derived(bags.filter((b) => (!show || b.state === show) && (!words.length || words.every((w) => textOf(b).includes(w)))));
	const STEP = 60;
	let shown = $state(STEP);
	$effect(() => {
		void [q, show];
		shown = STEP;
	});

	// Ticked: kept while the filter changes, gone when the bag is.
	let ticked = $state<number[]>([]);
	const ids = $derived(ticked.filter((id) => bags.some((b) => b.id === id)));
	const picked = $derived(bags.filter((b) => ids.includes(b.id)));
	const anyOut = $derived(picked.some((b) => b.out));
	let ask = $state<'left_off' | 'move' | null>(null);
	const error = $derived(String(form?.bagError ?? ''));
	const chip = (on: boolean) => `inline-flex h-9 items-center gap-1.5 rounded-full border px-3 text-sm font-medium ${on ? 'bg-primary text-primary-foreground border-primary' : 'hover:bg-muted'}`;
	const count = (state: string) => bags.filter((b) => b.state === state).length;
	const some = $derived(ids.length ? `?bags=${ids.join(',')}` : '');
</script>

<section class="space-y-3" aria-labelledby="bags-title">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="min-w-0 space-y-1">
			<h3 id="bags-title" class="flex items-baseline gap-2 text-lg font-semibold">Bags <span class="text-muted-foreground text-base font-normal">{bags.length}</span></h3>
			<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Private class="size-4 shrink-0" aria-hidden="true" />What came off, and where it is. Only people in this workshop see this.</p>
		</div>
		{#if a.can_edit}
			<div class="flex w-full gap-2 sm:w-auto">
				<Button href={`${self}/bags/labels`} variant="outline" class="h-11 flex-1 text-base sm:flex-none"><Icon.Label data-icon="inline-start" class="size-5" aria-hidden="true" /> Labels</Button>
				<Button href={`${self}/bags/new`} class="h-11 flex-1 text-base sm:flex-none"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add a bag</Button>
			</div>
		{/if}
	</div>

	{#if bags.length}
		<div class="space-y-1.5 rounded-lg border px-3 py-3">
			<div class="bg-foreground/10 h-2 overflow-hidden rounded-full" role="progressbar" aria-label="Back on the vehicle, or explained" aria-valuemin={0} aria-valuemax={100} aria-valuenow={percent}>
				<div class="h-full {off ? 'bg-primary' : 'bg-green-600'}" style:width={`${percent}%`}></div>
			</div>
			<p class="flex flex-wrap items-baseline justify-between gap-x-4 text-base tabular-nums">
				<span>{done} of {bags.length} back on or explained</span>
				<span class={off ? 'text-muted-foreground' : 'font-medium text-green-700 dark:text-green-400'}>{off ? `${off} still off` : 'Nothing is left over'}</span>
			</p>
		</div>

		<div class="space-y-2">
			<div class="relative">
				<Icon.Search class="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2" aria-hidden="true" />
				<Input type="search" bind:value={q} maxlength={100} aria-label="Find a bag" placeholder="Number, name, place or bolt" class="h-11 pl-10 text-base" />
			</div>
			<div class="flex flex-wrap gap-2" role="group" aria-label="Which bags">
				{#each BAG_STATES as s (s.value)}
					{#if count(s.value)}<button type="button" class={chip(show === s.value)} aria-pressed={show === s.value} onclick={() => (chosenState = s.value)}><span class="size-2 rounded-full {s.dot}" aria-hidden="true"></span>{s.label} <span class="tabular-nums opacity-80">{count(s.value)}</span></button>{/if}
				{/each}
				<button type="button" class={chip(show === '')} aria-pressed={show === ''} onclick={() => (chosenState = '')}><Icon.List class="size-4" aria-hidden="true" />All <span class="tabular-nums opacity-80">{bags.length}</span></button>
			</div>
		</div>

		{#if error && !ask}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}

		{#if found.length}
			<ul class="divide-y rounded-lg border">
				{#each found.slice(0, shown) as b (b.id)}
					{@const st = bagStateOf(b.state)}
					<li class="flex items-stretch">
						{#if a.can_edit}
							<label class="grid w-11 shrink-0 cursor-pointer place-items-center">
								<input type="checkbox" value={b.id} bind:group={ticked} class="size-5" /><span class="sr-only">Choose bag {b.number}, {b.name}</span>
							</label>
						{/if}
						<a href={`${self}/bags/${b.number}`} class="hover:bg-muted flex min-w-0 flex-1 items-start gap-3 py-3 pr-3 no-underline {a.can_edit ? '' : 'pl-3'}">
							<span class="bg-muted relative grid size-14 shrink-0 place-items-center overflow-hidden rounded-md border">
								{#if b.photos[0]}<img src={smallUrl(b.photos[0].thumb_url)} alt="" loading="lazy" class="size-full object-cover" />{:else}<Icon.Bag class="text-muted-foreground size-6" aria-hidden="true" />{/if}
							</span>
							<span class="min-w-0 flex-1 space-y-0.5">
								<span class="flex items-baseline gap-2 text-base">
									<span class="shrink-0 font-mono font-semibold tabular-nums">{b.number}</span>
									<span class="min-w-0 font-medium break-words">{b.name}</span>
								</span>
								{#if whereOn(b) || boltsText(b)}<span class="text-muted-foreground line-clamp-2 block text-sm break-words">{[whereOn(b), boltsText(b)].filter(Boolean).join(' · ')}</span>{/if}
								<span class="flex flex-wrap items-center gap-x-3 gap-y-1 pt-0.5 text-sm">
									{#if b.state !== 'off' || show !== 'off'}<span class="inline-flex items-center gap-1.5"><span class="size-2.5 shrink-0 rounded-full {st.dot}" aria-hidden="true"></span>{st.label}{b.state === 'left_off' && b.state_why ? `: ${b.state_why}` : ''}</span>{/if}
									{#if b.out}<Badge variant="outline" class={b.out.overdue ? 'border-red-600/60' : 'border-amber-500/60'}><span class="size-2 rounded-full {b.out.overdue ? 'bg-red-600' : 'bg-amber-500'}" aria-hidden="true"></span>At {b.out.shop}</Badge>
									{:else if b.stored_at && b.state !== 'refitted'}<span class="text-muted-foreground inline-flex min-w-0 items-center gap-1"><Icon.Address class="size-3.5 shrink-0" aria-hidden="true" /><span class="break-words">{b.stored_at}</span></span>{/if}
									{#if b.verdict && b.state === 'off'}<Badge variant="secondary">{verdictLabel(b.verdict)}</Badge>{/if}
								</span>
							</span>
							<Icon.Next class="text-muted-foreground mt-4 size-5 shrink-0" aria-hidden="true" />
						</a>
					</li>
				{/each}
			</ul>
			{#if found.length > shown}
				<Button type="button" variant="outline" class="h-11 text-base" onclick={() => (shown += STEP)}><Icon.Expand data-icon="inline-start" class="size-5" aria-hidden="true" /> Show {Math.min(STEP, found.length - shown)} more of {found.length}</Button>
			{/if}
		{:else}
			<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border px-3 py-4 text-base">
				No bag like that{show ? ` among those marked “${bagStateOf(show).label}”` : ''}.
				<button type="button" class="inline-flex min-h-8 items-center gap-1.5 underline" onclick={() => ((q = ''), (chosenState = ''))}><Icon.ClearSearch class="size-4" aria-hidden="true" />Show all</button>
			</p>
		{/if}

		{#if a.can_edit && ids.length}
			<!-- What to do with those ticked: in reach of the thumb while the list scrolls. -->
			<div class="bg-background sticky bottom-[calc(var(--bottom-nav-h)+0.5rem)] z-10 md:bottom-3 space-y-2 rounded-lg border p-3 shadow-lg" role="region" aria-label="With the bags you ticked">
				<p class="flex items-center justify-between gap-3 text-base font-medium">
					<span class="tabular-nums">{ids.length} {ids.length === 1 ? 'bag' : 'bags'} ticked</span>
					<button type="button" class="text-muted-foreground inline-flex min-h-8 items-center gap-1 text-sm underline" onclick={() => (ticked = [])}><Icon.Cancel class="size-4" aria-hidden="true" />None</button>
				</p>
				<div class="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
					{#if picked.some((b) => b.state !== 'refitted')}
						<form method="POST" action="?tab=bags&/setBags" class="contents" use:enhance={() => async ({ result, update }) => {
							await update({ reset: false });
							if (result.type === 'success') ticked = [];
						}}>
							<input type="hidden" name="bag_id" value={ids.join(',')} /><input type="hidden" name="state" value="refitted" />
							<Button type="submit" class="h-11 text-base" disabled={anyOut}><Icon.Selected data-icon="inline-start" class="size-5" aria-hidden="true" /> Refitted</Button>
						</form>
						<Button type="button" variant="outline" class="h-11 text-base" disabled={anyOut} onclick={() => (ask = 'left_off')}><Icon.StockOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Stays off</Button>
					{/if}
					<Button type="button" variant="outline" class="h-11 text-base" onclick={() => (ask = 'move')}><Icon.Address data-icon="inline-start" class="size-5" aria-hidden="true" /> Move</Button>
					{#if !anyOut && picked.every((b) => b.state !== 'refitted')}<Button href={`${self}/sent-out/new${some}`} variant="outline" class="h-11 text-base"><Icon.SentOut data-icon="inline-start" class="size-5" aria-hidden="true" /> Send out</Button>{/if}
					<Button href={`${self}/bags/labels${some}`} variant="outline" class="h-11 text-base"><Icon.Label data-icon="inline-start" class="size-5" aria-hidden="true" /> Labels</Button>
				</div>
				{#if anyOut}<p class="text-muted-foreground text-sm">Some of these are out at a specialist. Say they are back first, under Sent out.</p>{/if}
			</div>
		{/if}
	{:else}
		<EmptyState
			compact
			icon={Icon.Bag}
			title="Nothing in bags yet"
			text={a.can_edit
				? 'Before a part comes off: a photo, a name, and a numbered bag for its bolts. Months later you know what goes where, and that nothing is left over.'
				: 'What comes off this vehicle is listed here, with the place it is kept.'}
		>
			{#if a.can_edit}
				<Button href={`${self}/bags/new`} class="h-11 text-base"><Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> Add the first bag</Button>
				<Button href={`${self}/bags/labels?from=1&count=21`} variant="outline" class="h-11 text-base"><Icon.Label data-icon="inline-start" class="size-5" aria-hidden="true" /> Print numbered labels first</Button>
			{/if}
		</EmptyState>
	{/if}
</section>

<BagAsk bind:ask {ids} {places} error={ask ? error : ''} at="tab=bags&" ondone={() => (ticked = [])} />
