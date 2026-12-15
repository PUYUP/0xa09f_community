<!--
  Photos for a logbook entry being written or edited: "Add photos" uploads
  each one at once (presign -> PUT straight to the store, with progress) and
  shows it; the entry's form sends the keys (photo_key) when it is saved, and
  the server processes them then. Remove asks first. Needs JavaScript.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { MAX_ENTRY_PHOTOS } from '#lib/limits.js';

	export type LogUpload = { id: number; name: string; preview: string; progress: number; caption: string; key?: string; error?: string };

	let {
		slug,
		assetId,
		uploads = $bindable([]),
		room = MAX_ENTRY_PHOTOS,
		inputId = 'log-photo-input',
		empty = '',
		buttonClass = 'h-10 w-32 shrink-0 justify-center px-2 text-sm sm:w-36 sm:px-3 sm:text-base',
		buttonLabel = '',
		children
	}: {
		slug: string;
		assetId: number;
		uploads: LogUpload[];
		room?: number;
		inputId?: string;
		/** shown while there are no photos (none new, none already in the entry) */
		empty?: string;
		/** the Add photos button (at the end of its row) */
		buttonClass?: string;
		/** its text (default: Add photos / Add more) */
		buttonLabel?: string;
		/** the entry's photos already saved (when editing), between the heading and the new ones */
		children?: Snippet;
	} = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	const MAX_BYTES = 15 * 1024 * 1024;
	let input: HTMLInputElement | undefined = $state();
	let note = $state('');
	let nextId = 0;
	const left = $derived(room - uploads.length);

	function putFile(up: { url: string; headers: Record<string, string> }, f: File, item: LogUpload) {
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

	async function upload(f: File, item: LogUpload) {
		try {
			const res = await fetch(`/w/${slug}/inventory/${assetId}/log-photos`, {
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

	function choose() {
		note = '';
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		if (files.length > left) note = left > 0 ? `You can add ${left} more photo${left === 1 ? '' : 's'} to this entry.` : 'This entry has the most photos it can have.';
		for (const f of files.slice(0, Math.max(0, left))) {
			const item: LogUpload = { id: nextId++, name: f.name, preview: URL.createObjectURL(f), progress: 0, caption: '' };
			if (!TYPES.includes(f.type)) item.error = 'Not a PNG, JPEG or WebP photo.';
			else if (f.size > MAX_BYTES) item.error = 'Larger than 15 MB.';
			uploads.push(item);
			const live = uploads[uploads.length - 1]; // the reactive copy
			if (!live.error) upload(f, live);
		}
	}

	// Removing a photo asks first, like every removal.
	let removing = $state<LogUpload | null>(null);
	function remove() {
		if (removing) {
			URL.revokeObjectURL(removing.preview);
			uploads = uploads.filter((u) => u.id !== removing!.id);
		}
		removing = null;
	}
</script>

<!-- [Photos (optional)]              [Add photos] -->
<div class="space-y-2">
	<div class="flex items-center justify-between gap-2">
		<Label for={inputId} class="text-base" optional>Photos</Label>
		<Button type="button" variant="outline" class={buttonClass} disabled={left <= 0} onclick={() => input?.click()}>
			<Icon.AddPhotos data-icon="inline-start" class="size-4" aria-hidden="true" /> {buttonLabel || (uploads.length ? 'Add more' : 'Add photos')}
		</Button>
	</div>
	{@render children?.()}
	{#if empty && !uploads.length}<p class="text-muted-foreground text-sm">{empty}</p>{/if}
	{#if uploads.length}
		<!-- One row per photo: the picture, its caption, Remove. -->
		<ul class="divide-y rounded-lg border" aria-label="Photos for this entry">
			{#each uploads as u (u.id)}
				<li class="flex gap-3 p-2.5">
					{#if u.key}
						<input type="hidden" name="photo_key" value={u.key} />
						<input type="hidden" name="photo_caption" value={u.caption} />
					{/if}
					<div class="bg-muted relative size-20 shrink-0 overflow-hidden rounded-md border">
						<img src={u.preview} alt="" class="size-full object-cover {u.error ? 'opacity-40' : ''}" />
						{#if !u.key && !u.error}
							<div class="absolute inset-x-1.5 bottom-1.5 h-1.5 overflow-hidden rounded-full bg-black/40" aria-label={`Uploading ${u.name}`}>
								<div class="bg-primary h-full transition-[width]" style:width={`${u.progress}%`}></div>
							</div>
						{/if}
					</div>
					<div class="min-w-0 flex-1 space-y-1">
						{#if u.error}
							<p class="text-destructive text-sm">{u.error}</p>
						{:else}
							<label for={`caption-new-${inputId}-${u.id}`} class="sr-only">Caption for {u.name}</label>
							<Textarea id={`caption-new-${inputId}-${u.id}`} bind:value={u.caption} maxlength={500} placeholder="Caption (optional): R14, burnt" rows={1} class="min-h-10 resize-none py-2 text-base" />
						{/if}
						<Button type="button" variant="ghost" class="text-destructive -ml-2 h-8 gap-1 px-2 text-sm" onclick={() => (removing = u)}>
							<Icon.Delete class="size-4" aria-hidden="true" /> Remove
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
	{#if note}<p class="text-muted-foreground text-sm">{note}</p>{/if}
	<input bind:this={input} id={inputId} type="file" accept={TYPES.join(',')} multiple class="sr-only" onchange={choose} />
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off the entry; nothing has been saved yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
