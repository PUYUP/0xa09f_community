<!--
  A quick log: a logbook entry started before choosing what it is about.
  Its author writes (saved as typed) and adds photos (camera or files;
  without a connection they wait on the device, lib/outbox) and
  drawings (a sketch, or a photo drawn on: Excalidraw) here,
  straight away; "Assign to…" files it under a repair, project or tool when
  there is time: it becomes the author's draft there, to finish and post.
  The workshop's other people see it and may assign it too.
-->
<script lang="ts">
	import { beforeNavigate, goto, invalidate } from '$app/navigation';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import Seo from '#lib/components/seo.svelte';
	import QuillEditor from '#lib/components/quill-editor.svelte';
	import RichText from '#lib/components/rich-text.svelte';
	import PersonAvatar from '#lib/components/person-avatar.svelte';
	import WaitingPhotos from '#lib/components/waiting-photos.svelte';
	import { outbox } from '#lib/outbox/outbox.svelte.js';
	import EntryTargetPicker from '#lib/components/entry-target-picker.svelte';
	import DrawingEditor from '#lib/components/drawing-editor.svelte';
	import HideParts from '#lib/components/hide-parts.svelte';
	import { fetchOr, noAnswer } from '#lib/client/upload.js';
	import { keepText, keptText, letGo, letGoOther, type Kept } from '#lib/client/kept-text.js';
	import KeptText from '#lib/components/kept-text.svelte';
	import { imageStart, sceneStart, uploadTo } from '#lib/drawing/upload.js';
	import { captionFor } from '#lib/vehicle/marks.js';
	import type { DrawingResult, DrawingStart } from '#lib/drawing/excalidraw-mount.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Icon from '#lib/icons.js';
	import { smallUrl } from '#lib/photo-sizes.js';
	import { itemHref } from '#lib/assets.js';
	import { timeAgo } from '#lib/format.js';
	import type { DraftNote } from '#lib/server/api.js';
	import type { PageProps } from './$types';
	import { examplesOf } from '#lib/examples.js';
	import { vehiclesOnly, worksOnBoth } from '#lib/fields.js';

	let { data }: PageProps = $props();
	const w = $derived(data.workshop);
	const q = $derived(data.quickLog);
	const base = $derived(`/w/${w.slug}/unfinished/${q.id}`);
	const headers = { 'content-type': 'application/json', 'x-a09f-draft': '1' };

	// ---- its text, saved as it is typed --------------------------------------------------
	// svelte-ignore state_referenced_locally
	let body = $state(q.body);
	// svelte-ignore state_referenced_locally
	let lastSaved = q.body;
	let saving = $state(false);
	let saveError = $state('');
	let savedAt = $state<Date | null>(null);
	let unsaved = $state(false); // no connection: kept on this device until there is one
	const storeKey = $derived(`a09f:quick:${page.data.me?.user_id ?? 0}:${q.id}`);
	let other = $state<Kept | undefined>();
	let editor: QuillEditor | undefined = $state();
	let mounted = $state(false);
	function lookForKept() {
		if (!q.can_edit) return;
		const kept = keptText(storeKey, q.body);
		other = kept.other;
		if (kept.mine && kept.mine.body !== body) {
			body = kept.mine.body;
			editor?.reset(body);
		}
	}
	onMount(() => {
		lookForKept();
		mounted = true;
	});
	$effect(() => {
		if (!mounted || !q.can_edit) return;
		if (body === lastSaved) letGo(storeKey);
		else keepText(storeKey, { body }, lastSaved);
	});
	function useOther() {
		if (other) editor?.reset((body = other.now.body));
		dropOther();
	}
	function dropOther() {
		other = undefined;
		letGoOther(storeKey);
	}
	async function save() {
		const now = body;
		if (now === lastSaved) return;
		const key = storeKey;
		saving = true;
		try {
			const res = await fetchOr(base, { method: 'PUT', headers, body: JSON.stringify({ body: now }) });
			const d = (await res.json().catch(() => ({}))) as { message?: string };
			unsaved = noAnswer(res) || res.status >= 500;
			if (unsaved) {
				saveError = '';
				clearTimeout(timer);
				timer = setTimeout(save, 30_000);
				return;
			}
			if (!res.ok) throw new Error(d.message ?? 'Not saved. Please try again.');
			lastSaved = now;
			if (body === now) letGo(key);
			savedAt = new Date();
			counted();
			saveError = '';
		} catch (e) {
			saveError = e instanceof Error ? e.message : String(e);
		} finally {
			saving = false;
		}
	}
	let timer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		void body;
		if (!q.can_edit) return;
		clearTimeout(timer);
		timer = setTimeout(save, 1000);
		return () => clearTimeout(timer);
	});
	// Leaving the page within the site: what is typed is saved first.
	beforeNavigate(() => {
		clearTimeout(timer);
		if (q.can_edit && body !== lastSaved) void save();
	});

	// The workshop's menu counts a quick log once it has something in it.
	let wasCounted = false;
	function counted() {
		if (wasCounted) return;
		wasCounted = true;
		void invalidate('app:workshop');
	}

	// ---- photos: into the outbox, which sends them on and keeps them with it -----------------
	// svelte-ignore state_referenced_locally
	let notes = $state<DraftNote[]>(q.notes);
	const photos = $derived(notes.filter((n) => n.photo));
	const lines = $derived(notes.filter((n) => !n.photo));
	const waiting = $derived(outbox.mine.filter((p) => p.place.kind === 'quick' && p.place.draft === q.id));
	$effect(() =>
		outbox.listen(
			(p) => p.kind === 'quick' && p.draft === q.id,
			(n) => {
				if (!n.photo || notes.some((x) => x.id === n.id)) return;
				notes.push(n);
				counted();
			}
		)
	);
	// Going straight to another quick log reuses this page: start from its values.
	// svelte-ignore state_referenced_locally
	let shownId = q.id;
	$effect.pre(() => {
		if (q.id === shownId) return;
		shownId = q.id;
		body = lastSaved = q.body;
		notes = q.notes;
		savedAt = null;
		saveError = '';
		unsaved = false;
		if (mounted) lookForKept();
	});
	let fileInput: HTMLInputElement | undefined = $state();
	let cameraInput: HTMLInputElement | undefined = $state();

	async function addFiles(input: HTMLInputElement | undefined) {
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		for (const why of await outbox.add(files, { kind: 'quick', slug: w.slug, draft: q.id, name: w.name })) toast.error(why);
	}

	// ---- drawings: a sketch, or a photo drawn on ----------------------------------------------
	let drawing = $state(false);
	let drawingTitle = $state('Drawing');
	let drawingStart = $state<DrawingStart | (() => Promise<DrawingStart>) | null>(null);
	let replacing: DraftNote | null = null; // a drawing changed: the old one goes
	function draw(from?: DraftNote) {
		replacing = from?.photo?.scene ? from : null;
		drawingTitle = !from ? 'New drawing' : from.photo?.scene ? 'Edit drawing' : 'Draw on the photo';
		drawingStart = !from ? null : from.photo?.scene ? () => sceneStart(`/notes/${from.id}/scene`) : () => imageStart(`/notes/${from.id}/image`);
		drawing = true;
	}
	async function saveDrawing(r: DrawingResult) {
		const [photoKey, sceneKey] = await Promise.all([uploadTo(`${base}/photos`, r.png), uploadTo(`${base}/scenes`, r.scene)]);
		const res = await fetchOr(`${base}/notes`, { method: 'POST', headers, body: JSON.stringify({ photo_key: photoKey, scene_key: sceneKey, body: captionFor(replacing?.body ?? '', r.marks) }) });
		const n = (await res.json().catch(() => ({}))) as DraftNote & { message?: string };
		if (!res.ok || !n.photo) throw new Error(n.message ?? 'The drawing was not kept.');
		const old = replacing;
		notes.push(n);
		counted();
		if (old) {
			await fetchOr(`${base}/notes?id=${old.id}`, { method: 'DELETE', headers });
			notes = notes.filter((x) => x.id !== old.id);
		}
		toast.success(old ? 'Drawing updated.' : 'Drawing added.');
	}

	let removing = $state<DraftNote | null>(null);
	async function removePhoto() {
		const n = removing;
		removing = null;
		if (!n) return;
		const res = await fetchOr(`${base}/notes?id=${n.id}`, { method: 'DELETE', headers });
		if (res.ok) {
			notes = notes.filter((x) => x.id !== n.id);
			toast.success('Photo removed.');
		} else toast.error('The photo was not removed. Please try again.');
	}

	// ---- assign it, or discard it --------------------------------------------------------
	let assigning = $state(false);
	async function assign(it: { id: number; kind: string; name: string }) {
		assigning = true;
		try {
			if (q.can_edit) await save();
			const res = await fetchOr(`${base}/assign`, { method: 'POST', headers, body: JSON.stringify({ asset_id: it.id }) });
			const d = (await res.json().catch(() => ({}))) as { mine?: boolean; message?: string };
			if (!res.ok) throw new Error(d.message ?? 'It was not assigned. Please try again.');
			if (d.mine) {
				toast.success(`Assigned to ${it.name}. Finish it and post it to the logbook.`);
				goto(`${itemHref(w.slug, it.kind, it.id)}?write=1#log-entry-form`);
			} else {
				toast.success(`Assigned to ${it.name}. ${q.author.name || '@' + q.author.handle} finishes it there.`);
				goto(`/w/${w.slug}/unfinished`, { invalidateAll: true });
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : String(e));
		} finally {
			assigning = false;
		}
	}

	let discarding = $state(false);
	async function discard() {
		discarding = false;
		const res = await fetchOr(base, { method: 'DELETE', headers });
		if (res.ok) {
			letGo(storeKey);
			letGoOther(storeKey);
			body = lastSaved; // nothing left to save
			for (const p of waiting) await outbox.remove(p.id);
			toast.success('Quick log discarded.');
			await goto(`/w/${w.slug}/unfinished`, { invalidateAll: true });
		} else toast.error(((await res.json().catch(() => ({}))) as { message?: string }).message ?? 'It was not discarded. Please try again.');
	}
