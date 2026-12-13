<!--
  Writing a logbook entry for an item: what was done or found, then one row
  each, [label]  [Change / Add / Select] with what was chosen (or that none
  is) under it: the status (repairs, projects; not set = no change), parts
  used, parts needed, tools used, photos. Used on
  the item's page and on the workshop's Logbook (which names the item with
  asset_id). Posts to `action`; the server adds the entry to the item.
-->
<script lang="ts">
	import { grow } from '#lib/client/autogrow.js';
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
	import StatusPicker from '#lib/components/status-picker.svelte';
	import { kindOf, statusesFor, statusTitle } from '#lib/assets.js';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import type { BomLine, LogDraft } from '#lib/server/api.js';

	type Item = { id: number; kind: string; status?: string; workshop?: { slug: string }; bom?: BomLine[] };
	let {
		asset: a,
		form,
		action = '?/addLog',
		assetIdField = false,
		draft,
		onsaved
	}: {
		asset: Item;
		form: Record<string, unknown> | null;
		action?: string;
		/** send asset_id (a page for several items) */
		assetIdField?: boolean;
		/** one's open working notes: this entry finishes them (they go first) */
		draft?: LogDraft;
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
	const rowButton = 'h-9 w-24 shrink-0 justify-center px-2 text-sm'; // the button at the end of each row: Change, Add, Select (one width)
	// The entry being written is a draft: saved on the server a moment after
	// typing stops (any device can go on with it, New entry lists it), and on
	// this device at once (a refresh or a lost connection loses nothing).
	let bodyText = $state('');
	let statusValue = $state('');
	let tz = $state('');
	let draftId = $state(0);
	let savedAt = $state('');
	let savingDraft = $state(false);
	let lastSaved = '';
	const storeKey = $derived(`a09f:entry:${a.id}`);
	let mounted = $state(false);
	let formEl: HTMLFormElement | undefined = $state();
	let bodyEl: HTMLTextAreaElement | undefined = $state();
	onMount(() => {
		mounted = true;
		draftId = draft?.id ?? 0;
		bodyText = draft?.body || localStorage.getItem(storeKey) || '';
		statusValue = draft?.status ?? '';
		lastSaved = JSON.stringify([draft?.body ?? '', draft?.status ?? '']);
		if (draft?.body || draft?.status) savedAt = draft.updated_at;
		tz = Intl.DateTimeFormat().resolvedOptions().timeZone ?? '';
		// From New entry (?write=1): the form in view, the cursor in the text.
		if (page.url.searchParams.get('write') === '1' && !assetIdField) {
			formEl?.scrollIntoView({ block: 'start' });
			bodyEl?.focus({ preventScroll: true });
		}
	});
	$effect(() => {
		if (!mounted) return;
		if (bodyText) localStorage.setItem(storeKey, bodyText);
		else localStorage.removeItem(storeKey);
	});
	async function saveDraft(say = false) {
		const now = JSON.stringify([bodyText.trim(), statusValue]);
		if (now === lastSaved && !say) return;
		savingDraft = true;
		try {
			const res = await fetch(`/w/${a.workshop?.slug}/inventory/${a.id}/draft`, {
				method: 'PUT',
				headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
				body: JSON.stringify({ body: bodyText, status: statusValue })
			});
			const d = (await res.json().catch(() => ({}))) as { id?: number; updated_at?: string; message?: string };
			if (!res.ok) throw new Error(d.message ?? 'The draft was not saved.');
			lastSaved = now;
			draftId = d.id ?? 0;
			savedAt = d.updated_at ?? '';
			if (say) toast.success('Draft saved. Go on with it any time from New entry.');
		} catch (e) {
			if (say) toast.error(e instanceof Error ? e.message : String(e));
		} finally {
			savingDraft = false;
		}
	}
	let autosave: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		void bodyText;
		void statusValue;
		if (!mounted || !a.workshop) return;
		clearTimeout(autosave);
		autosave = setTimeout(() => saveDraft(), 1500);
		return () => clearTimeout(autosave);
	});
	const hhmm = (iso: string) => (iso ? new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }) : '');
	const notePhotos = $derived(draft?.notes.filter((n) => n.photo).length ?? 0);
	const textareaClass =
		'border-input focus-visible:ring-ring/50 bg-background w-full resize-none overflow-hidden rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none';
</script>

<form
	bind:this={formEl}
	id="log-entry-form"
	method="POST"
	{action}
	use:enhance={() => {
		adding = true;
		return async ({ result, update }) => {
			await update({ reset: result.type === 'success' });
			adding = false;
			if (result.type === 'success') {
				clearTimeout(autosave);
				bodyText = '';
				statusValue = '';
				draftId = 0;
				savedAt = '';
				lastSaved = JSON.stringify(['', '']);
				picked = [];
				pickedTools = [];
				pickedNeeded = [];
				newUploads = [];
				onsaved?.();
			}
		};
	}}
	class="bg-muted/40 scroll-mt-24 space-y-3 rounded-lg border p-4"
