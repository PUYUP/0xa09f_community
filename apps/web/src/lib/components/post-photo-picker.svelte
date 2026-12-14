<!--
  The photos of a post being made: a grid of squares, in the order chosen
  (the first is the cover). "Add photos" (or a pasted picture) uploads each
  at once, straight to the store with progress; the form sends the keys
  (photo_key). Remove asks first. Up to 10. Needs JavaScript.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';

	export type PostUpload = { id: number; name: string; preview: string; progress: number; key?: string; error?: string };

	let { uploads = $bindable([]), room = 10, inputId = 'post-photos', invalid = false }: { uploads: PostUpload[]; room?: number; inputId?: string; invalid?: boolean } = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	const MAX_BYTES = 15 * 1024 * 1024;
	let input: HTMLInputElement | undefined = $state();
	let note = $state('');
	let nextId = 0;
	const left = $derived(room - uploads.length);

	function putFile(up: { url: string; headers: Record<string, string> }, f: File, item: PostUpload) {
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

	async function upload(f: File, item: PostUpload) {
		try {
			const res = await fetch('/p/new/photo', {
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

	/** Adds photos: chosen, dropped or pasted. */
	export function add(files: File[]) {
		note = '';
		if (files.length > left) note = left > 0 ? `You can add ${left} more photo${left === 1 ? '' : 's'}.` : `A post can have ${room} photos.`;
		for (const f of files.slice(0, Math.max(0, left))) {
			const item: PostUpload = { id: nextId++, name: f.name || 'Pasted photo', preview: URL.createObjectURL(f), progress: 0 };
			if (!TYPES.includes(f.type)) item.error = 'Not a PNG, JPEG or WebP photo.';
			else if (f.size > MAX_BYTES) item.error = 'Larger than 15 MB.';
			uploads.push(item);
			const live = uploads[uploads.length - 1]; // the reactive copy
			if (!live.error) upload(f, live);
		}
	}

	export function open() {
		input?.click();
	}

	function choose() {
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		add(files);
	}

	let dragging = $state(false);
	function drop(e: DragEvent) {
		e.preventDefault();
		dragging = false;
		add(Array.from(e.dataTransfer?.files ?? []).filter((f) => f.type.startsWith('image/')));
	}

	let removing = $state<PostUpload | null>(null);
	function remove() {
		if (removing) {
			URL.revokeObjectURL(removing.preview);
			uploads = uploads.filter((u) => u.id !== removing!.id);
		}
		removing = null;
	}
</script>

<div
	role="group"
	aria-label="Photos"
	class="rounded-lg border-2 border-dashed p-2 transition-colors {dragging ? 'border-primary bg-primary/5' : invalid ? 'border-destructive' : 'border-border'}"
	ondragover={(e) => {
		e.preventDefault();
		dragging = true;
	}}
	ondragleave={() => (dragging = false)}
	ondrop={drop}
>
	{#if uploads.length}
		<ul class="grid grid-cols-3 gap-2 sm:grid-cols-4">
			{#each uploads as u, i (u.id)}
				<li class="bg-muted relative aspect-square overflow-hidden rounded-md border">
					{#if u.key}<input type="hidden" name="photo_key" value={u.key} />{/if}
					<img src={u.preview} alt={`Photo ${i + 1}`} class="size-full object-cover {u.error ? 'opacity-40' : ''}" />
					{#if i === 0 && !u.error}<span class="absolute top-1 left-1 rounded bg-black/65 px-1.5 py-0.5 text-xs font-medium text-white">Cover</span>{/if}
					{#if !u.key && !u.error}
						<div class="absolute inset-x-1.5 bottom-1.5 h-1.5 overflow-hidden rounded-full bg-black/40" aria-label={`Uploading ${u.name}: ${u.progress}%`}>
							<div class="bg-primary h-full transition-[width]" style:width={`${u.progress}%`}></div>
						</div>
					{/if}
					{#if u.error}<p class="text-destructive absolute inset-x-1 bottom-1 rounded bg-white/90 p-1 text-xs leading-tight">{u.error}</p>{/if}
					<button type="button" class="absolute top-1 right-1 grid size-8 place-items-center rounded-full bg-black/65 text-white hover:bg-black/80" aria-label={`Remove photo ${i + 1}`} onclick={() => (removing = u)}>
						<Icon.Cancel class="size-4" aria-hidden="true" />
					</button>
				</li>
			{/each}
			{#if left > 0}
				<li>
					<button type="button" onclick={open} class="text-muted-foreground hover:bg-muted hover:text-foreground flex aspect-square w-full flex-col items-center justify-center gap-1 rounded-md border text-sm font-medium">
						<Icon.AddPhotos class="size-6" aria-hidden="true" />Add more
					</button>
				</li>
			{/if}
		</ul>
	{:else}
		<button type="button" onclick={open} class="text-muted-foreground hover:bg-muted hover:text-foreground flex w-full flex-col items-center justify-center gap-2 rounded-md py-10 text-base">
			<Icon.AddPhotos class="size-10" aria-hidden="true" />
			<span class="text-foreground font-semibold">Add photos</span>
			<span class="text-sm">Up to {room}. Drop them here, or paste one. The first is the cover.</span>
		</button>
	{/if}
	{#if note}<p class="text-muted-foreground mt-2 text-sm">{note}</p>{/if}
	<input bind:this={input} id={inputId} type="file" accept={TYPES.join(',')} multiple class="sr-only" onchange={choose} />
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">It is taken off the post; nothing has been shared yet.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
