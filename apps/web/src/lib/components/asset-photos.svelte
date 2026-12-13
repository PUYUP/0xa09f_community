<!--
  Edit page > Photos: add several at once (presign -> PUT straight to the
  store -> confirm, one after the other with progress), give each an optional
  caption, set one as the cover, remove one, and drag them into a new order
  (SortableJS: mouse and touch, with a Move handle that also takes the arrow
  keys). Captions, cover and removal are plain forms (they work without
  JavaScript); uploading and reordering need it, like the logo.
-->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import Sortable from 'sortablejs';
	import { toast } from 'svelte-sonner';
	import * as Icon from '#lib/icons.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Alert, AlertDescription } from '#lib/components/ui/alert/index.js';
	import ConfirmSubmit from '#lib/components/confirm-submit.svelte';
	import type { Asset } from '#lib/server/api.js';

	let {
		asset: a,
		slug,
		form,
		formId = 'asset-form',
		actions
	}: {
		asset: Asset;
		slug: string;
		form: Record<string, unknown> | null;
		/** the details form: captions are saved with it (one Save for everything) */
		formId?: string;
		/** the page's Cancel and Save, at the end beside Add photos */
		actions?: Snippet;
	} = $props();

	const TYPES = ['image/png', 'image/jpeg', 'image/webp'];
	const MAX_BYTES = 15 * 1024 * 1024;
	const MAX_PHOTOS = 20;
	// Reassigned while reordering, so the new order shows at once; the next
	// load (or a failed save) puts it back in step with the server.
	let photos = $derived(a.photos ?? []);
	let list: HTMLUListElement | undefined = $state();
	let canReorder = $state(false); // the Move handles only work with JavaScript
	let saving = $state(false);

	let input: HTMLInputElement | undefined = $state();
	// Photos on their way: shown at once where they will be (a preview with
	// its progress), each replaced by the real photo as soon as it is in.
	type Pending = { id: number; name: string; preview: string; progress: number; error?: string };
	let queue = $state<Pending[]>([]);
	let nextId = 0;
	let error = $state('');
	const busy = $derived(queue.some((q) => q.progress < 100 && !q.error));

	type Presigned = { url: string; headers: Record<string, string>; key: string };

	async function call<T>(body: Record<string, unknown>): Promise<T> {
		const res = await fetch(`/w/${slug}/inventory/${a.id}/photos`, {
			method: 'POST',
			headers: { 'content-type': 'application/json', 'x-a09f-upload': '1' },
			body: JSON.stringify(body)
		});
		const data = (await res.json().catch(() => ({}))) as T & { message?: string };
		if (!res.ok) throw new Error(data.message ?? 'The upload failed. Please try again.');
		return data;
	}

	function putFile(up: Presigned, f: File, onProgress: (p: number) => void) {
		return new Promise<void>((resolve, reject) => {
			const xhr = new XMLHttpRequest(); // fetch() cannot report upload progress
			xhr.open('PUT', up.url);
			for (const [k, v] of Object.entries(up.headers)) xhr.setRequestHeader(k, v);
			xhr.upload.onprogress = (e) => e.lengthComputable && onProgress(Math.round((e.loaded / e.total) * 95));
			xhr.onload = () => (xhr.status < 300 ? resolve() : reject(new Error('The upload was refused. Please try again.')));
			xhr.onerror = () => reject(new Error('Network problem during the upload. Please try again.'));
			xhr.send(f);
		});
	}

	async function addFiles() {
		error = '';
		const files = Array.from(input?.files ?? []);
		if (input) input.value = '';
		if (!files.length) return;
		const room = MAX_PHOTOS - photos.length;
		if (files.length > room) {
			error = room > 0 ? `You can add ${room} more photo${room === 1 ? '' : 's'} (at most ${MAX_PHOTOS}).` : `This item already has ${MAX_PHOTOS} photos.`;
			return;
		}
		const added = files.map((f) => ({ id: nextId++, name: f.name, preview: URL.createObjectURL(f), progress: 0 }));
		queue = [...queue, ...added];
		for (const [i, f] of files.entries()) {
			const item = queue.find((q) => q.id === added[i].id)!; // the reactive one
			if (!TYPES.includes(f.type)) { item.error = 'Not a PNG, JPEG or WebP photo.'; continue; }
			if (f.size > MAX_BYTES) { item.error = 'Larger than 15 MB.'; continue; }
			try {
				const up = await call<Presigned>({ step: 'presign', content_type: f.type, size: f.size });
				await putFile(up, f, (p) => (item.progress = p));
				await call({ step: 'confirm', key: up.key });
				item.progress = 100;
				await invalidateAll(); // the real photo takes its place
				dismiss(item.id);
			} catch (e) {
				item.error = e instanceof Error ? e.message : String(e);
			}
		}
	}

	// A finished (or failed) one leaves the grid.
	function dismiss(id: number) {
		const q = queue.find((x) => x.id === id);
		if (q) URL.revokeObjectURL(q.preview);
		queue = queue.filter((x) => x.id !== id);
	}

	async function saveOrder(next: typeof photos, moved: string) {
		if (saving) return;
		const before = photos;
		photos = next;
		saving = true;
		try {
			await call({ step: 'order', ids: next.map((p) => p.id) });
			toast.success(moved);
			await invalidateAll();
		} catch (e) {
			photos = before;
			toast.error(e instanceof Error ? e.message : 'The new order was not saved. Please try again.');
		} finally {
			saving = false;
		}
	}

	function move(from: number, to: number) {
		if (from === to || to < 0 || to >= photos.length) return;
		const next = [...photos];
		const [p] = next.splice(from, 1);
		next.splice(to, 0, p);
		saveOrder(next, to === 0 ? 'Cover photo changed.' : `Photo moved to place ${to + 1}.`);
	}

	/** Arrow keys on a Move handle: left/up = earlier, right/down = later. */
	function moveByKey(e: KeyboardEvent, i: number) {
		const step = { ArrowLeft: -1, ArrowUp: -1, ArrowRight: 1, ArrowDown: 1 }[e.key];
		if (!step || saving) return;
		e.preventDefault();
		const target = e.currentTarget as HTMLElement;
		move(i, i + step);
		// Svelte moves the photo's element, which drops the focus: give it back.
		requestAnimationFrame(() => target.focus());
	}

	$effect(() => {
		if (!list) return;
		canReorder = true;
		let after: Node | null = null; // the node that followed the dragged photo
		const sortable = Sortable.create(list, {
			handle: '.photo-handle',
			animation: 150,
			ghostClass: 'opacity-40',
			onStart: (e) => (after = e.item.nextSibling),
			onEnd(e) {
				const { oldIndex, newIndex, item, from } = e;
				if (oldIndex === undefined || newIndex === undefined || oldIndex === newIndex) return;
				// Put the element back exactly where Svelte left it (its list has
				// marker comments between the items); Svelte then moves it from `photos`.
				from.insertBefore(item, after);
				move(oldIndex, newIndex);
			}
		});
		return () => sortable.destroy();
	});
