<!--
  Writing a logbook entry: one place, always open.
    Notes *                                   Draft saved · 22:07
    [ what was done or found, line by line… ]
    [photos]
    ▸ More: status → Testing · 2 parts            (closed until wanted)
    [🕒 Add time] [Photos]                        [Save]
  Notes is a draft while it is written (the item's people see it as in
  progress): saved on the server a moment after typing stops (and on this
  device at once), its photos kept with it as they are added (without a
  connection: on this device until there is one, lib/outbox); any device
  can go on with it, New entry lists it. Add time puts the time at the
  cursor ("22:31 "), for notes taken as the work goes. More holds the
  job and the time spent, status (repairs, projects; not set = no change),
  parts used, parts needed and tools. Save posts it to the logbook and ends the draft. Used on the
  item's page and on the workshop's Logbook (which names the item with
  asset_id). Posts to `action`.
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import { MAX_ENTRY_ATTACHMENTS, MAX_ENTRY_PARTS, MAX_ENTRY_PHOTOS } from '#lib/limits.js';
	import { grow } from '#lib/client/autogrow.js';
	import { enhance } from '$app/forms';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { afterNavigate } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import PartsPicker from '#lib/components/parts-picker.svelte';
	import PickedParts from '#lib/components/picked-parts.svelte';
	import UsedParts from '#lib/components/used-parts.svelte';
	import type { PickedPart } from '#lib/picked-parts.js';
	import ToolsPicker, { type PickedTool } from '#lib/components/tools-picker.svelte';
	import PickedTools from '#lib/components/picked-tools.svelte';
	import WaitingPhotos from '#lib/components/waiting-photos.svelte';
	import { outbox } from '#lib/outbox/outbox.svelte.js';
	import LogPhotoUploader, { type LogUpload } from '#lib/components/log-photo-uploader.svelte';
	import LogAttachmentUploader, { type LogAttachmentUpload } from '#lib/components/log-attachment-uploader.svelte';
	import QuillEditor from '#lib/components/quill-editor.svelte';
	import DrawingEditor from '#lib/components/drawing-editor.svelte';
	import HideParts from '#lib/components/hide-parts.svelte';
	import { fetchOr } from '#lib/client/upload.js';
	import { keepText, keptText, letGo, letGoOther, type Kept } from '#lib/client/kept-text.js';
	import KeptText from '#lib/components/kept-text.svelte';
	import { imageStart, sceneStart, uploadTo } from '#lib/drawing/upload.js';
	import { captionFor } from '#lib/vehicle/marks.js';
	import type { DrawingResult, DrawingStart } from '#lib/drawing/excalidraw-mount.js';
	import StatusPicker from '#lib/components/status-picker.svelte';
	import EntryJobFields from '#lib/components/entry-job-fields.svelte';
	import OdometerField from '#lib/components/vehicle/odometer-field.svelte';
	import EntryHeadingFields from '#lib/components/entry-heading-fields.svelte';
	import { OUTCOMES } from '#lib/outcomes.js';
	import { hoursText, minutesOf } from '#lib/jobs.js';
	import { itemWord, statusesFor, statusLabel, statusTitle } from '#lib/assets.js';
	import { distanceText, parseOdometer, type Distance } from '#lib/vehicle/types.js';
	import type { BomLine, Job, LogDraft, LogPhoto } from '#lib/server/api.js';
	import { examplesOf, showExamplesOf } from '#lib/examples.js';

	type Item = { id: number; kind: string; field?: string; /** a vehicle's: what it is, what its odometer counts and showed last */ vehicle_type?: string; distance_unit?: string; odometer?: Distance & { on: string }; name?: string; status?: string; workshop?: { slug: string }; bom?: BomLine[]; jobs?: Job[] };
	let {
		asset: a,
		form,
		action = '?/addLog',
		assetIdField = false,
		draft,
		job = 0,
		onsaved
	}: {
		asset: Item;
		form: Record<string, unknown> | null;
		action?: string;
		/** send asset_id (a page for several items) */
		assetIdField?: boolean;
		/** one's open draft on the item: its text, status and photos */
		draft?: LogDraft;
		/** the job whose entries are shown: a new one starts in it */
		job?: number;
		onsaved?: () => void;
	} = $props();

	showExamplesOf(() => a.field);
	const eg = $derived(examplesOf(a.field));

	let picked = $state<PickedPart[]>([]); // parts used
	let pickedTools = $state<PickedTool[]>([]);
	let pickedNeeded = $state<PickedPart[]>([]); // parts found needed (repairs, projects)
	const withNeeded = $derived(!!a.workshop && !!a.bom);
	let newUploads = $state<LogUpload[]>([]); // photos, when there is no workshop to keep a draft in
	let attachmentUploads = $state<LogAttachmentUpload[]>([]);
	let attachmentUploader: LogAttachmentUploader | undefined = $state();
	let adding = $state(false);
	const kindName = $derived(itemWord(a.kind, a.vehicle_type));
	const statuses = $derived(statusesFor(a.kind, a.vehicle_type));
	const rowButton = 'h-9 w-24 shrink-0 justify-center px-2 text-sm';
	const MAX_PHOTOS = MAX_ENTRY_PHOTOS;

	// ---- the draft ----------------------------------------------------------------
	let bodyText = $state('');
	let statusValue = $state('');
	let title = $state('');
	let workedOn = $state(''); // the day of the work; '' today
	let milestone = $state(false);
	// Repairs and projects: the job it was for, whether that finishes it, the time it took.
	let jobId = $state(0);
	let finishedJob = $state(false);
	let spentHours = $state<string | number>('');
	let spentMinutes = $state<string | number>('');
	const spent = $derived(Math.max(0, minutesOf(spentHours, spentMinutes)));
	// Vehicles: what the odometer showed, as typed.
	let odometer = $state('');
	let odometerUnit = $state('km');
	const odometerValue = $derived(((v) => (Number.isNaN(v) ? null : v))(parseOdometer(odometer)));
	// Parts to pick from first: those this job needs, else all the item needs.
	const neededParts = $derived.by(() => {
		const own = (a.bom ?? []).filter((l) => l.job_id === jobId);
		return jobId && own.length ? own : (a.bom ?? []);
	});
	const jobName = $derived(a.jobs?.find((j) => j.id === jobId)?.name ?? '');
	// What the server keeps of it, to tell whether anything changed.
	const draftBody = () => ({ body: bodyText, status: statusValue, title, worked_on: workedOn, milestone, job_id: jobId, finished_job: !!jobId && finishedJob, minutes: spent, ...(odometerValue === null ? {} : { odometer: { value: odometerValue, unit: odometerUnit } }) });
	let outcome = $state(''); // with the status Done: how the repair ended
	let draftId = $state(0);
	let savedAt = $state('');
	let savingDraft = $state(false);
	let unsaved = $state(false); // the last try did not reach the server
	let lastSaved = '';
	// What the server does not have yet is on this device too, for whoever wrote it.
	const storeKey = $derived(`a09f:entry:${page.data.me?.user_id ?? 0}:${a.id}`);
	let serverText = ''; // the text the server has
	let other = $state<Kept<ReturnType<typeof draftBody>> | undefined>();
	let mounted = $state(false);
	let formEl: HTMLFormElement | undefined = $state();
	let bodyEl: QuillEditor | undefined = $state();
	let moreOpen = $state(false);

	// Its photos, kept on the server with it (a note each, without text).
	type DraftPhoto = { id: number; photo: LogPhoto; caption: string };
	let photos = $state<DraftPhoto[]>([]);
	/** in the outbox: being sent, or waiting for a connection */
	const waiting = $derived(a.workshop ? outbox.mine.filter((p) => p.place.kind === 'item' && p.place.item === a.id) : []);
	const waitingToGo = $derived(waiting.filter((p) => !p.problem).length);
	let fileInput: HTMLInputElement | undefined = $state();
	const busy = $derived(waitingToGo > 0 || newUploads.some((u) => !u.key && !u.error) || attachmentUploads.some((u) => !u.key && !u.error));

	onMount(() => {
		mounted = true;
		draftId = draft?.id ?? 0;
		bodyText = draft?.body ?? '';
		statusValue = draft?.status ?? '';
		photos = (draft?.notes ?? []).filter((n) => n.photo).map((n) => ({ id: n.id, photo: n.photo!, caption: n.body }));
		title = draft?.title ?? '';
		workedOn = draft?.worked_on ?? '';
		milestone = !!draft?.milestone;
		const write = page.url.searchParams.get('write') === '1';
		jobId = (write && job) || draft?.job_id || job;
		finishedJob = !!draft?.finished_job && jobId === draft.job_id;
		spentHours = draft?.minutes ? Math.floor(draft.minutes / 60) || '' : '';
		spentMinutes = draft?.minutes ? draft.minutes % 60 || '' : '';
		odometer = draft?.odometer ? String(draft.odometer.value) : '';
		odometerUnit = draft?.odometer?.unit ?? a.distance_unit ?? 'km';
		// A job chosen by where it was opened from is not worth a draft yet.
		lastSaved = JSON.stringify(draftBody());
		serverText = bodyText;
		if (draft) savedAt = draft.updated_at;
		letGo(`a09f:entry:${a.id}`); // how it was kept before
		const kept = keptText<ReturnType<typeof draftBody>>(storeKey, bodyText);
		other = kept.other;
		if (kept.mine) fillIn(kept.mine);
		moreOpen = !!(draft?.status || title || workedOn || milestone || jobId || spent || odometer);
		// From New entry (?write=1): the form in view, the cursor at the end of the text.
		if (page.url.searchParams.get('write') === '1' && !assetIdField) focusNotes();
	});
	// The form in view and the cursor at the end of Notes, ready to type: once
	// the page has settled (after the jump to #log-entry-form), and again when
	// the same page is opened anew from New entry.
	function focusNotes() {
		const go = () => {
			formEl?.scrollIntoView({ block: 'start' });
			bodyEl?.focus();
		};
		requestAnimationFrame(() => setTimeout(go, 60));
	}
	afterNavigate(({ from }) => {
		if (from && page.url.searchParams.get('write') === '1' && !assetIdField) focusNotes();
	});
	/** Put a kept version in the form. */
	function fillIn(b: ReturnType<typeof draftBody>) {
		bodyText = b.body;
		statusValue = b.status;
		title = b.title;
		workedOn = b.worked_on;
		milestone = b.milestone;
		jobId = a.jobs?.some((j) => j.id === b.job_id) ? b.job_id : 0;
		finishedJob = b.finished_job && !!jobId;
		spentHours = Math.floor(b.minutes / 60) || '';
		spentMinutes = b.minutes % 60 || '';
		odometer = b.odometer ? String(b.odometer.value) : '';
		if (b.odometer) odometerUnit = b.odometer.unit;
	}
	function useOther() {
		if (other) fillIn(other.now);
		bodyEl?.reset(bodyText);
		dropOther();
	}
	function dropOther() {
		other = undefined;
		letGoOther(storeKey);
	}
	$effect(() => {
		const now = draftBody();
		if (!mounted) return;
		if (JSON.stringify(now) === lastSaved) letGo(storeKey);
		else keepText(storeKey, now, serverText);
	});
	async function saveDraft() {
		const now = JSON.stringify(draftBody());
		if (now === lastSaved) return;
		savingDraft = true;
		try {
			const res = await fetchOr(`/w/${a.workshop?.slug}/inventory/${a.id}/draft`, {
				method: 'PUT',
				headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
				body: now
			});
			const d = (await res.json().catch(() => ({}))) as { id?: number; updated_at?: string };
			if (!res.ok) {
				// Kept on this device meanwhile: again in a while, when the
				// connection is back, or with the next change.
				unsaved = true;
				clearTimeout(autosave);
				if (res.status >= 500) autosave = setTimeout(saveDraft, 30_000);
				return;
			}
			lastSaved = now;
			serverText = (JSON.parse(now) as { body: string }).body;
			if (JSON.stringify(draftBody()) === now) letGo(storeKey);
			unsaved = false;
			if (d.id !== undefined && !(d.id === 0 && photos.length)) draftId = d.id;
			savedAt = d.updated_at ?? '';
		} finally {
			savingDraft = false;
		}
	}
	let autosave: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		void bodyText;
		void statusValue;
		void title;
		void workedOn;
		void milestone;
		void [jobId, finishedJob, spent, odometerValue, odometerUnit];
		if (!mounted || !a.workshop) return;
		clearTimeout(autosave);
		autosave = setTimeout(() => saveDraft(), 1500);
		return () => clearTimeout(autosave);
	});
	const hhmm = (d: Date) => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });

	// Add time: "22:31 " at the cursor, on a line of its own if the line has text.
	function addTime() {
		const stamp = `${hhmm(new Date())} `;
		bodyText = bodyText ? `${bodyText}\n${stamp}` : stamp;
	}

	// Photos: into the outbox, which sends them on and keeps them with the draft.
	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	async function addPhotos() {
		const files = Array.from(fileInput?.files ?? []);
		if (fileInput) fileInput.value = '';
		const room = MAX_PHOTOS - photos.length - waiting.length;
		if (files.length > room) toast.error(room > 0 ? `You can add ${room} more photo${room === 1 ? '' : 's'} (at most ${MAX_PHOTOS}).` : `An entry can have ${MAX_PHOTOS} photos.`);
		if (room <= 0 || !a.workshop) return;
		const refused = await outbox.add(files.slice(0, room), { kind: 'item', slug: a.workshop.slug, item: a.id, name: a.name ?? 'your entry' });
		for (const why of refused) toast.error(why);
	}
	$effect(() =>
		outbox.listen(
			(p) => p.kind === 'item' && p.item === a.id,
			(n) => {
				if (!n.photo || photos.some((p) => p.id === n.id)) return;
				photos.push({ id: n.id, photo: n.photo, caption: n.body });
				savedCaption.set(n.id, n.body);
				draftId = n.draft_id;
			}
		)
	);
	// A photo's caption: kept as it is typed (when the field is left).
	const savedCaption = new Map<number, string>();
	async function saveCaption(p: DraftPhoto) {
		const caption = p.caption.trim();
		if ((savedCaption.get(p.id) ?? p.photo.caption ?? '') === caption) return;
		const res = await fetchOr(`/w/${a.workshop?.slug}/inventory/${a.id}/draft-photo?id=${p.id}`, {
			method: 'PATCH',
			headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
			body: JSON.stringify({ caption })
		});
		if (res.ok) savedCaption.set(p.id, caption);
		else toast.error(((await res.json().catch(() => ({}))) as { message?: string }).message ?? 'The caption was not saved. Please try again.');
	}

	// The order the photos go into the entry: ↑ ↓, or dragging (with a mouse).
	async function movePhoto(from: number, to: number) {
		if (to < 0 || to >= photos.length || from === to) return;
		const before = photos;
		const list = [...photos];
		const [it] = list.splice(from, 1);
		list.splice(to, 0, it);
		photos = list;
		const res = await fetchOr(`/w/${a.workshop?.slug}/inventory/${a.id}/draft-photo`, {
			method: 'PUT',
			headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
			body: JSON.stringify({ ids: list.map((p) => p.id) })
		});
		if (!res.ok) {
			photos = before;
			toast.error('The order was not saved. Please try again.');
		}
	}
	let dragFrom = $state<number | null>(null);
	let dragOver = $state<number | null>(null);

	// Drawings (Excalidraw): a sketch, or a photo drawn on, kept with the draft like a photo.
	let drawing = $state(false);
	let drawingTitle = $state('Drawing');
	let drawingStart = $state<DrawingStart | (() => Promise<DrawingStart>) | null>(null);
	let replacing: DraftPhoto | null = null; // a drawing changed: the new one takes its place
	function draw(from?: DraftPhoto) {
		replacing = from?.photo.scene ? from : null;
		drawingTitle = !from ? 'New drawing' : from.photo.scene ? 'Edit drawing' : 'Draw on the photo';
		drawingStart = !from ? null : from.photo.scene ? () => sceneStart(`/notes/${from.id}/scene`) : () => imageStart(`/notes/${from.id}/image`);
		drawing = true;
	}
	async function saveDrawing(r: DrawingResult) {
		const item = `/w/${a.workshop?.slug}/inventory/${a.id}`;
		const upload = { 'content-type': 'application/json', 'x-a09f-upload': '1' };
		const [photoKey, sceneKey] = await Promise.all([uploadTo(`${item}/log-photos`, r.png, upload), uploadTo(`${item}/log-scenes`, r.scene, upload)]);
		// What was marked on a vehicle is its caption, until one writes one.
		const caption = captionFor(replacing?.caption ?? '', r.marks);
		const res = await fetchOr(`${item}/draft-photo`, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' },
			body: JSON.stringify({ photo_key: photoKey, scene_key: sceneKey, caption })
		});
		const n = (await res.json().catch(() => ({}))) as { id?: number; draft_id?: number; photo?: LogPhoto; message?: string };
		if (!res.ok || !n.photo || !n.id) throw new Error(n.message ?? 'The drawing was not kept.');
		if (n.draft_id) draftId = n.draft_id;
		const added: DraftPhoto = { id: n.id, photo: n.photo, caption };
		savedCaption.set(n.id, caption);
		const old = replacing;
		const at = old ? photos.findIndex((x) => x.id === old.id) : -1;
		if (old && at >= 0) {
			photos = [...photos.slice(0, at), added, ...photos.slice(at + 1)];
			await fetchOr(`${item}/draft-photo?id=${old.id}`, { method: 'DELETE', headers: { 'x-a09f-draft': '1' } });
			await fetchOr(`${item}/draft-photo`, { method: 'PUT', headers: { 'content-type': 'application/json', 'x-a09f-draft': '1' }, body: JSON.stringify({ ids: photos.map((x) => x.id) }) });
		} else photos.push(added);
		toast.success(old ? 'Drawing updated.' : 'Drawing added.');
	}

	let removing = $state<DraftPhoto | null>(null);
	async function removePhoto() {
		const p = removing;
		removing = null;
		if (!p) return;
		const res = await fetchOr(`/w/${a.workshop?.slug}/inventory/${a.id}/draft-photo?id=${p.id}`, { method: 'DELETE', headers: { 'x-a09f-draft': '1' } });
		if (res.ok) photos = photos.filter((x) => x.id !== p.id);
		else toast.error('The photo was not removed. Please try again.');
	}

	// Discard: the draft, its text and photos, gone (asks first).
	let discarding = $state(false);
	async function discard() {
		discarding = false;
		clearTimeout(autosave);
		if (draftId) {
			const res = await fetchOr(`/w/${a.workshop?.slug}/inventory/${a.id}/discard?id=${draftId}`, { method: 'DELETE', headers: { 'x-a09f-draft': '1' } });
			if (!res.ok && res.status !== 404) {
				toast.error(((await res.json().catch(() => ({}))) as { message?: string }).message ?? 'It was not discarded. Please try again.');
				return;
			}
		}
		for (const p of waiting) await outbox.remove(p.id);
		reset();
		toast.success('Draft discarded.');
	}
	function reset() {
		bodyText = '';
		bodyEl?.reset('');
		statusValue = title = workedOn = outcome = '';
		milestone = finishedJob = false;
		spentHours = spentMinutes = odometer = '';
		jobId = job; // the next one is likely for the same job, when its entries are shown
		draftId = 0;
		savedAt = '';
		lastSaved = JSON.stringify(draftBody());
		serverText = '';
		unsaved = false;
		if (mounted) letGo(storeKey);
		photos = [];
		picked = [];
		pickedTools = [];
		pickedNeeded = [];
		newUploads = [];
		attachmentUploads = [];
		moreOpen = false;
	}

	// What More holds, in a few words.
	const moreSummary = $derived(
		[
			jobName ? `${jobName}${finishedJob ? ' (finished)' : ''}` : '',
			spent ? hoursText(spent) : '',
			odometerValue !== null ? distanceText({ value: odometerValue, unit: odometerUnit as Distance['unit'] }) : '',
			title.trim() ? `“${title.trim()}”` : '',
			workedOn ? `done on ${new Date(`${workedOn}T12:00`).toLocaleDateString('en-US', { day: 'numeric', month: 'short', year: 'numeric' })}` : '',
			milestone ? 'milestone' : '',
			statusValue ? `status → ${statusLabel(statusValue)}` : '',
			picked.length ? `${picked.length} ${picked.length === 1 ? 'part' : 'parts'} used` : '',
			pickedNeeded.length ? `${pickedNeeded.length} needed` : '',
			pickedTools.length ? `${pickedTools.length} ${pickedTools.length === 1 ? 'tool' : 'tools'}` : ''
		]
			.filter(Boolean)
			.join(' · ')
	);
	const moreLabel = $derived(
		[a.jobs?.length ? 'job' : '', a.jobs ? 'time spent' : '', a.vehicle_type ? 'odometer' : '', 'title, date', statuses.length ? statusTitle(a.kind).toLowerCase() : '', a.workshop ? 'parts used' : '', withNeeded ? 'parts needed' : '', a.workshop ? 'tools' : '']
			.filter(Boolean)
			.join(', ')
	);
	const textareaClass =
		'border-input focus-visible:ring-ring/50 bg-background w-full resize-none overflow-hidden rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none';