>
	{#if assetIdField}<input type="hidden" name="asset_id" value={a.id} />{/if}
	<!-- The draft this entry finishes (its notes go first; it ends when posted). -->
	{#if draftId}<input type="hidden" name="draft_id" value={draftId} /><input type="hidden" name="tz" value={tz} />{/if}
	{#if draft?.notes.length}
		<p class="flex items-start gap-2 rounded-md border border-green-600/40 bg-green-600/10 px-3 py-2 text-sm text-green-900 dark:text-green-200">
			<Icon.Logbook class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
			<span>This entry finishes your working notes: their {draft.notes.length} {draft.notes.length === 1 ? 'line goes' : 'lines go'} first, each with its time{notePhotos ? `, with ${notePhotos} ${notePhotos === 1 ? 'photo' : 'photos'}` : ''}. Add the rest below and post.</span>
		</p>
	{/if}
	{#if form?.logError && !form?.logId}<Alert variant="destructive"><AlertDescription>{form.logError}</AlertDescription></Alert>{/if}
	<div class="space-y-1.5">
		<Label for="log-body" class="text-base" optional={!!draft?.notes.length}>{draft?.notes.length ? 'Anything to add?' : 'What did you do or find?'}</Label>
		<textarea
			id="log-body"
			name="body"
			bind:this={bodyEl}
			bind:value={bodyText}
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
		<div class="pt-2"><StatusPicker {statuses} title={statusTitle(a.kind)} current={a.status ?? ''} value={draft?.status ?? ''} buttonClass={rowButton} onchange={(v) => (statusValue = v)} /></div>
	{/if}
	{#if a.workshop}
		<div class="space-y-2 pt-2">
			<div class="flex items-center justify-between gap-2">
				<Label for="parts-select" class="text-base" optional>Parts used</Label>
				<PartsPicker slug={a.workshop.slug} bind:picked buttonClass={rowButton} buttonLabel="Add" needed={a.bom ?? []} job={a.kind === 'project' ? 'project' : 'repair'} />
			</div>
			{#if !picked.length}<p class="text-muted-foreground text-sm">No parts. The ones you pick come off the stock.</p>{/if}
			<noscript><p class="text-muted-foreground text-sm">Selecting parts here needs JavaScript; you can also use them from the part's own page.</p></noscript>
			<PickedParts bind:picked />
		</div>
		{#if withNeeded}
			<!-- Parts needed: found broken or missing; they go onto the item's parts needed (and the shopping list). -->
			<div class="space-y-2 pt-2">
				<div class="flex items-center justify-between gap-2">
					<Label for="needed-select" class="text-base" optional>Parts needed</Label>
					<PartsPicker slug={a.workshop.slug} bind:picked={pickedNeeded} buttonId="needed-select" buttonClass={rowButton} buttonLabel="Add" purpose="needed" />
				</div>
				{#if !pickedNeeded.length}<p class="text-muted-foreground text-sm">None. Parts found broken or missing go onto its parts needed, and the shopping list when out of stock.</p>{/if}
				<PickedParts bind:picked={pickedNeeded} using={false} field="needed" where label="Parts needed" />
			</div>
		{/if}
		<!-- Tools used: each tool keeps the list of jobs it was used on. -->
		<div class="space-y-2 pt-2">
			<div class="flex items-center justify-between gap-2">
				<Label for="tools-select" class="text-base" optional>Tools used</Label>
				<ToolsPicker slug={a.workshop.slug} self={a.id} bind:picked={pickedTools} buttonClass={rowButton} buttonLabel="Select" />
			</div>
			{#if !pickedTools.length}<p class="text-muted-foreground text-sm">No tools. Each tool you pick keeps this job in its history.</p>{/if}
			<PickedTools bind:picked={pickedTools} />
		</div>
	{/if}
	<div class="pt-2">
		<LogPhotoUploader slug={a.workshop?.slug ?? ''} assetId={a.id} bind:uploads={newUploads} buttonClass={rowButton} buttonLabel="Add" empty="No photos. Up to 6, to show what you found or did." />
	</div>
	<p class="text-muted-foreground flex items-start gap-1.5 text-sm"><Icon.Info class="mt-0.5 size-4 shrink-0" aria-hidden="true" />Anyone who can see this {kindName} can read its logbook.</p>
	<div class="flex flex-wrap items-center gap-2">
		<Button type="submit" class="h-11 w-full text-base sm:w-auto" disabled={adding || uploading(newUploads)} aria-live="polite">
			<Icon.Create data-icon="inline-start" class="size-5" aria-hidden="true" /> {adding ? 'Saving…' : uploading(newUploads) ? 'Uploading photos…' : draft?.notes.length ? 'Post notes to logbook' : 'Add to logbook'}
		</Button>
		{#if a.workshop}
			<Button type="button" variant="outline" class="h-11 flex-1 text-base sm:flex-none" disabled={savingDraft || (!bodyText.trim() && !statusValue)} onclick={() => saveDraft(true)}>
				<Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> Save as draft
			</Button>
			<span class="text-muted-foreground text-xs" aria-live="polite">{savingDraft ? 'Saving draft…' : savedAt ? `Draft saved · ${hhmm(savedAt)}` : ''}</span>
		{/if}
	</div>
</form>
