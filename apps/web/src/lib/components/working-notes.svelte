<!--
  Working notes on an item: noted while working, a line at a time, each
  saved at once (a refresh, a flat battery or a lost connection loses
  nothing; even the line being typed is kept on this device). Seen by
  whoever may see the item, as "in progress". One's own notes: add a line
  (Enter) or a photo, take one back (asks first), discard them all (asks
  first), or "Finish & post", which fills in the entry form below: the notes
  go first, each with its time. Others' open notes: read only.
-->
<script lang="ts">
	import { smallUrl } from '#lib/photo-sizes.js';
	import { onMount } from 'svelte';
	import { enhance } from '$app/forms';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { timeAgo } from '#lib/format.js';
	import type { LogDraft } from '#lib/server/api.js';
	import { examples } from '#lib/examples.js';

	let {
		assetId,
		slug,
		drafts = [],
		canEdit,
		form = null
	}: {
		assetId: number;
		slug: string;
		drafts?: LogDraft[];
		canEdit: boolean;
		form?: { noteError?: string } | null;
	} = $props();

	const eg = examples();

	const mine = $derived(drafts.find((d) => d.mine));
	const others = $derived(drafts.filter((d) => !d.mine));
	const who = (d: LogDraft) => d.author.name || `@${d.author.handle}`;

	// Times in the reader's own zone (after hydration; the server knows none).
	let mounted = $state(false);
	const hhmm = (iso: string) => (mounted ? new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }) : '');

	// The line being typed survives a refresh: kept on this device until added.
	const storeKey = $derived(`a09f:note:${assetId}`);
	let text = $state('');
	let input: HTMLTextAreaElement | undefined = $state();
	let addForm: HTMLFormElement | undefined = $state();
	onMount(() => {
		mounted = true;
		text = localStorage.getItem(storeKey) ?? '';
	});
	$effect(() => {
		if (!mounted) return;
		if (text) localStorage.setItem(storeKey, text);
		else localStorage.removeItem(storeKey);
	});

	// A photo with the next note: uploaded at once, sent with it.
	let photo = $state<{ key?: string; preview: string; progress: number; error?: string } | null>(null);
	let file: HTMLInputElement | undefined = $state();
	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	async function choose() {
		const f = file?.files?.[0];
		if (file) file.value = '';
		if (!f) return;
		if (!TYPES.includes(f.type) || f.size > 15 * 1024 * 1024) {
			photo = { preview: '', progress: 0, error: 'A PNG, JPEG or WebP photo up to 15 MB.' };
			return;
		}
		photo = { preview: URL.createObjectURL(f), progress: 0 };
		const live = photo;
		try {
			const res = await fetch(`/w/${slug}/inventory/${assetId}/log-photos`, {
				method: 'POST',
				headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
				body: JSON.stringify({ content_type: f.type, size: f.size })
			});
			const up = (await res.json().catch(() => ({}))) as { url: string; headers: Record<string, string>; key: string; message?: string };
			if (!res.ok) throw new Error(up.message ?? 'The upload failed.');
			await new Promise<void>((resolve, reject) => {
				const xhr = new XMLHttpRequest();
				xhr.open('PUT', up.url);
				for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
				xhr.upload.onprogress = (e) => e.lengthComputable && photo && (photo.progress = Math.round((e.loaded / e.total) * 100));
				xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused.')));
				xhr.onerror = () => reject(new Error('Network problem during the upload.'));
				xhr.send(f);
			});
			if (photo === live || photo?.preview === live.preview) photo = { ...live, key: up.key, progress: 100 };
		} catch (e) {
			photo = { ...live, error: e instanceof Error ? e.message : String(e) };
		}
	}
	const uploading = $derived(!!photo && !photo.key && !photo.error);

	let adding = $state(false);
	let removing = $state<{ id: number; body: string } | null>(null);
	let discarding = $state(false);

	function onKey(e: KeyboardEvent) {
		// Enter adds the note; Shift+Enter starts a new line in it.
		if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
			e.preventDefault();
			if ((text.trim() || photo?.key) && !uploading) addForm?.requestSubmit();
		}
	}
</script>

