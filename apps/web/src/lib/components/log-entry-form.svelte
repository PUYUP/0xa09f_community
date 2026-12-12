<!--
  Writing a logbook entry for an item: what was done or found, parts used and
  (devices) the repair status side by side, tools used, then photos. Used on
  the item's page and on the workshop's Logbook (which names the item with
  asset_id). Posts to `action`; the server adds the entry to the item.
-->
<script lang="ts">
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import PartsPicker, { type PickedPart } from '#lib/components/parts-picker.svelte';
	import PickedParts from '#lib/components/picked-parts.svelte';
	import ToolsPicker, { type PickedTool } from '#lib/components/tools-picker.svelte';
	import PickedTools from '#lib/components/picked-tools.svelte';
	import LogPhotoUploader, { type LogUpload } from '#lib/components/log-photo-uploader.svelte';
	import { kindOf, statusesFor, statusTitle } from '#lib/assets.js';
	import type { BomLine } from '#lib/server/api.js';

	type Item = { id: number; kind: string; status?: string; workshop?: { slug: string }; bom?: BomLine[] };
	let {
		asset: a,
		form,
		action = '?/addLog',
		assetIdField = false,
		onsaved
	}: {
		asset: Item;
		form: Record<string, unknown> | null;
		action?: string;
		/** send asset_id (a page for several items) */
		assetIdField?: boolean;
		onsaved?: () => void;
	} = $props();

	let picked = $state<PickedPart[]>([]); // parts used in the entry being written
	let pickedTools = $state<PickedTool[]>([]); // its tools
	let pickedNeeded = $state<PickedPart[]>([]); // parts it found needed (repairs, projects)
	const withNeeded = $derived(!!a.workshop && !!a.bom); // members, repairs and projects: those with a list of parts
	let newUploads = $state<LogUpload[]>([]); // its photos
	let adding = $state(false); // saving can take a few seconds (photos are processed then)
	const uploading = (list: LogUpload[]) => list.some((u) => !u.key && !u.error);
	const kindName = $derived(kindOf(a.kind).label.toLowerCase());
	const statuses = $derived(statusesFor(a.kind)); // devices: repair, projects: build
	const rowButton = 'h-10 w-32 shrink-0 justify-center px-2 text-sm sm:w-36 sm:px-3 sm:text-base'; // the buttons at the end of each row
	function grow(el: HTMLTextAreaElement) {
		el.style.height = 'auto';
		el.style.height = `${el.scrollHeight}px`;
	}
	const textareaClass =
		'border-input focus-visible:ring-ring/50 bg-background w-full resize-none overflow-hidden rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none';
</script>

<form
	method="POST"
	{action}
	use:enhance={() => {
		adding = true;
		return async ({ result, update }) => {
			await update({ reset: result.type === 'success' });
			adding = false;
			if (result.type === 'success') {
				picked = [];
				pickedTools = [];
				pickedNeeded = [];
				newUploads = [];
				onsaved?.();
			}
		};
	}}
	class="bg-muted/40 space-y-3 rounded-lg border p-4"
>
	{#if assetIdField}<input type="hidden" name="asset_id" value={a.id} />{/if}
	{#if form?.logError && !form?.logId}<Alert variant="destructive"><AlertDescription>{form.logError}</AlertDescription></Alert>{/if}
	<div class="space-y-1.5">
		<Label for="log-body" class="text-base">What did you do or find?</Label>
		<textarea
			id="log-body"
			name="body"
			rows="2"
			maxlength="5000"
			placeholder={{ device: 'Replaced C12 and C13. Hum gone, FM still weak.', project: 'Wired the DHT22 to D2: reads 23.5 °C. Next: the OLED.', tool: 'Calibrated against the reference. Within spec.' }[a.kind] ?? ''}
			oninput={(ev) => grow(ev.currentTarget)}
			class={textareaClass}
		></textarea>
		{#if a.kind === 'project'}
			<p class="text-muted-foreground flex items-center gap-1.5 text-sm"><Icon.Code class="size-4 shrink-0" aria-hidden="true" />Code: put it between two lines of ``` to keep its layout.</p>
		{/if}
	</div>
	<!-- Each part of the entry as one row, [label]   [button]; a line saying what
	     it is for while it is empty. The status first, photos last. -->
	{#if statuses.length}
		<div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-2 sm:gap-x-3 pt-2">
			<Label for="log-status" class="text-base">{statusTitle(a.kind)}</Label>
			<select id="log-status" name="status" class="border-input bg-background h-10 w-36 shrink-0 rounded-md border px-2 text-sm sm:px-3 sm:text-base">
				{#each statuses as st (st.value)}<option value={st.value} selected={a.status === st.value}>{st.label}</option>{/each}
			</select>
		</div>
	{/if}
	{#if a.workshop}
		<div class="space-y-2 pt-2">
			<div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-2 sm:gap-x-3">
				<Label for="parts-select" class="text-base" optional>Parts used</Label>
				<PartsPicker slug={a.workshop.slug} bind:picked buttonClass={rowButton} needed={a.bom ?? []} job={a.kind === 'project' ? 'project' : 'repair'} />
			</div>
			{#if !picked.length}<p class="text-muted-foreground text-sm">No parts. The ones you pick come off the stock.</p>{/if}
			<noscript><p class="text-muted-foreground text-sm">Selecting parts here needs JavaScript; you can also use them from the part's own page.</p></noscript>
			<PickedParts bind:picked />
		</div>
		{#if withNeeded}
			<!-- Parts needed: found broken or missing; they go onto the item's parts needed (and the shopping list). -->
			<div class="space-y-2 pt-2">
				<div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-2 sm:gap-x-3">
					<Label for="needed-select" class="text-base" optional>Parts needed</Label>
					<PartsPicker slug={a.workshop.slug} bind:picked={pickedNeeded} buttonId="needed-select" buttonClass={rowButton} purpose="needed" />
				</div>
				{#if !pickedNeeded.length}<p class="text-muted-foreground text-sm">None. Parts found broken or missing go onto its parts needed, and the shopping list when out of stock.</p>{/if}
				<PickedParts bind:picked={pickedNeeded} using={false} field="needed" where label="Parts needed" />
			</div>
		{/if}
		<!-- Tools used: each tool keeps the list of jobs it was used on. -->
		<div class="space-y-2 pt-2">
			<div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-2 sm:gap-x-3">
				<Label for="tools-select" class="text-base" optional>Tools used</Label>
				<ToolsPicker slug={a.workshop.slug} self={a.id} bind:picked={pickedTools} buttonClass={rowButton} />
			</div>
			{#if !pickedTools.length}<p class="text-muted-foreground text-sm">No tools. Each tool you pick keeps this job in its history.</p>{/if}
			<PickedTools bind:picked={pickedTools} />
		</div>
	{/if}
	<div class="pt-2">
		<LogPhotoUploader slug={a.workshop?.slug ?? ''} assetId={a.id} bind:uploads={newUploads} empty="No photos. Up to 6, to show what you found or did." />
	</div>
	<p class="text-muted-foreground flex items-start gap-1.5 text-sm"><Icon.Info class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Anyone who can see this {kindName} can read its logbook.</p>
	<Button type="submit" class="h-11 w-full text-base sm:w-auto" disabled={adding || uploading(newUploads)} aria-live="polite">
		<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {adding ? 'Saving…' : uploading(newUploads) ? 'Uploading photos…' : 'Add to logbook'}
	</Button>
</form>