</script>

<svelte:window ononline={() => mounted && a.workshop && saveDraft()} />

<form
	bind:this={formEl}
	id="log-entry-form"
	method="POST"
	{action}
	use:enhance={() => {
		adding = true;
		return async ({ result, update }) => {
			const ok = result.type === 'success' || result.type === 'redirect';
			if (result.type === 'error') {
				// Not an error page in its place: what was written is still here.
				adding = false;
				toast.error(navigator.onLine ? 'It was not saved: a09f did not answer. What you wrote is still here. Please try again.' : 'No connection. What you wrote is still here: save it when you are connected again.');
				return;
			}
			if (ok) {
				clearTimeout(autosave);
				reset();
			}
			await update({ reset: ok });
			adding = false;
			if (ok) onsaved?.();
		};
	}}
	class="bg-muted/40 scroll-mt-24 space-y-3 rounded-lg border p-4"
>
	{#if assetIdField}<input type="hidden" name="asset_id" value={a.id} />{/if}
	<!-- The draft this entry ends (its photos join it). -->
	{#if draftId}<input type="hidden" name="draft_id" value={draftId} />{/if}
	{#if form?.logError && !form?.logId}<Alert variant="destructive"><AlertDescription>{form.logError}</AlertDescription></Alert>{/if}

	<div class="space-y-1.5">
		<div class="flex items-baseline justify-between gap-2">
			<Label for="log-body" class="text-base">Notes <span class="text-destructive">*</span></Label>
			{#if a.workshop}<span class="text-muted-foreground text-xs" aria-live="polite">{savingDraft ? 'Saving draft…' : unsaved ? 'Kept on this device, not saved yet' : savedAt ? `Draft saved · ${hhmm(new Date(savedAt))}` : ''}</span>{/if}
		</div>
		{#if other}<KeptText text={other.now.body} at={other.at} onuse={useOther} onremove={dropOther} />{/if}
		<QuillEditor
			id="log-body"
			name="body"
			bind:this={bodyEl}
			bind:value={bodyText}
			maxlength={20000}
			required={!title.trim() && !photos.length && !newUploads.some((u) => u.key) && !attachmentUploads.some((u) => u.key) && odometerValue === null}
			placeholder={a.vehicle_type ? 'What did you do or find? Left sill cut out: the inner sill is rusted through too.' : ({ device: 'What did you do or find? Replaced C12 and C13. Hum gone, FM still weak.', project: 'What did you do or find? Wired the DHT22 to D2: reads 23.5 °C.', tool: 'What did you do or find? Calibrated against the reference.' }[a.kind] ?? 'What did you do or find?')}
		/>
		<p class="text-muted-foreground text-xs">
			{#if a.workshop}Saved as a draft while you write: come back to it any time.{/if}{#if a.kind === 'project' && !a.vehicle_type}{' '}Code: put it between two lines of ```.{/if}
		</p>
	</div>

	<!-- The photos, kept with the draft as they are added. -->
	{#if a.workshop}
		{#if photos.length}
				<!-- One row each: the photo, its caption, ↑ ↓, Remove. The first goes first in the entry. -->
				<ol class="divide-y rounded-lg border" aria-label="Photos of this entry, in order">
					{#each photos as p, i (p.id)}
						<li
							class="flex items-start gap-2 p-2 sm:gap-3 {dragOver === i && dragFrom !== null && dragFrom !== i ? 'bg-primary/10' : ''} {dragFrom === i ? 'opacity-50' : ''}"
							draggable="true"
							ondragstart={(e) => {
								dragFrom = i;
								if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
							}}
							ondragover={(e) => {
								if (dragFrom === null) return;
								e.preventDefault();
								dragOver = i;
							}}
							ondrop={(e) => {
								if (dragFrom === null) return;
								e.preventDefault();
								movePhoto(dragFrom, i);
								dragFrom = dragOver = null;
							}}
							ondragend={() => (dragFrom = dragOver = null)}
						>
							<span class="text-muted-foreground hidden cursor-grab self-center sm:block" aria-hidden="true"><Icon.DragHandle class="size-5" /></span>
							<img src={smallUrl(p.photo.thumb_url)} alt="" class="size-16 shrink-0 rounded-md border sm:size-20 {p.photo.scene ? 'bg-white object-contain' : 'bg-muted object-cover'}" />
							<div class="min-w-0 flex-1 space-y-1">
								<label for={`draft-caption-${p.id}`} class="sr-only">Caption for photo {i + 1}</label>
								<!-- Grows with its text; Enter starts a new line. Saved on leaving the box, or Ctrl/⌘+Enter. -->
								<Textarea
									id={`draft-caption-${p.id}`}
									bind:value={p.caption}
									onblur={() => saveCaption(p)}
									onkeydown={(e: KeyboardEvent) => e.key === 'Enter' && (e.ctrlKey || e.metaKey) && (e.preventDefault(), saveCaption(p))}
									maxlength={500}
									placeholder={`Caption (optional): ${eg.caption}`}
									rows={1} class="min-h-10 resize-none py-2 text-base"
								/>
								<div class="flex flex-wrap items-center gap-1">
									<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" disabled={i === 0} onclick={() => movePhoto(i, i - 1)} aria-label={`Move photo ${i + 1} up`}><Icon.MoveUp class="size-4" aria-hidden="true" /> Up</Button>
									<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" disabled={i === photos.length - 1} onclick={() => movePhoto(i, i + 1)} aria-label={`Move photo ${i + 1} down`}><Icon.MoveDown class="size-4" aria-hidden="true" /> Down</Button>
									<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" onclick={() => draw(p)}>
										{#if p.photo.scene}<Icon.Draw class="size-4" aria-hidden="true" /> Edit drawing{:else}<Icon.Annotate class="size-4" aria-hidden="true" /> Draw on{/if}
									</Button>
									<HideParts photo={p.photo} onhidden={(now) => (p.photo = { ...p.photo, ...now, scene: false })} />
									<Button type="button" variant="ghost" class="text-destructive ml-auto h-8 gap-1 px-2 text-sm" onclick={() => (removing = p)}><Icon.Delete class="size-4" aria-hidden="true" /> Remove</Button>
								</div>
							</div>
						</li>
					{/each}
				</ol>
			{/if}
		<WaitingPhotos photos={waiting} />
		<input bind:this={fileInput} type="file" accept={TYPES.join(',')} multiple class="sr-only" tabindex="-1" onchange={addPhotos} />
	{:else}
		<LogPhotoUploader slug="" assetId={a.id} bind:uploads={newUploads} buttonClass={rowButton} buttonLabel="Add" empty="" />
	{/if}

	<LogAttachmentUploader bind:this={attachmentUploader} slug={a.workshop?.slug ?? ''} assetId={a.id} bind:uploads={attachmentUploads} showHeader={false} inputId={`log-attachment-input-${a.id}`} />

	<!-- More: what else the entry records, out of the way until wanted. -->
	{#if moreLabel}
		<details class="group bg-background/60 rounded-lg border" bind:open={moreOpen}>
			<summary class="flex cursor-pointer list-none items-center gap-2 px-3 py-2.5 text-sm [&::-webkit-details-marker]:hidden">
				<Icon.Expand class="text-muted-foreground size-4 shrink-0 -rotate-90 transition-transform group-open:rotate-0" aria-hidden="true" />
				<span class="font-medium">More</span>
				<span class="text-muted-foreground min-w-0 truncate">{moreSummary || moreLabel}</span>
			</summary>
			<div class="space-y-3 border-t px-3 pt-2 pb-3">
				{#if a.jobs}<EntryJobFields id="new" jobs={a.jobs} bind:job={jobId} bind:finished={finishedJob} bind:hours={spentHours} bind:minutes={spentMinutes} />{/if}
				{#if a.vehicle_type}<OdometerField id="entry" bind:value={odometer} bind:unit={odometerUnit} last={a.odometer} day={workedOn} />{/if}
				<EntryHeadingFields id="new" bind:title bind:workedOn bind:milestone />
				{#if statuses.length}
					<StatusPicker {statuses} title={statusTitle(a.kind)} current={a.status ?? ''} value={draft?.status ?? ''} buttonClass={rowButton} onchange={(v) => (statusValue = v)} />
				{/if}
				{#if a.kind === 'device' && statusValue === 'done'}
					<div class="space-y-1.5">
						<Label for="log-outcome" class="text-base" optional>How did it end?</Label>
						<select id="log-outcome" name="outcome" bind:value={outcome} class="border-input bg-background h-11 w-full rounded-md border px-3 text-base">
							<option value="">Not recorded yet</option>
							{#each OUTCOMES as o (o.value)}<option value={o.value}>{o.label}: {o.hint.toLowerCase()}</option>{/each}
						</select>
						{#if outcome && outcome !== 'fixed'}
							<Label for="log-outcome-reason" class="text-base" optional>{outcome === 'partly_fixed' ? 'What is left' : 'Why not'}</Label>
							<Textarea id="log-outcome-reason" name="outcome_reason" maxlength={1000} rows={1} class="min-h-10 resize-none py-2 text-base" />
						{/if}
					</div>
				{/if}
				{#if a.workshop}
					<div class="space-y-2">
						<div class="flex items-center justify-between gap-2">
							<Label for="parts-select" class="text-base" optional>Parts used</Label>
							<PartsPicker slug={a.workshop.slug} bind:picked buttonClass={rowButton} buttonLabel="Add" field={a.field} needed={neededParts} job={a.kind === 'project' ? 'project' : 'repair'} max={MAX_ENTRY_PARTS} />
						</div>
						{#if !picked.length}<p class="text-muted-foreground text-sm">The ones you pick come off the stock. Say where each went and what came out.</p>{/if}
						<UsedParts bind:picked />
					</div>
					{#if withNeeded}
						<div class="space-y-2">
							<div class="flex items-center justify-between gap-2">
								<Label for="needed-select" class="text-base" optional>Parts needed</Label>
								<PartsPicker slug={a.workshop.slug} field={a.field} bind:picked={pickedNeeded} buttonId="needed-select" buttonClass={rowButton} buttonLabel="Add" purpose="needed" />
							</div>
							{#if !pickedNeeded.length}<p class="text-muted-foreground text-sm">Found broken or missing: they go onto its parts needed, and the shopping list.</p>{/if}
							<PickedParts bind:picked={pickedNeeded} field="needed" where />
						</div>
					{/if}
					<div class="space-y-2">
						<div class="flex items-center justify-between gap-2">
							<Label for="tools-select" class="text-base" optional>Tools used</Label>
							<ToolsPicker slug={a.workshop.slug} self={a.id} field={a.field} bind:picked={pickedTools} buttonClass={rowButton} buttonLabel="Select" />
						</div>
						{#if !pickedTools.length}<p class="text-muted-foreground text-sm">Each tool you pick keeps this job in its history.</p>{/if}
						<PickedTools bind:picked={pickedTools} />
					</div>
				{/if}
			</div>
		</details>
	{/if}

	<!-- [Add time] [Photos]                [Save] -->
	<div class="flex items-center justify-between gap-2">
		<div class="flex flex-wrap items-center gap-2">
			<Button type="button" variant="outline" class="hidden h-11 px-3 text-base" onclick={addTime} title="Put the time at the cursor">
				<Icon.Clock data-icon="inline-start" class="size-4" aria-hidden="true" /> Add time
			</Button>
			{#if a.workshop}
				<Button type="button" variant="outline" class="h-11 px-3 text-base" disabled={photos.length + waiting.length >= MAX_PHOTOS} onclick={() => fileInput?.click()}>
					<Icon.AddPhotos data-icon="inline-start" class="size-4" aria-hidden="true" /> Photos
				</Button>
				<Button type="button" variant="outline" class="h-11 px-3 text-base" disabled={photos.length + waiting.length >= MAX_PHOTOS} onclick={() => draw()} title={eg.drawing}>
					<Icon.Draw data-icon="inline-start" class="size-4" aria-hidden="true" /> {a.field === 'vehicle' ? 'Draw or mark' : 'Draw'}
				</Button>
			{/if}
			<Button type="button" variant="outline" class="h-11 px-3 text-base" disabled={attachmentUploads.length >= MAX_ENTRY_ATTACHMENTS} onclick={() => attachmentUploader?.openPicker()} title="Attach PDF, log, or other files">
				<Icon.Attachment data-icon="inline-start" class="size-4" aria-hidden="true" /> Attach
			</Button>
		</div>
		<Button type="submit" class="h-11 shrink-0 px-5 text-base" disabled={adding || busy} aria-live="polite">
			<Icon.Save data-icon="inline-start" class="size-5" aria-hidden="true" /> {adding ? 'Saving…' : busy ? (waitingToGo && outbox.state !== 'sending' ? 'Waiting…' : 'Uploading…') : 'Save'}
		</Button>
	</div>
	{#if waitingToGo && outbox.state !== 'sending' && outbox.state !== 'idle'}
		<p class="text-sm">Save the entry once its photos are sent. Until then the photos and what you wrote stay on this device.</p>
	{/if}
	<p class="text-muted-foreground flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
		<span class="inline-flex items-center gap-1"><Icon.Info class="size-3.5" aria-hidden="true" />Anyone who can see this {kindName} can read its logbook.</span>
		{#if draftId}<button type="button" class="text-destructive underline-offset-2 hover:underline" onclick={() => (discarding = true)}>Discard draft</button>{/if}
	</p>
</form>

<DrawingEditor bind:open={drawing} title={drawingTitle} start={drawingStart} field={a.field === 'vehicle' ? 'vehicle' : 'electronics'} vehicleType={a.vehicle_type} onsave={saveDrawing} />

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off the entry you are writing.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={removePhoto}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={discarding}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Discard this draft?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">Its notes and photos are removed and nothing goes into the logbook. This cannot be undone.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={discard}><Icon.Delete class="size-5" aria-hidden="true" />Discard</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