</script>

<div class="space-y-4">
	{#if error}<Alert variant="destructive"><AlertDescription>{error}</AlertDescription></Alert>{/if}

	<noscript><p class="text-muted-foreground text-sm">Adding photos needs JavaScript. Captions and the rest work without it.</p></noscript>

	{#if photos.length || queue.length}
		<ul bind:this={list} class="grid gap-4 sm:grid-cols-2" aria-busy={saving}>
			{#each photos as p, i (p.id)}
				<li class="space-y-3 rounded-lg border p-3">
					<div class="bg-muted relative overflow-hidden rounded-md">
						<img src={p.thumb_url} alt={p.caption || `${a.name}, photo ${i + 1}`} class="aspect-[4/3] w-full object-cover" />
						{#if i === 0}<span class="bg-primary text-primary-foreground absolute top-2 left-2 inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-xs font-medium"><Icon.Cover class="size-3.5" aria-hidden="true" />Cover</span>{/if}
						{#if canReorder && photos.length > 1}
							<button
								type="button"
								class="photo-handle absolute top-2 right-2 inline-flex h-9 cursor-grab touch-none items-center gap-1 rounded-md bg-black/70 px-2.5 text-sm font-medium text-white focus-visible:outline-2 focus-visible:outline-offset-2 active:cursor-grabbing"
								aria-label={`Move photo ${i + 1} of ${photos.length}. Drag it, or use the arrow keys.`}
								onkeydown={(e) => moveByKey(e, i)}
							>
								<Icon.Reorder class="size-4" aria-hidden="true" />Move
							</button>
						{/if}
					</div>
					{#if form?.photoError && form?.photoId === p.id}<Alert variant="destructive"><AlertDescription>{form.photoError}</AlertDescription></Alert>{/if}
					<!-- The caption is part of the details form (form=): Save at the bottom saves it too. -->
					<div class="space-y-2">
						<input type="hidden" form={formId} name={`caption_was:${p.id}`} value={p.caption} />
						<label for={`caption-${p.id}`} class="text-sm font-medium">Caption <span class="text-muted-foreground font-normal">(optional)</span></label>
						<Textarea id={`caption-${p.id}`} form={formId} name={`caption:${p.id}`} rows={2} maxlength={500} value={p.caption} placeholder="Rear panel: 2× BNC in, GPIB, fused power inlet" class="text-base" />
					</div>
					<div class="flex flex-wrap gap-2 border-t pt-3">
						{#if i > 0}
							<form method="POST" action="?/cover" use:enhance>
								<input type="hidden" name="photo_id" value={p.id} />
								<Button type="submit" variant="outline" size="sm" class="h-9"><Icon.Cover data-icon="inline-start" class="size-4" aria-hidden="true" /> Set as cover</Button>
							</form>
						{/if}
						<form method="POST" action="?/deletePhoto" use:enhance>
							<input type="hidden" name="photo_id" value={p.id} />
							<ConfirmSubmit title="Remove this photo?" description="It is deleted for everyone. This cannot be undone." confirmLabel="Remove" confirmIcon={Icon.Delete} destructive variant="ghost" class="text-destructive h-9 text-sm">
								<Icon.Delete data-icon="inline-start" class="size-4" aria-hidden="true" /> Remove
							</ConfirmSubmit>
						</form>
					</div>
				</li>
			{/each}
			<!-- On their way: a preview where the photo will be, with its progress (not draggable). -->
			{#each queue as q (q.id)}
				<li class="space-y-3 rounded-lg border border-dashed p-3" aria-live="polite">
					<div class="bg-muted relative overflow-hidden rounded-md">
						<img src={q.preview} alt="" class="aspect-[4/3] w-full object-cover {q.error ? 'opacity-30' : 'opacity-60'}" />
						<div class="absolute inset-0 grid place-items-center p-3 text-center">
							{#if q.error}
								<div class="space-y-2">
									<p class="text-destructive bg-background/90 rounded-md px-2 py-1 text-sm font-medium">{q.error}</p>
									<Button type="button" variant="outline" size="sm" class="h-9" onclick={() => dismiss(q.id)}><Icon.Cancel data-icon="inline-start" class="size-4" aria-hidden="true" /> Dismiss</Button>
								</div>
							{:else}
								<span class="bg-background/90 inline-flex items-center gap-2 rounded-full px-3 py-1.5 text-sm font-medium">
									<span class="border-primary size-4 animate-spin rounded-full border-2 border-t-transparent" aria-hidden="true"></span>
									{q.progress >= 95 ? 'Processing…' : `Uploading ${q.progress}%`}
								</span>
							{/if}
						</div>
						{#if !q.error}
							<div class="absolute inset-x-2 bottom-2 h-1.5 overflow-hidden rounded-full bg-black/30">
								<div class="bg-primary h-full transition-[width]" style:width={`${q.progress}%`}></div>
							</div>
						{/if}
					</div>
					<p class="text-muted-foreground truncate text-sm">{q.name}</p>
				</li>
			{/each}
		</ul>
	{/if}

	<!-- [Add photos] (and the page's actions, if it gives them), what photos are allowed under it. -->
	<div class="space-y-1.5 border-t pt-4">
		<div class="flex items-center justify-between gap-2">
			<input bind:this={input} id="asset-photos" type="file" accept={TYPES.join(',')} multiple class="sr-only" onchange={addFiles} disabled={busy} />
			<Button type="button" variant="outline" class="h-11 text-base" disabled={busy || photos.length >= MAX_PHOTOS} onclick={() => input?.click()}>
				<Icon.AddPhotos data-icon="inline-start" class="size-5" aria-hidden="true" /> {busy ? 'Uploading…' : 'Add photos'}
			</Button>
			{#if actions}<div class="flex items-center gap-2">{@render actions()}</div>{/if}
		</div>
		<p class="text-muted-foreground text-xs">PNG, JPEG or WebP, up to 15 MB · {photos.length} of {MAX_PHOTOS}</p>
	</div>
</div>