{#each others as d (d.id)}
	<details class="group bg-muted/40 rounded-lg border px-3 py-2">
		<summary class="flex cursor-pointer list-none items-center gap-2 text-sm [&::-webkit-details-marker]:hidden">
			<span class="relative flex size-2.5 shrink-0"><span class="absolute inline-flex size-full animate-ping rounded-full bg-green-500 opacity-60"></span><span class="relative inline-flex size-2.5 rounded-full bg-green-600"></span></span>
			<span class="min-w-0 flex-1"><span class="font-semibold">{who(d)}</span> is writing an entry{#if d.notes.length}{' · '}{d.notes.length} {d.notes.length === 1 ? 'photo' : 'photos'}{/if} · <time datetime={d.updated_at}>{timeAgo(d.updated_at)}</time></span>
			<Icon.Expand class="text-muted-foreground size-4 shrink-0 transition-transform group-open:rotate-180" aria-hidden="true" />
		</summary>
		{#if d.body}<p class="text-muted-foreground mt-2 border-l-2 pl-3 text-sm break-words whitespace-pre-line">{d.body}</p>{/if}
		<ol class="mt-2 space-y-1.5">
			{#each d.notes as n (n.id)}
				<li class="flex gap-3 text-sm">
					<time datetime={n.created_at} class="text-muted-foreground w-11 shrink-0 tabular-nums">{hhmm(n.created_at)}</time>
					<span class="min-w-0 flex-1 break-words whitespace-pre-line">{n.body}{#if n.photo}<a href={n.photo.url} target="_blank" rel="noopener" class="mt-1 block size-20 overflow-hidden rounded border"><img src={smallUrl(n.photo.thumb_url)} alt={n.body} class="size-full object-cover" loading="lazy" /></a>{/if}</span>
				</li>
			{/each}
		</ol>
	</details>
{/each}

{#if canEdit}
	<section class="space-y-3 rounded-lg border {mine ? 'border-green-600/40 bg-green-600/5' : 'border-dashed'} p-3 sm:p-4" aria-labelledby="notes-title">
		<div class="flex items-start justify-between gap-2">
			<div>
				<h4 id="notes-title" class="flex items-center gap-2 text-base font-semibold">
					{#if mine}<span class="size-2.5 shrink-0 rounded-full bg-green-600" aria-hidden="true"></span>{:else}<Icon.Logbook class="size-4" aria-hidden="true" />{/if}Working notes
				</h4>
				<p class="text-muted-foreground text-sm">
					{#if mine}Started <time datetime={mine.started_at}>{timeAgo(mine.started_at)}</time> · saved as you go · others see them as in progress{:else}Note as you work, a line at a time: each is saved at once. Post them to the logbook when you are done.{/if}
				</p>
			</div>
		</div>

		{#if mine?.notes.length}
			<ol class="space-y-1.5">
				{#each mine.notes as n (n.id)}
					<li class="group flex items-start gap-3 text-base">
						<time datetime={n.created_at} class="text-muted-foreground w-11 shrink-0 pt-0.5 text-sm tabular-nums">{hhmm(n.created_at)}</time>
						<span class="min-w-0 flex-1 break-words whitespace-pre-line">{n.body}{#if n.photo}<a href={n.photo.url} target="_blank" rel="noopener" class="mt-1 block size-20 overflow-hidden rounded border"><img src={smallUrl(n.photo.thumb_url)} alt={n.body} class="size-full object-cover" loading="lazy" /></a>{/if}</span>
						<button type="button" class="text-muted-foreground hover:text-destructive hover:bg-muted grid size-8 shrink-0 place-items-center rounded-full" aria-label="Take back this note" onclick={() => (removing = n)}><Icon.Delete class="size-4" aria-hidden="true" /></button>
					</li>
				{/each}
			</ol>
		{/if}

		<form
			bind:this={addForm}
			method="POST"
			action="?/addNote"
			use:enhance={() => {
				adding = true;
				return async ({ result, update }) => {
					await update({ reset: false, invalidateAll: true });
					adding = false;
					if (result.type === 'success') {
						text = '';
						if (photo?.preview) URL.revokeObjectURL(photo.preview);
						photo = null;
						input?.focus();
					}
				};
			}}
			class="space-y-2"
		>
			{#if photo?.key}<input type="hidden" name="photo_key" value={photo.key} />{/if}
			<label for="note-text" class="sr-only">A note</label>
			<textarea
				bind:this={input}
				id="note-text"
				name="body"
				rows="1"
				maxlength="2000"
				bind:value={text}
				onkeydown={onKey}
				placeholder={mine ? 'What now? (Enter adds it)' : `What are you starting on? e.g. ${eg.is.startingOn}`}
				class="border-input focus-visible:ring-ring/50 bg-background w-full resize-none rounded-md border px-3 py-2.5 text-base focus-visible:ring-3 focus-visible:outline-none"
			></textarea>
			{#if photo}
				<div class="flex items-center gap-2 text-sm">
					{#if photo.preview}<span class="bg-muted relative size-12 overflow-hidden rounded border"><img src={photo.preview} alt="" class="size-full object-cover" />{#if uploading}<span class="absolute inset-x-1 bottom-1 h-1 rounded-full bg-black/40"><span class="bg-primary block h-full rounded-full" style:width={`${photo.progress}%`}></span></span>{/if}</span>{/if}
					{#if photo.error}<span class="text-destructive">{photo.error}</span>{:else if uploading}<span class="text-muted-foreground">Uploading…</span>{:else}<span class="text-muted-foreground">Goes with this note.</span>{/if}
					<button type="button" class="text-muted-foreground hover:bg-muted ml-auto grid size-8 place-items-center rounded-full" aria-label="Remove this photo" onclick={() => (photo = null)}><Icon.Cancel class="size-4" aria-hidden="true" /></button>
				</div>
			{/if}
			{#if form?.noteError}<p class="text-destructive text-sm">{form.noteError}</p>{/if}
			<div class="flex flex-wrap items-center gap-2">
				<Button type="submit" class="h-10 text-base" disabled={adding || uploading || (!text.trim() && !photo?.key)}><Icon.Create data-icon="inline-start" class="size-4" aria-hidden="true" /> Add note</Button>
				<Button type="button" variant="outline" class="h-10 text-base" onclick={() => file?.click()} disabled={uploading}><Icon.AddPhotos data-icon="inline-start" class="size-4" aria-hidden="true" /> Photo</Button>
				<input bind:this={file} type="file" accept={TYPES.join(',')} class="sr-only" tabindex="-1" onchange={choose} />
			</div>
		</form>

		{#if mine?.notes.length}
			<div class="flex flex-wrap items-center gap-2 border-t pt-3">
				<Button href="#log-entry-form" class="h-10 text-base"><Icon.Selected data-icon="inline-start" class="size-4" aria-hidden="true" /> Finish &amp; post</Button>
				<Button type="button" variant="ghost" class="text-destructive h-10 text-base" onclick={() => (discarding = true)}><Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Discard</Button>
				<span class="text-muted-foreground text-sm">Finish fills in the entry below: status, parts and tools, then post.</span>
			</div>
		{/if}
	</section>
{/if}

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Take back this note?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">“{removing?.body || 'Photo'}” is removed from your working notes.</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action="?/deleteNote" use:enhance={() => async ({ update }) => { removing = null; await update(); }}>
			<input type="hidden" name="note_id" value={removing?.id ?? 0} />
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" variant="destructive" class="h-11 text-base"><Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" />Take back</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root open={discarding} onOpenChange={(o) => (discarding = o)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Discard your working notes?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">All {mine?.notes.length ?? 0} notes and their photos are removed, and nothing goes into the logbook. This cannot be undone.</AlertDialog.Description>
		</AlertDialog.Header>
		<form method="POST" action="?/discardNotes" use:enhance={() => async ({ update }) => { discarding = false; await update(); }}>
			<input type="hidden" name="draft_id" value={mine?.id ?? 0} />
			<AlertDialog.Footer>
				<AlertDialog.Cancel type="button" class="h-11 text-base">Cancel</AlertDialog.Cancel>
				<Button type="submit" variant="destructive" class="h-11 text-base"><Icon.Delete data-icon="inline-start" class="size-5" aria-hidden="true" />Discard</Button>
			</AlertDialog.Footer>
		</form>
	</AlertDialog.Content>
</AlertDialog.Root>
