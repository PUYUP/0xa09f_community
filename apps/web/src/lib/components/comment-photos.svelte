<!--
  Photos for a comment being written: "Photo" (or pasting a picture into the
  text) uploads each one at once, straight to the store with progress, and
  shows a small thumbnail; the form sends the keys (photo_key) and the
  server processes them when the comment is posted. Up to 4. Its form waits
  while a photo is still uploading, and is emptied when the form is reset
  after posting. Remove asks first. Needs JavaScript.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';

	type Upload = { id: number; name: string; preview: string; progress: number; key?: string; error?: string };

	let { assetId, inputId, room = 4, uploadUrl }: { assetId: number; inputId: string; room?: number; /** where to ask for an upload (default: the item's) */ uploadUrl?: string } = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	const MAX_BYTES = 15 * 1024 * 1024;
	let uploads = $state<Upload[]>([]);
	let note = $state('');
	let input: HTMLInputElement | undefined = $state();
	let root: HTMLElement | undefined = $state();
	let nextId = 0;
	const left = $derived(room - uploads.length);
	const busy = $derived(uploads.some((u) => !u.key && !u.error));

	function putFile(up: { url: string; headers: Record<string, string> }, f: File, item: Upload) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest(); // fetch() cannot report upload progress
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => e.lengthComputable && (item.progress = Math.round((e.loaded / e.total) * 100));
			xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused.')));
			xhr.onerror = () => reject(new Error('Network problem during the upload.'));
			xhr.send(f);
		});
	}

	async function upload(f: File, item: Upload) {
		try {
			const res = await fetch(uploadUrl ?? `/w/${page.params.slug}/inventory/${assetId}/comment-photos`, {
				method: 'POST',
				headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
				body: JSON.stringify({ content_type: f.type, size: f.size })
			});
			const up = (await res.json().catch(() => ({}))) as { url: string; headers: Record<string, string>; key: string; message?: string };
			if (!res.ok) throw new Error(up.message ?? 'The upload failed.');
			await putFile(up, f, item);
			item.key = up.key;
			item.progress = 100;
		} catch (e) {
			item.error = e instanceof Error ? e.message : String(e);
		}
	}

	/** Adds photos: from "Photo", or pasted into the comment's text. */
	export function add(files: File[]) {
		note = '';
		if (files.length > left) note = left > 0 ? `You can add ${left} more photo${left === 1 ? '' : 's'}.` : `A comment can have ${room} photos.`;
		for (const f of files.slice(0, Math.max(0, left))) {
			const item: Upload = { id: nextId++, name: f.name || 'Pasted photo', preview: URL.createObjectURL(f), progress: 0 };
			if (!TYPES.includes(f.type)) item.error = 'Not a PNG, JPEG or WebP photo.';
			else if (f.size > MAX_BYTES) item.error = 'Larger than 15 MB.';
			uploads.push(item);
			const live = uploads[uploads.length - 1]; // the reactive copy
			if (!live.error) upload(f, live);
		}
	}

	function choose() {
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		add(files);
	}

	let removing = $state<Upload | null>(null);
	function remove() {
		if (removing) {
			URL.revokeObjectURL(removing.preview);
			uploads = uploads.filter((u) => u.id !== removing!.id);
		}
		removing = null;
	}

	onMount(() => {
		const form = root?.closest('form');
		if (!form) return;
		// Posting waits for the uploads (before the form's own handler sees it).
		const onSubmit = (e: Event) => {
			if (!busy) return;
			e.preventDefault();
			e.stopImmediatePropagation();
			note = 'Wait a moment: a photo is still uploading.';
		};
		// Posted: the form is reset, and so are its photos.
		const onReset = () => {
			uploads.forEach((u) => URL.revokeObjectURL(u.preview));
			uploads = [];
			note = '';
		};
		form.addEventListener('submit', onSubmit, true);
		form.addEventListener('reset', onReset);
		return () => {
			form.removeEventListener('submit', onSubmit, true);
			form.removeEventListener('reset', onReset);
		};
	});
</script>

<div bind:this={root} class="contents">
	{#if uploads.length}
		<ul class="flex flex-wrap gap-2" aria-label="Photos for this comment">
			{#each uploads as u (u.id)}
				<li class="bg-muted relative size-16 overflow-hidden rounded-md border sm:size-20">
					{#if u.key}<input type="hidden" name="photo_key" value={u.key} />{/if}
					<img src={u.preview} alt="" class="size-full object-cover {u.error ? 'opacity-40' : ''}" />
					{#if !u.key && !u.error}
						<div class="absolute inset-x-1 bottom-1 h-1.5 overflow-hidden rounded-full bg-black/40" aria-label={`Uploading ${u.name}`}>
							<div class="bg-primary h-full transition-[width]" style:width={`${u.progress}%`}></div>
						</div>
					{/if}
					{#if u.error}<span class="text-destructive absolute inset-x-0 top-1 px-1 text-center text-[10px] leading-tight font-medium" title={u.error}>Failed</span>{/if}
					<button type="button" class="absolute top-0.5 right-0.5 grid size-6 place-items-center rounded-full bg-black/60 text-white hover:bg-black/80" aria-label={`Remove ${u.name}`} onclick={() => (removing = u)}>
						<Icon.Cancel class="size-3.5" aria-hidden="true" />
					</button>
				</li>
			{/each}
		</ul>
		{#each uploads.filter((u) => u.error) as u (u.id)}<p class="text-destructive text-sm">{u.name}: {u.error}</p>{/each}
	{/if}
	{#if note}<p class="text-muted-foreground text-sm">{note}</p>{/if}
	<input bind:this={input} id={inputId} type="file" accept={TYPES.join(',')} multiple class="sr-only" onchange={choose} />
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off the comment; nothing has been posted yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
