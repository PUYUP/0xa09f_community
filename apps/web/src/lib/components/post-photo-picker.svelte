<!--
  The photos of a post being made or edited: one row each (the picture, its
  caption, ↑ ↓ to change the order, Remove); the first is the cover. Rows
  can also be dragged (with a mouse). "Add photos" (or a dropped or pasted
  picture) uploads each at once, straight to the store with progress, and
  has the server process it right away (so sharing even 100 is quick). The
  form gets, in order, one `photo` per ready photo ("id:<n>": one the post
  has, or one just processed) and its `photo_caption`. Remove asks first.
  Up to 100. Needs JavaScript.
-->
<script lang="ts">
	import * as Icon from '#lib/icons.js';
	import * as AlertDialog from '#lib/components/ui/alert-dialog/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';

	export type PostUpload = {
		id: number;
		name: string;
		preview: string;
		progress: number;
		caption: string;
		key?: string;
		error?: string;
		/** a photo the post already has (editing): its id */
		existing?: number;
		/** a new photo once the server has processed it: its id */
		media?: number;
		processing?: boolean;
	};

	let { uploads = $bindable([]), room = 100, inputId = 'post-photos', invalid = false }: { uploads: PostUpload[]; room?: number; inputId?: string; invalid?: boolean } = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	const MAX_BYTES = 15 * 1024 * 1024;
	let input: HTMLInputElement | undefined = $state();
	let note = $state('');
	let nextId = 1000;
	const left = $derived(room - uploads.length);
	const ready = (u: PostUpload) => !!(u.existing || u.media);

	function putFile(up: { url: string; headers: Record<string, string> }, f: File, item: PostUpload) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest(); // fetch() cannot report upload progress
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => e.lengthComputable && (item.progress = Math.round((e.loaded / e.total) * 85));
			xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused.')));
			xhr.onerror = () => reject(new Error('Network problem during the upload.'));
			xhr.send(f);
		});
	}

	// A few at a time: many photos chosen at once wait their turn.
	const AT_ONCE = 3;
	let running = 0;
	const waiting: (() => void)[] = [];
	async function upload(f: File, item: PostUpload) {
		if (running >= AT_ONCE) await new Promise<void>((go) => waiting.push(go));
		running++;
		try {
			await send(f, item);
		} finally {
			running--;
			waiting.shift()?.();
		}
	}

	async function send(f: File, item: PostUpload) {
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
			item.processing = true;
			const done = await fetch('/p/new/photo', {
				method: 'POST',
				headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
				body: JSON.stringify({ key: up.key })
			});
			const p = (await done.json().catch(() => ({}))) as { id?: number; message?: string };
			if (!done.ok || !p.id) throw new Error(p.message ?? 'The photo could not be processed.');
			item.media = p.id;
			item.progress = 100;
			item.processing = false;
		} catch (e) {
			item.error = e instanceof Error ? e.message : String(e);
		}
	}

	/** Adds photos: chosen, dropped or pasted. */
	export function add(files: File[]) {
		note = '';
		if (files.length > left) note = left > 0 ? `You can add ${left} more photo${left === 1 ? '' : 's'}.` : `A post can have ${room} photos.`;
		for (const f of files.slice(0, Math.max(0, left))) {
			const item: PostUpload = { id: nextId++, name: f.name || 'Pasted photo', preview: URL.createObjectURL(f), progress: 0, caption: '' };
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

	// Moving: ↑ ↓, or dragging a row onto another.
	function move(from: number, to: number) {
		if (to < 0 || to >= uploads.length || from === to) return;
		const list = [...uploads];
		const [it] = list.splice(from, 1);
		list.splice(to, 0, it);
		uploads = list;
	}
	let dragFrom = $state<number | null>(null);
	let dragOver = $state<number | null>(null);
	let filesOver = $state(false);
	function dropOnZone(e: DragEvent) {
		e.preventDefault();
		filesOver = false;
		if (dragFrom !== null) return; // a row moved, not files
		add(Array.from(e.dataTransfer?.files ?? []).filter((f) => f.type.startsWith('image/')));
	}

	let removing = $state<PostUpload | null>(null);
	function remove() {
		if (removing) {
			if (!removing.existing) URL.revokeObjectURL(removing.preview);
			uploads = uploads.filter((u) => u.id !== removing!.id);
		}
		removing = null;
	}
</script>

<div
	role="group"
	aria-label="Photos"
	class="space-y-2 rounded-lg border-2 border-dashed p-2 transition-colors {filesOver ? 'border-primary bg-primary/5' : invalid ? 'border-destructive' : 'border-border'}"
	ondragover={(e) => {
		e.preventDefault();
		if (dragFrom === null) filesOver = true;
	}}
	ondragleave={() => (filesOver = false)}
	ondrop={dropOnZone}
>
	{#if uploads.length}
		<ol class="divide-y rounded-md border bg-background">
			{#each uploads as u, i (u.id)}
				<li
					class="flex items-start gap-2 p-2 sm:gap-3 {dragOver === i && dragFrom !== null && dragFrom !== i ? 'bg-primary/10' : ''} {dragFrom === i ? 'opacity-50' : ''}"
					draggable={ready(u)}
					ondragstart={(e) => {
						dragFrom = i;
						e.dataTransfer?.setData('text/plain', String(i));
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
						e.stopPropagation();
						move(dragFrom, i);
						dragFrom = dragOver = null;
					}}
					ondragend={() => (dragFrom = dragOver = null)}
				>
					{#if ready(u)}
						<input type="hidden" name="photo" value={`id:${u.existing ?? u.media}`} />
						<input type="hidden" name="photo_caption" value={u.caption} />
					{/if}
					<span class="text-muted-foreground hidden cursor-grab self-center sm:block" aria-hidden="true"><Icon.DragHandle class="size-5" /></span>
					<div class="bg-muted relative size-20 shrink-0 overflow-hidden rounded-md border">
						<img src={u.preview} alt="" class="size-full object-cover {u.error ? 'opacity-40' : ''}" />
						{#if i === 0 && !u.error}<span class="absolute top-1 left-1 rounded bg-black/65 px-1.5 py-0.5 text-xs font-medium text-white">Cover</span>{/if}
						{#if !ready(u) && !u.error}
							<div class="absolute inset-x-1.5 bottom-1.5 h-1.5 overflow-hidden rounded-full bg-black/40" aria-label={u.processing ? `Processing ${u.name}` : `Uploading ${u.name}: ${u.progress}%`}>
								<div class="bg-primary h-full transition-[width]" style:width={`${u.progress}%`}></div>
							</div>
						{/if}
					</div>
					<div class="min-w-0 flex-1 space-y-1">
						{#if u.error}
							<p class="text-destructive text-sm">{u.error}</p>
						{:else}
							<label for={`${inputId}-caption-${u.id}`} class="sr-only">Caption for photo {i + 1}</label>
							<!-- Grows with a long caption (no scrolling inside a small box); one
							     paragraph, as it is also the photo's alt text: Enter adds no line. -->
							<Textarea
								id={`${inputId}-caption-${u.id}`}
								bind:value={u.caption}
								rows={1}
								maxlength={500}
								placeholder="Caption (optional): the burnt resistor"
								class="min-h-10 resize-none py-2 text-base"
								onkeydown={(e: KeyboardEvent) => {
									if (e.key === 'Enter') e.preventDefault();
								}}
								oninput={() => (u.caption = u.caption.replace(/\s*\n\s*/g, ' '))}
							/>
						{/if}
						<div class="flex flex-wrap items-center gap-1">
							<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" disabled={i === 0} onclick={() => move(i, i - 1)} aria-label={`Move photo ${i + 1} up`}>
								<Icon.MoveUp class="size-4" aria-hidden="true" /> Up
							</Button>
							<Button type="button" variant="ghost" class="h-8 gap-1 px-2 text-sm" disabled={i === uploads.length - 1} onclick={() => move(i, i + 1)} aria-label={`Move photo ${i + 1} down`}>
								<Icon.MoveDown class="size-4" aria-hidden="true" /> Down
							</Button>
							<Button type="button" variant="ghost" class="text-destructive ml-auto h-8 gap-1 px-2 text-sm" onclick={() => (removing = u)}>
								<Icon.Delete class="size-4" aria-hidden="true" /> Remove
							</Button>
						</div>
					</div>
				</li>
			{/each}
		</ol>
		{#if left > 0}
			<Button type="button" variant="outline" class="h-11 w-full text-base" onclick={open}>
				<Icon.AddPhotos data-icon="inline-start" class="size-5" aria-hidden="true" /> Add more photos <span class="text-muted-foreground text-sm">({left} left)</span>
			</Button>
		{/if}
	{:else}
		<button type="button" onclick={open} class="text-muted-foreground hover:bg-muted hover:text-foreground flex w-full flex-col items-center justify-center gap-2 rounded-md py-10 text-base">
			<Icon.AddPhotos class="size-10" aria-hidden="true" />
			<span class="text-foreground font-semibold">Add photos</span>
			<span class="text-sm">Up to {room}. Drop them here, or paste one. The first is the cover.</span>
		</button>
	{/if}
	{#if note}<p class="text-muted-foreground text-sm">{note}</p>{/if}
	<input bind:this={input} id={inputId} type="file" accept={TYPES.join(',')} multiple class="sr-only" onchange={choose} />
</div>

<AlertDialog.Root open={removing !== null} onOpenChange={(o) => !o && (removing = null)}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title class="text-xl">Remove this photo?</AlertDialog.Title>
			<AlertDialog.Description class="text-base">{removing?.existing ? 'It is taken off the post when you save.' : 'It is taken off the post; nothing has been shared yet.'}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel class="h-11 text-base">Cancel</AlertDialog.Cancel>
			<AlertDialog.Action variant="destructive" class="h-11 text-base" onclick={remove}><Icon.Delete class="size-5" aria-hidden="true" />Remove</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
