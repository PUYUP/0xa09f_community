<!--
  A device's or tool's logbook on its page: dated entries of what was done or
  found, newest first, on a timeline. Members add entries (devices: with a
  repair status change, if wanted); an entry's author or a workshop admin can
  edit or remove it (removal asks first). Plain forms: works without
  JavaScript.
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import { MAX_ENTRY_ATTACHMENTS, MAX_ENTRY_PARTS, MAX_ENTRY_PHOTOS } from '#lib/limits.js';
	import { grow } from '#lib/client/autogrow.js';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import PartsPicker from '#lib/components/parts-picker.svelte';
	import PickedParts from '#lib/components/picked-parts.svelte';
	import UsedParts from '#lib/components/used-parts.svelte';
	import PartLines from '#lib/components/part-lines.svelte';
	import { neededOf, usedOf, type PickedPart } from '#lib/picked-parts.js';
	import { countText } from '#lib/units.js';
	import ToolsPicker, { type PickedTool } from '#lib/components/tools-picker.svelte';
	import PickedTools from '#lib/components/picked-tools.svelte';
	import LogPhotoUploader, { type LogUpload } from '#lib/components/log-photo-uploader.svelte';
	import LogAttachmentUploader, { type LogAttachmentUpload } from '#lib/components/log-attachment-uploader.svelte';
	import QuillEditor from '#lib/components/quill-editor.svelte';
	import OdometerField from '#lib/components/vehicle/odometer-field.svelte';
	import EntryJobFields from '#lib/components/entry-job-fields.svelte';
	import EntryHeadingFields from '#lib/components/entry-heading-fields.svelte';
	import { dayOf, entryWhen, isBackDated } from '#lib/work-date.js';
	import { outcomeOf } from '#lib/outcomes.js';
	import StatusPicker from '#lib/components/status-picker.svelte';
	import EntryPhotos from '#lib/components/entry-photos.svelte';
	import EntryAttachments from '#lib/components/entry-attachments.svelte';
	import BeforeAfter from '#lib/components/before-after.svelte';
	import EntrySocial from '#lib/components/entry-social.svelte';
	import EntryWork from '#lib/components/entry-work.svelte';
	import { page } from '$app/state';
	import RichText from '#lib/components/rich-text.svelte';
	import LogEntryForm from '#lib/components/log-entry-form.svelte';
	import WorkingNotes from '#lib/components/working-notes.svelte';
	import { loadMore } from '#lib/load-more.js';
	import { untrack } from 'svelte';
	import { goto, invalidateAll } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import DrawingEditor from '#lib/components/drawing-editor.svelte';
	import HideParts from '#lib/components/hide-parts.svelte';
	import { fetchOr } from '#lib/client/upload.js';
	import { imageStart, sceneStart, uploadTo } from '#lib/drawing/upload.js';
	import { captionFor } from '#lib/vehicle/marks.js';
	import type { DrawingResult, DrawingStart } from '#lib/drawing/excalidraw-mount.js';
	import { hoursText } from '#lib/jobs.js';
	import { itemHref, itemWord, statusLabel, statusesFor, statusTitle } from '#lib/assets.js';
	import type { Asset, LogEntry } from '#lib/server/api.js';

	let {
		asset: a,
		form,
		older = false,
		job = 0
	}: { asset: Asset; form: Record<string, unknown> | null; /** showing an older page (a link to it) */ older?: boolean; /** showing this job's entries only */ job?: number } = $props();
	const jobs = $derived(a.jobs ?? []);
	const self = $derived(itemHref(a.workshop?.slug ?? '', a.kind, a.id));

	// The first page comes with the item; "Show older" adds the next ones here.
	let more = $state<LogEntry[]>([]);
	let moreHasMore = $state(false);
	let loading = $state(false);
	let loadError = $state('');
	const entries = $derived.by(() => {
		const first = a.log ?? [];
		const seen = new Set(first.map((e) => e.id));
		return [...first, ...more.filter((e) => !seen.has(e.id))];
	});
	const hasMore = $derived(more.length ? moreHasMore : !!a.log_has_more);
	const lastId = $derived(entries.at(-1)?.id ?? 0);

	async function showOlder(ev: MouseEvent) {
		if (!a.workshop || loading) return;
		ev.preventDefault(); // with JavaScript: add them here (the link is for without)
		loading = true;
		loadError = '';
		try {
			const r = await loadMore<{ entries: LogEntry[]; has_more: boolean }>(a.workshop.slug, a.id, 'log', { before: lastId, job });
			more = [...more, ...r.entries];
			moreHasMore = r.has_more;
		} catch (e) {
			loadError = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	// After a change the first page comes again: refresh the older ones shown too.
	$effect(() => {
		const first = a.log ?? [];
		const n = untrack(() => more.length);
		if (!n || !a.workshop || !first.length) return;
		loadMore<{ entries: LogEntry[]; has_more: boolean }>(a.workshop.slug, a.id, 'log', { before: first.at(-1)!.id, limit: n, job })
			.then((r) => {
				more = r.entries;
				moreHasMore = r.has_more;
			})
			.catch(() => {});
	});
	// Drawings on a posted entry, while editing it: a new one (a sketch, or a
	// photo drawn on), or a drawing of it changed in its place.
	let drawing = $state(false);
	let drawingTitle = $state('Drawing');
	let drawingStart = $state<DrawingStart | (() => Promise<DrawingStart>) | null>(null);
	let drawFor: { entry: number; replace: number; caption: string } = { entry: 0, replace: 0, caption: '' };
	function drawOn(e: LogEntry, p?: { id: number; scene?: boolean; caption?: string }) {
		const base = `/w/${a.workshop?.slug}/inventory/${a.id}/entry-drawings?entry=${e.id}&photo=${p?.id}`;
		drawFor = { entry: e.id, replace: p?.scene ? p.id : 0, caption: (p?.scene && p.caption) || '' };
		drawingTitle = !p ? 'New drawing' : p.scene ? 'Edit drawing' : 'Draw on the photo';
		drawingStart = !p ? null : p.scene ? () => sceneStart(`${base}&what=scene`) : () => imageStart(`${base}&what=image`);
		drawing = true;
	}
	async function saveDrawing(r: DrawingResult) {
		const item = `/w/${a.workshop?.slug}/inventory/${a.id}`;
		const upload = { 'content-type': 'application/json', 'x-a09f-upload': '1' };
		const [photoKey, sceneKey] = await Promise.all([uploadTo(`${item}/log-photos`, r.png, upload), uploadTo(`${item}/log-scenes`, r.scene, upload)]);
		const res = await fetchOr(`${item}/entry-drawings`, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
			body: JSON.stringify({ entry_id: drawFor.entry, photo_key: photoKey, scene_key: sceneKey, replace_id: drawFor.replace, caption: captionFor(drawFor.caption, r.marks) })
		});
		const d = (await res.json().catch(() => ({}))) as { message?: string };
		if (!res.ok) throw new Error(d.message ?? 'The drawing was not saved.');
		await invalidateAll();
		toast.success(drawFor.replace ? 'Drawing updated.' : 'Drawing added to the entry.');
	}

	// Photos and attachments being added to entries that are being edited, per entry.
	let editBody = $state<Record<number, string>>({});
	// Its title, its day (empty when it was written the day of the work) and the milestone mark.
	type Heading = { title: string; workedOn: string; milestone: boolean };
	let editHeading = $state<Record<number, Heading>>({});
	const headingOf = (e: LogEntry): Heading => ({ title: e.title ?? '', workedOn: isBackDated(e) ? dayOf(e.worked_at!) : '', milestone: !!e.milestone });
	// The job it was for, whether that finished it, and the time it took.
	type Work = { job: number; finished: boolean; hours: string | number; minutes: string | number; /** vehicles */ odometer: string; unit: string };
	let editWork = $state<Record<number, Work>>({});
	const workOf = (e: LogEntry): Work => ({ job: e.job?.id ?? 0, finished: !!e.finished_job, hours: Math.floor((e.minutes ?? 0) / 60) || '', minutes: (e.minutes ?? 0) % 60 || '', odometer: e.odometer ? String(e.odometer.value) : '', unit: e.odometer?.unit ?? a.distance_unit ?? 'km' });
	let editUploads = $state<Record<number, LogUpload[]>>({});
	let editAttachmentUploads = $state<Record<number, LogAttachmentUpload[]>>({});
	// Parts of entries being edited, per entry: start from what the entry used.
	let editPicked = $state<Record<number, PickedPart[]>>({});
	let editTools = $state<Record<number, PickedTool[]>>({});
	let editNeeded = $state<Record<number, PickedPart[]>>({});
	const withNeeded = $derived(!!a.workshop && !!a.bom); // members, repairs and projects
	const toolsOf = (e: LogEntry): PickedTool[] => (e.tools ?? []).filter((t) => t.tool_id).map((t) => ({ id: t.tool_id, name: t.tool_name }));
	$effect.pre(() => {
		for (const e of entries) {
			if (!(e.id in editBody)) editBody[e.id] = e.body;
			if (!(e.id in editHeading)) editHeading[e.id] = headingOf(e);
			if (!(e.id in editWork)) editWork[e.id] = workOf(e);
			if (!(e.id in editUploads)) editUploads[e.id] = [];
			if (!(e.id in editAttachmentUploads)) editAttachmentUploads[e.id] = [];
			if (!(e.id in editPicked)) editPicked[e.id] = usedOf(e);
			if (!(e.id in editTools)) editTools[e.id] = toolsOf(e);
			if (!(e.id in editNeeded)) editNeeded[e.id] = neededOf(e);
		}
	});
	const uploading = (list: { key?: string; error?: string }[] | undefined) => (list ?? []).some((u) => !u.key && !u.error);
	// Saving can take a few seconds (photos are processed then): say so.
	let adding = $state(false);
	let savingEntry = $state<number | null>(null);
	const kindName = $derived(itemWord(a.kind, a.vehicle_type));
	const edited = (e: LogEntry) => new Date(e.updated_at).getTime() - new Date(e.created_at).getTime() > 60_000;

	const textareaClass =
		'border-input focus-visible:ring-ring/50 bg-background w-full resize-none overflow-hidden rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none';

	// Opening the editor: focus the editor.
	function openEditor(e: Event) {
		const details = e.currentTarget as HTMLDetailsElement;
		if (!details.open) return;
		const ql = details.querySelector<HTMLElement>('.ql-editor');
		if (ql) {
			ql.focus();
			return;
		}
		const area = details.querySelector('textarea');
		if (!area) return;
		grow(area);
		area.focus();
		area.setSelectionRange(area.value.length, area.value.length);
	}

	function cancelEdit(e: MouseEvent) {
		const formEl = (e.currentTarget as HTMLButtonElement).form;
		formEl?.reset();
		formEl?.querySelectorAll('select[data-saved]').forEach((el) => {
			if (el instanceof HTMLSelectElement) el.value = el.dataset.saved ?? '';
		});
		formEl?.closest('details')?.removeAttribute('open');
		const id = Number(formEl?.id.replace('log-', ''));
		if (id in editUploads) editUploads[id] = [];
		if (id in editAttachmentUploads) editAttachmentUploads[id] = [];
		const entry = entries.find((x) => x.id === id);
		if (entry) {
			editBody[id] = entry.body;
			editHeading[id] = headingOf(entry);
			editWork[id] = workOf(entry);
			editPicked[id] = usedOf(entry);
			editTools[id] = toolsOf(entry);
			editNeeded[id] = neededOf(entry);
		}
	}
	// The entry's lamp, in the status chip's colours: green when finished, amber
	// while waiting for parts, teal for the other steps, grey without a status.
	const lamp = (status?: string) =>
		!status ? 'bg-neutral-400 dark:bg-neutral-500' : status === 'done' && a.kind === 'device' ? (outcomeOf(a.outcome)?.dot ?? 'bg-zinc-400') : status === 'done' || status === 'working' ? 'bg-green-600' : status === 'waiting_parts' ? 'bg-amber-500' : 'bg-primary';
	const rowButton = 'h-9 w-24 shrink-0 justify-center px-2 text-sm'; // the button at the end of each row: Change, Add, Select (one width)
</script>

{#snippet entry(e: LogEntry)}
	<!-- While the entry is being edited, its text shows only in the editor. -->
	<li id={`log-entry-${e.id}`} class="group/entry relative scroll-mt-24">
		<span class="look-lamp absolute top-1.5 -left-[1.6rem] size-3 rounded-full ring-4 ring-background {lamp(e.status)}" aria-hidden="true"></span>
		<div class="look-when">
		<p class="text-muted-foreground text-sm">
			<time datetime={e.worked_at ?? e.created_at} title={isBackDated(e) ? `Written ${new Date(e.created_at).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' })}` : undefined}>{entryWhen(e)}</time>{#if e.by}{' '}<span class="look-dot">·</span> {e.by}{/if}{#if edited(e)}{' '}· edited{/if}
		</p>
		{#if e.status || e.job || e.minutes || e.odometer}
			<div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 group-has-[details[open]]/entry:hidden">
				{#if e.status}<Badge variant="secondary">Status: {statusLabel(e.status)}</Badge>{/if}
				<EntryWork entry={e} href={e.job ? `${self}?job=${e.job.id}#log-title` : ''} />
			</div>
		{/if}
		</div>
		{#if e.title || e.milestone}
			<h4 class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-lg font-semibold break-words group-has-[details[open]]/entry:hidden">
				{#if e.milestone}<Badge class="gap-1"><Icon.Milestone class="size-3.5" aria-hidden="true" />Milestone</Badge>{/if}{e.title ?? ''}
			</h4>
		{/if}
		{#if e.body}<div class="mt-1 text-base break-words group-has-[details[open]]/entry:hidden"><RichText text={e.body} embeds /></div>{/if}
		{#if e.parts?.length}
			<!-- What was taken out and fitted, a line per place. -->
			<div class="bg-muted/40 mt-2 max-w-md rounded-md border px-3 py-2 group-has-[details[open]]/entry:hidden">
				<p class="text-muted-foreground flex items-center gap-1.5 text-xs font-medium"><Icon.Part class="size-3.5" aria-hidden="true" />Parts</p>
				<PartLines parts={e.parts} partHref={(id) => `/w/${a.workshop?.slug}/parts/${id}`} />
			</div>
		{/if}
		{#if e.needed?.length}
			<!-- Parts found needed: they went onto the item's parts needed. -->
			<div class="mt-2 max-w-md rounded-md border border-amber-500/40 bg-amber-500/5 px-3 py-2 group-has-[details[open]]/entry:hidden">
				<p class="flex items-center gap-1.5 text-xs font-medium text-amber-800 dark:text-amber-300"><Icon.Shopping class="size-3.5" aria-hidden="true" />Parts needed</p>
				<ul class="mt-1 space-y-1 text-sm">
					{#each e.needed as n (n.part_id)}
						<li class="flex items-baseline gap-2">
							<span class="min-w-9 shrink-0 text-right font-semibold whitespace-nowrap tabular-nums">{countText(n.quantity, n.unit)}</span>
							<span class="min-w-0"><a href={`/w/${a.workshop?.slug}/parts/${n.part_id}?for=${a.id}`} class="break-words underline">{n.part_name}</a>{#if n.note}<span class="text-muted-foreground">{' · '}{n.note}</span>{/if}</span>
						</li>
					{/each}
				</ul>
			</div>
		{/if}
		{#if e.tools?.length}
			<!-- Tools used: one per line, each a link to the tool (and its list of jobs). -->
			<div class="bg-muted/40 mt-2 max-w-md rounded-md border px-3 py-2 group-has-[details[open]]/entry:hidden">
				<p class="text-muted-foreground flex items-center gap-1.5 text-xs font-medium"><Icon.Tool class="size-3.5" aria-hidden="true" />Tools used</p>
				<ul class="mt-1 space-y-1 text-sm">
					<!-- No link: the workshop does not have the tool any more. -->
					{#each e.tools as t, i (i)}
						<li>{#if t.tool_id}<a href={`/w/${a.workshop?.slug}/tools/${t.tool_id}?tab=used`} class="break-words underline">{t.tool_name}</a>{:else}<span class="break-words">{t.tool_name}</span>{/if}</li>
					{/each}
				</ul>
			</div>
		{/if}
		{#if e.before_after}
			<!-- It finished the job with a photo: before and after, side by side. -->
			<div class="space-y-2 group-has-[details[open]]/entry:hidden">
				<BeforeAfter before={e.before_after.before} after={e.before_after.after} label={a.name} />
				{#if (e.photos?.length ?? 0) > 1}<EntryPhotos photos={e.photos!.slice(1)} label={e.body.slice(0, 60) || 'logbook entry'} />{/if}
			</div>
		{:else if e.photos?.length}
			<div class="group-has-[details[open]]/entry:hidden"><EntryPhotos photos={e.photos} label={e.body.slice(0, 60) || 'logbook entry'} /></div>
		{/if}
		{#if e.attachments?.length}
			<div class="group-has-[details[open]]/entry:hidden"><EntryAttachments attachments={e.attachments} /></div>
		{/if}
		<!-- ❤ and comments (read and written on the entry's own page). -->
		{#if a.workshop}
			<div class="mt-1 group-has-[details[open]]/entry:hidden"><EntrySocial entry={e} assetId={a.id} href={`${itemHref(a.workshop.slug, a.kind, a.id)}/log/${e.id}`} canLike={!!page.data.me} /></div>
		{/if}
		{#if form?.logError && form?.logId === e.id}<Alert variant="destructive" class="mt-2"><AlertDescription>{form.logError}</AlertDescription></Alert>{/if}
		{#if e.can_edit}
			<details class="group mt-1" ontoggle={openEditor}>
				<summary class="text-muted-foreground hover:text-foreground inline-flex h-9 cursor-pointer list-none items-center gap-1.5 text-sm font-medium group-open:hidden">
					<Icon.Edit class="size-4" aria-hidden="true" />Edit entry
				</summary>
				<!-- Removing a photo already in the entry: its own form (forms cannot nest);
				     the button sits in the editor, next to the photo's caption. -->
				{#each e.photos ?? [] as p (p.id)}
					<form id={`del-photo-${p.id}`} method="POST" action="?/deleteLogPhoto" use:enhance={() => async ({ update }) => update({ reset: false })} class="hidden">
						<input type="hidden" name="entry_id" value={e.id} />
						<input type="hidden" name="photo_id" value={p.id} />
					</form>
				{/each}
				{#each e.attachments ?? [] as att (att.id)}
					<form id={`del-att-${att.id}`} method="POST" action="?/deleteLogAttachment" use:enhance={() => async ({ update }) => update({ reset: false })} class="hidden">
						<input type="hidden" name="entry_id" value={e.id} />
						<input type="hidden" name="attachment_id" value={att.id} />
					</form>
				{/each}
				<form
					id={`log-${e.id}`}
					method="POST"
					action="?/updateLog"
					use:enhance={({ formElement }) => {
						savingEntry = e.id;
						return async ({ result, update }) => {
							await update({ reset: false });
							savingEntry = null;
							if (result.type === 'success') {
								// Saved: back to reading the entry (its parts again from the server).
								delete editBody[e.id];
								delete editHeading[e.id];
								delete editWork[e.id];
								editUploads[e.id] = [];
								editAttachmentUploads[e.id] = [];
								delete editPicked[e.id];
								delete editTools[e.id];
								delete editNeeded[e.id];
								formElement.closest('details')?.removeAttribute('open');
							}
						};
					}}
					class="mt-2 space-y-2"
				>
					<input type="hidden" name="entry_id" value={e.id} />
					<input type="hidden" name="heading_edited" value="1" />
					{#if editHeading[e.id]}<EntryHeadingFields id={String(e.id)} bind:title={editHeading[e.id].title} bind:workedOn={editHeading[e.id].workedOn} bind:milestone={editHeading[e.id].milestone} />{/if}
					{#if a.jobs && editWork[e.id]}
						<input type="hidden" name="work_edited" value="1" />
						<EntryJobFields id={String(e.id)} {jobs} bind:job={editWork[e.id].job} bind:finished={editWork[e.id].finished} bind:hours={editWork[e.id].hours} bind:minutes={editWork[e.id].minutes} />
						{#if a.vehicle_type}<OdometerField id={String(e.id)} bind:value={editWork[e.id].odometer} bind:unit={editWork[e.id].unit} />{/if}
					{/if}
					<label for={`log-body-${e.id}`} class="sr-only">Entry text</label>
					<QuillEditor id={`log-body-${e.id}`} name="body" bind:value={editBody[e.id]} maxlength={20000} minHeight="4.5rem" />
					<!-- As when writing: one row each, [label]   [button]. The device's
					     status follows the latest entry that has one. -->
					{#if statusesFor(a.kind, a.vehicle_type).length}
						<div class="pt-2"><StatusPicker statuses={statusesFor(a.kind, a.vehicle_type)} title={statusTitle(a.kind)} current={a.status ?? ''} value={e.status ?? ''} id={`log-status-${e.id}`} buttonClass={rowButton} /></div>
					{/if}
					{#if a.workshop && editPicked[e.id]}
						<div class="space-y-2 pt-2">
							<input type="hidden" name="parts_edited" value="1" />
							<div class="flex items-center justify-between gap-2">
								<Label for={`parts-select-${e.id}`} class="text-base" optional>Parts used</Label>
								<PartsPicker slug={a.workshop.slug} field={a.field} bind:picked={editPicked[e.id]} buttonId={`parts-select-${e.id}`} buttonClass={rowButton} buttonLabel="Add" needed={a.bom ?? []} job={a.kind === 'project' ? 'project' : 'repair'} max={MAX_ENTRY_PARTS} />
							</div>
							{#if !editPicked[e.id].length}<p class="text-muted-foreground text-sm">No parts. The ones you pick come off the stock.</p>{/if}
							<UsedParts bind:picked={editPicked[e.id]} id={`e${e.id}`} />
						</div>
					{/if}
					{#if withNeeded && a.workshop && editNeeded[e.id]}
						<div class="space-y-2 pt-2">
							<input type="hidden" name="needed_edited" value="1" />
							<div class="flex items-center justify-between gap-2">
								<Label for={`needed-select-${e.id}`} class="text-base" optional>Parts needed</Label>
								<PartsPicker slug={a.workshop.slug} field={a.field} bind:picked={editNeeded[e.id]} buttonId={`needed-select-${e.id}`} buttonClass={rowButton} buttonLabel="Add" purpose="needed" />
							</div>
							{#if !editNeeded[e.id].length}<p class="text-muted-foreground text-sm">None. Parts found broken or missing go onto its parts needed.</p>{/if}
							<PickedParts bind:picked={editNeeded[e.id]} field="needed" where />
						</div>
					{/if}
					{#if a.workshop && editTools[e.id]}
						<div class="space-y-2 pt-2">
							<input type="hidden" name="tools_edited" value="1" />
							<div class="flex items-center justify-between gap-2">
								<Label for={`tools-select-${e.id}`} class="text-base" optional>Tools used</Label>
								<ToolsPicker slug={a.workshop.slug} self={a.id} field={a.field} bind:picked={editTools[e.id]} buttonId={`tools-select-${e.id}`} buttonClass={rowButton} buttonLabel="Select" />
							</div>
							{#if !editTools[e.id].length}<p class="text-muted-foreground text-sm">No tools. Each tool you pick keeps this job in its history.</p>{/if}
							<PickedTools bind:picked={editTools[e.id]} />
						</div>
					{/if}
					<!-- Photos last: those already in the entry (caption, Remove), then the new ones. -->
					{#if editUploads[e.id]}
						<div class="pt-2">
							<LogPhotoUploader slug={a.workshop?.slug ?? ''} assetId={a.id} bind:uploads={editUploads[e.id]} buttonClass={rowButton} buttonLabel="Add" room={MAX_ENTRY_PHOTOS - (e.photos?.length ?? 0)} inputId={`log-photo-input-${e.id}`} empty={e.photos?.length ? '' : `No photos. Up to ${MAX_ENTRY_PHOTOS}, to show what you found or did.`}>
								{#if e.photos?.length}
									<ul class="divide-y rounded-lg border" aria-label="Photos of this entry">
										{#each e.photos as p (p.id)}
											<li class="flex gap-3 p-2.5">
												<img src={smallUrl(p.thumb_url)} alt="" class="size-20 shrink-0 rounded-md border {p.scene ? 'bg-white object-contain' : 'bg-muted object-cover'}" />
												<div class="min-w-0 flex-1 space-y-1">
													<label for={`caption-${p.id}`} class="sr-only">Caption</label>
													<Textarea id={`caption-${p.id}`} name={`caption_${p.id}`} value={p.caption} defaultValue={p.caption} maxlength={500} placeholder="Caption (optional)" rows={1} class="min-h-10 resize-none py-2 text-base" />
													<div class="flex flex-wrap items-center gap-1">
														<Button type="button" variant="ghost" class="-ml-2 h-8 gap-1 px-2 text-sm" onclick={() => drawOn(e, p)}>
															{#if p.scene}<Icon.Draw class="size-4" aria-hidden="true" /> Edit drawing{:else}<Icon.Annotate class="size-4" aria-hidden="true" /> Draw on{/if}
														</Button>
														<HideParts photo={p} />
														<ConfirmSubmit form={`del-photo-${p.id}`} title={p.scene ? 'Remove this drawing?' : 'Remove this photo?'} description="It is deleted from the entry for everyone. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-8 gap-1 px-2 text-sm">
															<Icon.Delete class="size-4" aria-hidden="true" /> Remove
														</ConfirmSubmit>
													</div>
												</div>
											</li>
										{/each}
									</ul>
								{/if}
							</LogPhotoUploader>
							{#if (e.photos?.length ?? 0) < MAX_ENTRY_PHOTOS}
								<Button type="button" variant="outline" class="mt-2 h-10 px-3 text-base" onclick={() => drawOn(e)}>
									<Icon.Draw data-icon="inline-start" class="size-4" aria-hidden="true" /> Add a drawing
								</Button>
							{/if}
						</div>
					{/if}
					{#if editAttachmentUploads[e.id]}
						<div class="pt-2">
							<LogAttachmentUploader slug={a.workshop?.slug ?? ''} assetId={a.id} bind:uploads={editAttachmentUploads[e.id]} buttonClass={rowButton} buttonLabel="Add" room={MAX_ENTRY_ATTACHMENTS - (e.attachments?.length ?? 0)} inputId={`log-att-input-${e.id}`} empty={e.attachments?.length ? '' : 'No attachments. PDFs, log files, archives, etc.'}>
								{#if e.attachments?.length}
									<ul class="divide-y rounded-lg border" aria-label="Attachments of this entry">
										{#each e.attachments as att (att.id)}
											<li class="flex items-center justify-between gap-2 p-2.5 text-sm">
												<span class="flex min-w-0 items-center gap-2">
													<Icon.Attachment class="text-muted-foreground size-4 shrink-0" aria-hidden="true" />
													<a href={att.url} target="_blank" rel="noopener noreferrer nofollow" class="truncate underline">{att.name}</a>
												</span>
												<ConfirmSubmit form={`del-att-${att.id}`} title={`Remove “${att.name}”?`} description="It is deleted from the entry for everyone. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-8 shrink-0 gap-1 px-2 text-sm">
													<Icon.Delete class="size-4" aria-hidden="true" /> Remove
												</ConfirmSubmit>
											</li>
										{/each}
									</ul>
								{/if}
							</LogAttachmentUploader>
						</div>
					{/if}
				</form>
				<div class="mt-2 flex flex-wrap items-center justify-between gap-2">
					<form method="POST" action="?/deleteLog" use:enhance>
						<input type="hidden" name="entry_id" value={e.id} />
						<ConfirmSubmit title="Remove this logbook entry?" description={`It is removed for everyone, with its photos. This cannot be undone.${e.status ? ' The repair status stays as it is.' : ''}${e.parts?.length ? ' The parts stay used: fix the stock on their pages if needed.' : ''}`} confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-10 text-base">
							<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
						</ConfirmSubmit>
					</form>
					<div class="flex gap-2">
						<Button type="button" variant="ghost" class="h-10 text-base" form={`log-${e.id}`} onclick={cancelEdit}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Cancel</Button>
						<Button type="submit" class="h-10 text-base" form={`log-${e.id}`} disabled={savingEntry === e.id || uploading(editUploads[e.id]) || uploading(editAttachmentUploads[e.id])}>
							<Icon.Save data-icon="inline-start" class="size-4" aria-hidden="true" /> {savingEntry === e.id ? 'Saving…' : 'Save'}
						</Button>
					</div>
				</div>
			</details>
		{:else if e.can_delete}
			<!-- Handed over with the item: it stays as it was written, or goes. -->
			<form method="POST" action="?/deleteLog" use:enhance class="mt-1 flex flex-wrap items-center justify-between gap-2">
				<input type="hidden" name="entry_id" value={e.id} />
				<span class="text-muted-foreground inline-flex items-center gap-1.5 text-sm"><Icon.HandOver class="size-4 shrink-0" aria-hidden="true" />Came with the handover: it cannot be changed.</span>
				<ConfirmSubmit title="Remove this logbook entry?" description="It was written before the item came to your workshop. It is removed for everyone, with its photos. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-9 text-sm">
					<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
				</ConfirmSubmit>
			</form>
			{#if e.photos?.length}
				<!-- What nobody should see can still be covered: that does not rewrite the history. -->
				<details class="mt-1">
					<summary class="text-muted-foreground hover:text-foreground inline-flex h-9 cursor-pointer list-none items-center gap-1.5 text-sm font-medium [&::-webkit-details-marker]:hidden"><Icon.HidePart class="size-4" aria-hidden="true" />Hide parts of its photos</summary>
					<ul class="mt-1 divide-y rounded-lg border" aria-label="Photos of this entry">
						{#each e.photos as p (p.id)}
							<li class="flex items-center gap-3 p-2.5">
								<img src={smallUrl(p.thumb_url)} alt={p.caption} class="bg-muted size-14 shrink-0 rounded-md border object-cover" />
								<HideParts photo={p} variant="outline" class="h-9 text-sm" />
							</li>
						{/each}
					</ul>
				</details>
			{/if}
		{/if}
	</li>
{/snippet}

<section class="space-y-4" aria-labelledby="log-title">
	<!-- The tab already says "Logbook" and how many: the heading is for screen readers (and the feed's links). -->
	<h3 id="log-title" class="sr-only">
		<Icon.Logbook class="text-muted-foreground size-5" aria-hidden="true" />Logbook
		<span class="text-muted-foreground font-normal">{entries.length}</span>
	</h3>

	<!-- Working notes: open ones (anyone who may see the item), one's own to add to. -->
	{#if a.drafts?.some((d) => !d.mine)}
		<WorkingNotes assetId={a.id} slug={a.workshop?.slug ?? ''} drafts={(a.drafts ?? []).filter((d) => !d.mine)} canEdit={false} {form} />
	{/if}
	{#if a.can_edit}
		<LogEntryForm asset={a} {form} draft={a.drafts?.find((d) => d.mine)} {job} />
	{/if}

	{#if jobs.length && (a.log_total || job) || (a.log_total ?? 0) > 1 || a.documents !== undefined && a.log_total}
	<div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
	{#if jobs.length && (a.log_total || job)}
		<!-- One job's entries, or all of them (without JavaScript: Show). -->
		<form method="GET" action={self} class="flex flex-wrap items-center gap-2">
			<label for="log-job" class="text-muted-foreground text-sm font-medium">Entries of</label>
			<select id="log-job" name="job" value={job} onchange={(e) => goto(e.currentTarget.value === '0' ? self : `${self}?job=${e.currentTarget.value}`, { reset: false })} class="border-input bg-background h-10 max-w-full min-w-0 rounded-md border px-3 text-base">
				<option value={0}>All jobs</option>
				{#each jobs as j (j.id)}<option value={j.id}>{j.name}{j.entries ? ` (${j.entries})` : ''}</option>{/each}
			</select>
			<noscript><Button type="submit" variant="outline" class="h-10 px-3 text-base"><Icon.Filter data-icon="inline-start" class="size-4" aria-hidden="true" /> Show</Button></noscript>
			{#if job && a.minutes !== undefined}{@const j = jobs.find((x) => x.id === job)}{#if j?.minutes}<span class="text-muted-foreground text-sm tabular-nums">{hoursText(j.minutes)}</span>{/if}{/if}
		</form>
	{/if}
		<!-- All of it, from the first entry on: to read, and (its people) as a file. -->
		<p class="flex flex-wrap items-center gap-x-4">
			{#if (a.log_total ?? 0) > 1}<a href={`${self}/story`} class="text-muted-foreground hover:text-foreground inline-flex h-10 items-center gap-1.5 text-sm font-medium underline"><Icon.Read class="size-4" aria-hidden="true" />Read from the start</a>{/if}
			{#if a.documents !== undefined}<a href={`${self}/export`} class="text-muted-foreground hover:text-foreground inline-flex h-10 items-center gap-1.5 text-sm font-medium underline"><Icon.Export class="size-4" aria-hidden="true" />Export</a>{/if}
		</p>
	</div>
	{/if}
	{#if older}
		<!-- A link to an older page (or "Show older" without JavaScript) shows it on its own. -->
		<p class="bg-muted/60 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border p-3 text-base">
			<span>You are looking at older entries.</span>
			<a href={job ? `${self}?job=${job}` : self} class="inline-flex items-center gap-1.5 underline"><Icon.Back class="size-4" aria-hidden="true" />Newest entries</a>
		</p>
	{/if}
	{#if entries.length}
		<ol class="look-log border-muted ml-1.5 space-y-5 border-l-2 pl-5">
			{#each entries as e (e.id)}{@render entry(e)}{/each}
		</ol>
		{#if loadError}<Alert variant="destructive"><AlertDescription>{loadError}</AlertDescription></Alert>{/if}
		{#if hasMore}
			<a
				href={`?${job ? `job=${job}&` : ''}log_before=${lastId}#log-title`}
				onclick={showOlder}
				class="hover:bg-muted inline-flex h-11 items-center gap-2 rounded-md border px-4 text-base font-medium {loading ? 'pointer-events-none opacity-60' : ''}"
				aria-busy={loading}
			>
				<Icon.Expand class="size-5" aria-hidden="true" />{loading ? 'Loading…' : 'Show older entries'}
			</a>
		{/if}
	{:else}
		<p class="text-muted-foreground text-base">{job ? 'No entries for this job yet.' : 'No entries yet.'}{#if a.can_edit}{' '}Write down what you do and find, step by step: it helps the next time, and others.{/if}</p>
	{/if}
</section>

<DrawingEditor bind:open={drawing} title={drawingTitle} start={drawingStart} field={a.field === 'vehicle' ? 'vehicle' : 'electronics'} vehicleType={a.vehicle_type} onsave={saveDrawing} />
