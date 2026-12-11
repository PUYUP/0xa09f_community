<!--
  A project's bill of materials (the BOM tab, members only): each part it
  needs, how many went into it already (parts used), the stock and what is
  missing. Those who can edit change how many ([-] n [+], saved by itself), update a part's stock (In stock's - n +, which open a dialog), remove a part (asking first)
  and add parts (Select parts). What all open projects still need is on the
  workshop's shopping list.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PartsPicker, { type PickedPart } from '#lib/components/parts-picker.svelte';
	import PickedParts from '#lib/components/picked-parts.svelte';
	import BomQuantity from '#lib/components/bom-quantity.svelte';
	import StockDialog, { type StockPart } from '#lib/components/stock-dialog.svelte';
	import type { Asset } from '#lib/server/api.js';

	let { asset: a, form }: { asset: Asset; form: Record<string, unknown> | null } = $props();
	const lines = $derived(a.bom ?? []);
	const slug = $derived(a.workshop?.slug ?? '');
	const missingParts = $derived(lines.filter((l) => l.missing > 0).length);
	let picked = $state<PickedPart[]>([]);
	let adding = $state(false);
	let stockPart = $state<StockPart | null>(null);
</script>

<section class="space-y-4" aria-label="Bill of materials">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<p class="text-base">
			{lines.length} {lines.length === 1 ? 'part' : 'parts'}{#if lines.length}{' '}·
				{#if missingParts}<span class="font-semibold text-amber-700 dark:text-amber-400">{missingParts} short</span>{:else}<span class="font-semibold text-green-700 dark:text-green-400">everything there</span>{/if}{/if}
		</p>
		<a href={`/workshops/${slug}/projects/shopping`} class="inline-flex h-10 items-center gap-1.5 rounded-md border px-3 text-sm font-medium hover:bg-muted"><Icon.Shopping class="size-4" aria-hidden="true" />Shopping list</a>
	</div>
	<StockDialog bind:part={stockPart} />
	{#if form?.bomError}<Alert variant="destructive"><AlertDescription>{form.bomError}</AlertDescription></Alert>{/if}

	{#if lines.length}
		<ul class="divide-y rounded-lg border">
			{#each lines as l (l.id)}
				{@const allIn = l.used >= l.needed}
				<li class="space-y-2 p-3">
					<div class="flex items-start justify-between gap-3">
						<a href={`/workshops/${slug}/inventory/${l.part_id}`} class="min-w-0 text-base font-medium break-words underline">{l.part_name}</a>
						<!-- Used and where the part stands, in one box coloured by the status. -->
						<div
							class="grid min-w-[5rem] shrink-0 grid-cols-[1fr_auto] items-center gap-x-2 rounded-md px-2 py-0.5 text-xs leading-4 font-medium whitespace-nowrap {allIn
								? 'bg-green-600/10 text-green-700 dark:text-green-400'
								: l.missing > 0
									? 'bg-amber-500/15 text-amber-800 dark:text-amber-300'
									: 'bg-muted'}"
						>
							<p>Used</p>
							<p class="text-right tabular-nums">{l.used}</p>
							{#if allIn}
								<p>All in</p>
								<p class="flex justify-end"><Icon.Selected class="size-3" aria-label="yes" /></p>
							{:else if l.missing > 0}
								<p>Missing</p>
								<p class="text-right tabular-nums">{l.missing}</p>
							{:else}
								<p>In stock</p>
								<p class="flex justify-end"><Icon.Selected class="size-3" aria-label="yes" /></p>
							{/if}
						</div>
					</div>
					<div class="flex flex-wrap items-end justify-between gap-x-4 gap-y-2">
						<dl class="text-muted-foreground grid grid-cols-[auto_auto] gap-x-4 gap-y-1 text-sm sm:gap-x-8">
							<div>
								<dt>Needed</dt>
								<dd class="text-foreground text-base font-semibold tabular-nums">
									{#if a.can_edit}<BomQuantity lineId={l.id} needed={l.needed} name={l.part_name} />{:else}{l.needed}{/if}
								</dd>
							</div>
							<div>
								<dt>In stock</dt>
								<dd class="text-base font-semibold tabular-nums {l.stock < 0 ? 'text-destructive' : 'text-foreground'}">
									{#if a.can_edit}
										<!-- Opens the stock dialog (- : Take out, + : Add); without JavaScript, the part's page. -->
										{@const open = (e: MouseEvent, direction?: 'in' | 'out') => {
											e.preventDefault();
											stockPart = { id: l.part_id, name: l.part_name, stock: l.stock, direction };
										}}
										{@const partHref = `/workshops/${slug}/inventory/${l.part_id}`}
										<div class="border-input flex h-10 w-fit items-center rounded-full border px-1">
											<a href={partHref} class="hover:bg-muted grid size-7 shrink-0 place-items-center rounded-full sm:size-8" aria-label={`Take out ${l.part_name} from the stock`} onclick={(e) => open(e, 'out')}>
												<Icon.StockOut class="size-4" aria-hidden="true" />
											</a>
											<a href={partHref} class="hover:bg-muted grid h-8 min-w-9 place-items-center rounded-full px-1 sm:min-w-12" aria-label={`Update the stock of ${l.part_name}: ${l.stock}`} onclick={(e) => open(e)}>{l.stock}</a>
											<a href={partHref} class="hover:bg-muted grid size-7 shrink-0 place-items-center rounded-full sm:size-8" aria-label={`Add ${l.part_name} to the stock`} onclick={(e) => open(e, 'in')}>
												<Icon.Create class="size-4" aria-hidden="true" />
											</a>
										</div>
									{:else}{l.stock}{/if}
								</dd>
							</div>
						</dl>
						{#if a.can_edit}
							<form method="POST" action="?tab=bom&/deleteBom" use:enhance class="ml-auto">
								<input type="hidden" name="line_id" value={l.id} />
								<ConfirmSubmit title={`Remove ${l.part_name}?`} description="It is taken off the bill of materials. Parts already used stay used." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive -mr-2 h-10 px-2 text-sm">
									<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
								</ConfirmSubmit>
							</form>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
	{:else}
		<div class="text-muted-foreground space-y-2 rounded-lg border border-dashed p-8 text-center text-base">
			<Icon.BOM class="mx-auto size-10" aria-hidden="true" />
			<p>No parts listed yet. List what the project needs: what is missing goes on the shopping list.</p>
		</div>
	{/if}

	{#if a.can_edit && slug}
		<form
			method="POST"
			action="?tab=bom&/addBom"
			use:enhance={() => {
				adding = true;
				return async ({ result, update }) => {
					await update({ reset: false });
					adding = false;
					if (result.type === 'success') picked = [];
				};
			}}
			class="bg-muted/40 space-y-3 rounded-lg border p-4"
		>
			<p class="text-base font-medium">Add parts it needs</p>
			<PartsPicker {slug} bind:picked buttonId="bom-parts-select" />
			<PickedParts bind:picked using={false} />
			{#if picked.length}
				<Button type="submit" class="h-11 w-full text-base sm:w-auto" disabled={adding}>
					<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {adding ? 'Saving…' : 'Add to the BOM'}
				</Button>
			{/if}
			<noscript><p class="text-muted-foreground text-sm">Choosing parts needs JavaScript.</p></noscript>
		</form>
	{/if}
</section>