</script>

<svelte:window ononline={() => q.can_edit && save()} />

<Seo title={`Quick log · ${w.name}`} description="A logbook entry not assigned to a repair or project yet." noindex />

<div class="space-y-5">
	<a href={`/w/${w.slug}/unfinished`} class="text-muted-foreground inline-flex items-center gap-1.5 text-base underline"><Icon.Back class="size-5" aria-hidden="true" />Unfinished logs</a>

	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="min-w-0 space-y-1">
			<h2 class="flex items-center gap-2 text-xl font-semibold sm:text-2xl"><Icon.QuickLog class="text-muted-foreground size-6" aria-hidden="true" />Quick log</h2>
			<p class="text-muted-foreground flex flex-wrap items-center gap-1.5 text-sm">
				<PersonAvatar person={q.author} class="size-5 text-[0.6rem]" />
				{q.mine ? 'You' : q.author.name || `@${q.author.handle}`} · started <time datetime={q.started_at}>{timeAgo(q.started_at)}</time>
				<span class="bg-muted rounded-full px-2 py-0.5 text-xs font-medium">Not assigned yet</span>
			</p>
		</div>
		{#if q.can_assign}
			<EntryTargetPicker
				slug={w.slug}
				repairs={data.bench.repairs}
				projects={data.bench.projects}
				label={assigning ? 'Assigning…' : 'Assign to…'}
				title="Where does it go?"
				busy={assigning}
				onchoose={assign}
			/>
		{/if}
	</div>

	{#if q.can_edit}
		<section class="space-y-2" aria-labelledby="ql-text">
			<div class="flex items-baseline justify-between gap-2">
				<label id="ql-text" for="quick-log-body" class="text-base font-medium">What did you find, measure or do? <span class="text-muted-foreground text-sm font-normal">(optional)</span></label>
				<span class="text-muted-foreground text-sm" aria-live="polite">{saving ? 'Saving…' : unsaved ? 'Kept on this device, not saved yet' : saveError ? '' : savedAt ? 'Saved' : ''}</span>
			</div>
			{#if other}<KeptText text={other.now.body} at={other.at} onuse={useOther} onremove={dropOther} />{/if}
			<QuillEditor id="quick-log-body" name="body" bind:this={editor} bind:value={body} maxlength={20000} minHeight="8rem" placeholder={`${examplesOf(vehiclesOnly(w.fields) ? 'vehicle' : '').note}…`} />
			{#if saveError}<p class="text-destructive text-sm" role="alert">{saveError}</p>{/if}
		</section>
	{:else if q.body}
		<section class="rounded-lg border p-3"><RichText text={q.body} embeds /></section>
	{/if}

	{#if lines.length}
		<ul class="text-muted-foreground space-y-1 text-sm">
			{#each lines as n (n.id)}<li>{n.body}</li>{/each}
		</ul>
	{/if}

	<section class="space-y-2" aria-labelledby="ql-photos">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<h3 id="ql-photos" class="text-base font-medium">Photos and drawings{#if photos.length}&nbsp;<span class="text-muted-foreground font-normal">{photos.length}</span>{/if}</h3>
			{#if q.can_edit}
				<div class="flex flex-wrap gap-2">
					<input bind:this={cameraInput} type="file" accept="image/*" capture="environment" class="sr-only" tabindex="-1" aria-hidden="true" onchange={() => addFiles(cameraInput)} />
					<input bind:this={fileInput} type="file" accept="image/png,image/jpeg,image/webp" multiple class="sr-only" tabindex="-1" aria-hidden="true" onchange={() => addFiles(fileInput)} />
					<Button type="button" variant="outline" class="h-11 text-base md:hidden" onclick={() => cameraInput?.click()}><Icon.Camera data-icon="inline-start" class="size-5" aria-hidden="true" /> Take photo</Button>
					<Button type="button" variant="outline" class="h-11 text-base" onclick={() => fileInput?.click()}><Icon.AddPhotos data-icon="inline-start" class="size-5" aria-hidden="true" /> Add photos</Button>
					<Button type="button" variant="outline" class="h-11 text-base" onclick={() => draw()}><Icon.Draw data-icon="inline-start" class="size-5" aria-hidden="true" /> Draw</Button>
				</div>
			{/if}
		</div>
		<WaitingPhotos photos={waiting} />
		{#if photos.length}
			<ul class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
				{#each photos as n (n.id)}
					<li class="space-y-1.5">
						<a href={n.photo!.url} target="_blank" rel="noopener" class="bg-muted relative block aspect-square overflow-hidden rounded-md border">
							<img src={smallUrl(n.photo!.thumb_url || n.photo!.url)} alt={n.body || (n.photo!.scene ? 'Drawing' : 'Photo')} class="size-full {n.photo!.scene ? 'bg-white object-contain' : 'object-cover'}" loading="lazy" />
							{#if n.photo!.scene}<span class="bg-background/90 absolute top-1 left-1 inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs font-medium"><Icon.Draw class="size-3" aria-hidden="true" />Drawing</span>{/if}
						</a>
						{#if q.can_edit}
							<div class="flex flex-wrap gap-1">
								<Button type="button" variant="outline" size="sm" class="h-9 flex-1 gap-1 px-2 text-sm" onclick={() => draw(n)}>
									{#if n.photo!.scene}<Icon.Draw class="size-4" aria-hidden="true" /> Edit{:else}<Icon.Annotate class="size-4" aria-hidden="true" /> Draw on{/if}
								</Button>
								<HideParts photo={n.photo!} variant="outline" class="h-9 flex-1 gap-1 px-2 text-sm" onhidden={(now) => (n.photo = { ...n.photo!, ...now, scene: false })} />
								<Button type="button" variant="outline" size="sm" class="text-destructive h-9 flex-1 gap-1 px-2 text-sm" onclick={() => (removing = n)} aria-label={n.photo!.scene ? 'Remove drawing' : 'Remove photo'}>
									<Icon.Delete class="size-4" aria-hidden="true" /> Remove
								</Button>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		{:else if !waiting.length}
			<p class="text-muted-foreground rounded-lg border border-dashed p-4 text-base">{q.can_edit ? `No photos yet. Take one of ${vehiclesOnly(w.fields) ? 'the part, the damage or the reading' : worksOnBoth(w.fields) ? 'the fault or the reading' : 'the board, the fault or the reading'}, or draw it.` : 'No photos.'}</p>
		{/if}
	</section>

	{#if q.can_edit}
		<div class="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
			<p class="text-muted-foreground text-sm">Saved as you go. Assign it when you know where it belongs.</p>
			<Button type="button" variant="outline" class="text-destructive h-11 text-base" onclick={() => (discarding = true)}><Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" /> Discard</Button>
		</div>
	{/if}
</div>

<DrawingEditor bind:open={drawing} title={drawingTitle} start={drawingStart} field={worksOnBoth(w.fields) ? 'both' : vehiclesOnly(w.fields) ? 'vehicle' : 'electronics'} onsave={saveDrawing} />

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off this quick log.</AlertDialog.Description>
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
			<AlertDialog.Title class="text-xl">Discard this quick log?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">Its text and photos are removed and nothing goes into the logbook. This cannot be undone.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={discard}><Icon.Delete class="size-5" aria-hidden="true" />Discard</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
